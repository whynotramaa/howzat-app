package tournaments

import (
	"context"
	"fmt"
	"slices"

	"github.com/whynotramaa/howzat-app/server/internal/backup"
	"github.com/whynotramaa/howzat-app/server/internal/league"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type LotsInput struct {
	Teams []string `json:"teams"`
}

type book struct {
	t        db.Tournament
	set      Settings
	teams    []db.TournamentTeam
	fixtures []db.ListFixturesRow
	tables   map[int][]league.Row
}

func (s *Service) Rebuilt(ctx context.Context, q *db.Queries, rebuilt []db.Match) error {
	for _, m := range rebuilt {
		if m.TournamentID == "" {
			continue
		}
		if err := s.settleMatch(ctx, q, m); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) settleMatch(ctx context.Context, q *db.Queries, m db.Match) error {
	f, err := q.GetFixtureOfMatch(ctx, m.ID)
	if err != nil {
		return err
	}
	outcome, winner, metrics, err := outcomeOf(ctx, q, m)
	if err != nil {
		return err
	}
	if err := q.SettleFixture(ctx, db.SettleFixtureParams{
		Outcome:      outcome,
		Winner:       winner,
		Metrics:      raw.Of(metrics),
		ID:           f.ID,
		TournamentID: m.TournamentID,
	}); err != nil {
		return err
	}
	if err := s.settle(ctx, q, m.TournamentID); err != nil {
		return err
	}
	return s.Jobs.Add(ctx, q, changedJob, m.TournamentID, map[string]string{"tournament": m.TournamentID}, s.Now())
}

func (s *Service) announceChange(_ context.Context, payload raw.JSON) error {
	var job struct {
		Tournament string `json:"tournament"`
	}
	if err := payload.Into(&job); err != nil {
		return err
	}
	s.changed(job.Tournament)
	return nil
}

func outcomeOf(ctx context.Context, q *db.Queries, m db.Match) (outcome, winner string, metrics map[string]map[string]int, err error) {
	metrics = map[string]map[string]int{}
	teams, err := q.ListMatchTeams(ctx, m.ID)
	if err != nil {
		return "", "", metrics, err
	}
	of := map[string]string{}
	for _, t := range teams {
		of[t.ID] = t.TournamentTeamID
	}
	switch m.Status {
	case matches.Walkover:
		return league.Walkover, of[m.Winner], metrics, nil
	case matches.Abandoned, matches.Cancelled:
		return league.Abandoned, "", metrics, nil
	case matches.Finished, matches.Confirmed:
		game, err := matches.Replay(ctx, q, m)
		if err != nil {
			return "", "", metrics, err
		}
		result := game.Result()
		for team, values := range result.Metrics {
			metrics[of[team]] = values
		}
		return league.Played, of[result.Winner], metrics, nil
	}
	return "", "", metrics, nil
}

func (s *Service) settle(ctx context.Context, q *db.Queries, id string) error {
	b := &book{}
	var err error
	if b.t, err = q.TournamentOf(ctx, id); err != nil {
		return err
	}
	if b.set, err = settingsOf(b.t); err != nil {
		return err
	}
	if b.teams, err = q.ListTournamentTeams(ctx, id); err != nil {
		return err
	}
	if b.fixtures, err = q.ListFixtures(ctx, id); err != nil {
		return err
	}
	if err := b.rank(); err != nil {
		return err
	}
	if err := b.save(ctx, q); err != nil {
		return err
	}
	if err := s.advance(ctx, q, b); err != nil {
		return err
	}
	return s.stage(ctx, q, b)
}

func (b *book) rank() error {
	b.tables = map[int][]league.Row{}
	if b.t.Format == league.Knockout {
		return nil
	}
	groups, results, lots := map[int][]string{}, map[int][]league.Result{}, map[string]int{}
	for _, t := range b.teams {
		groups[t.GroupNo] = append(groups[t.GroupNo], t.ID)
		lots[t.ID] = t.Lot
	}
	for _, f := range b.fixtures {
		if f.Stage == league.Knockout || f.Outcome == "" {
			continue
		}
		r := league.Result{Home: f.Home, Away: f.Away, Winner: f.Winner, Outcome: f.Outcome}
		if err := f.Metrics.Into(&r.Metrics); err != nil {
			return err
		}
		results[f.GroupNo] = append(results[f.GroupNo], r)
	}
	for group, teams := range groups {
		b.tables[group] = league.Table(teams, results[group], b.set.Points, b.set.Tiebreakers, lots)
	}
	return nil
}

func (b *book) save(ctx context.Context, q *db.Queries) error {
	if err := q.DropStandings(ctx, b.t.ID); err != nil {
		return err
	}
	for group, rows := range b.tables {
		for _, r := range rows {
			if err := q.InsertStanding(ctx, db.InsertStandingParams{TournamentID: b.t.ID, TeamID: r.TeamID, GroupNo: group, Rank: r.Rank, Body: raw.Of(r)}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b *book) groupDone(group int) bool {
	return !slices.ContainsFunc(b.fixtures, func(f db.ListFixturesRow) bool {
		return f.Stage != league.Knockout && f.GroupNo == group && f.Outcome == ""
	})
}

func (b *book) resolve(source, known string) string {
	if source == "" {
		return known
	}
	var x, y int
	if n, _ := fmt.Sscanf(source, "winner:%d:%d", &x, &y); n == 2 {
		for _, f := range b.fixtures {
			if f.Stage == league.Knockout && f.Round == x && f.Position == y {
				return f.Winner
			}
		}
		return ""
	}
	if n, _ := fmt.Sscanf(source, "rank:%d:%d", &x, &y); n != 2 || !b.groupDone(x) || y > len(b.tables[x]) || b.tables[x][y-1].Tied {
		return ""
	}
	return b.tables[x][y-1].TeamID
}

func (s *Service) advance(ctx context.Context, q *db.Queries, b *book) error {
	var members []db.ListSquadMembersRow
	for i := range b.fixtures {
		f := &b.fixtures[i]
		home, away := b.resolve(f.HomeFrom, f.Home), b.resolve(f.AwayFrom, f.Away)
		if f.Outcome == bye {
			if home != f.Winner {
				f.Home, f.Winner = home, home
				if err := q.SetFixtureTeams(ctx, db.SetFixtureTeamsParams{Home: home, ID: f.ID, TournamentID: b.t.ID}); err != nil {
					return err
				}
				if err := q.SettleFixture(ctx, db.SettleFixtureParams{Outcome: bye, Winner: home, Metrics: raw.JSON("{}"), ID: f.ID, TournamentID: b.t.ID}); err != nil {
					return err
				}
			}
			continue
		}
		same := home == f.Home && away == f.Away
		if begun(*f) || same && (f.MatchID != "" || home == "" || away == "") {
			continue
		}
		if err := dropMatch(ctx, q, f.MatchID); err != nil {
			return err
		}
		f.Home, f.Away, f.MatchID = home, away, ""
		if home != "" && away != "" {
			var err error
			if members == nil {
				if members, err = q.ListSquadMembers(ctx, b.t.ID); err != nil {
					return err
				}
			}
			if f.MatchID, err = s.makeMatch(ctx, q, b.t, b.set, *f, b.teams, members); err != nil {
				return err
			}
		}
		if err := q.SetFixtureTeams(ctx, db.SetFixtureTeamsParams{Home: home, Away: away, MatchID: f.MatchID, ID: f.ID, TournamentID: b.t.ID}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) stage(ctx context.Context, q *db.Queries, b *book) error {
	status := Scheduled
	if slices.ContainsFunc(b.fixtures, begun) {
		status = Live
	}
	open := func(f db.ListFixturesRow) bool {
		return f.Outcome == "" || f.Stage == league.Knockout && f.Winner == ""
	}
	if !slices.ContainsFunc(b.fixtures, open) {
		status = Finished
	}
	if status == b.t.Status {
		return nil
	}
	if err := q.SetTournamentStatus(ctx, db.SetTournamentStatusParams{Status: status, ID: b.t.ID}); err != nil || status != Finished {
		return err
	}
	return backup.Ask(ctx, s.Deps, q)
}

func (s *Service) drawLots(c *web.Context) (any, error) {
	var in LotsInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Live, Finished)
		if err != nil {
			return err
		}
		rows, err := standings(c, q, t.ID)
		if err != nil {
			return err
		}
		var level []Standing
		for i, id := range in.Teams {
			at := slices.IndexFunc(rows, func(r Standing) bool { return r.TeamID == id && r.Tied })
			if at < 0 || slices.Contains(in.Teams[:i], id) {
				return web.Invalid("not_level", "Draw lots only between teams that are level.")
			}
			level = append(level, rows[at])
		}
		if len(level) < 2 || slices.ContainsFunc(level, func(r Standing) bool { return r.Group != level[0].Group || r.Points != level[0].Points }) {
			return web.Invalid("not_level", "Draw lots only between teams that are level.")
		}
		for i, id := range in.Teams {
			if err := q.SetTeamLot(c, db.SetTeamLotParams{Lot: i + 1, ID: id, TournamentID: t.ID}); err != nil {
				return err
			}
		}
		if err := s.record(c, q, t, "tournament.lots", map[string]any{"order": in.Teams}); err != nil {
			return err
		}
		return s.settle(c, q, t.ID)
	})
}
