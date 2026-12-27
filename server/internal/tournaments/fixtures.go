package tournaments

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/league"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	bye     = "bye"
	outside = "outside/"
)

type FixtureMove struct {
	StartsAt string `json:"starts_at"`
	GroundID string `json:"ground_id"`
}

func begun(f db.ListFixturesRow) bool {
	return f.Outcome != "" && f.Outcome != bye || f.Status != "" && f.Status != matches.Draft && f.Status != matches.Ready
}

func (s *Service) schedule(c *web.Context) (any, error) {
	return s.change(c, func(q *db.Queries) error {
		t, set, err := s.during(c, q, Teams, Scheduled)
		if err != nil {
			return err
		}
		if err := s.noAuction(c, q, t.ID); err != nil {
			return err
		}
		teams, err := q.ListTournamentTeams(c, t.ID)
		if err != nil {
			return err
		}
		members, err := q.ListSquadMembers(c, t.ID)
		if err != nil {
			return err
		}
		if err := checkSquads(t, set, teams, members); err != nil {
			return err
		}
		return s.publishFixtures(c, q, t, set, teams, members)
	})
}

func (s *Service) publishFixtures(c *web.Context, q *db.Queries, t db.Tournament, set Settings, teams []db.TournamentTeam, members []db.ListSquadMembersRow) error {
	if err := s.dropFixtures(c, q, t); err != nil {
		return err
	}
	rows, err := s.plan(c, q, t, set, teams, members)
	if err != nil {
		return err
	}
	for _, row := range rows {
		if err := q.InsertFixture(c, row); err != nil {
			return err
		}
	}
	if err := q.SetTournamentStatus(c, db.SetTournamentStatusParams{Status: Scheduled, ID: t.ID}); err != nil {
		return err
	}
	if err := s.settle(c, q, t.ID); err != nil {
		return err
	}
	if err := s.record(c, q, t, "tournament.scheduled", map[string]any{"fixtures": len(rows)}); err != nil {
		return err
	}
	return s.tellSquads(c, q, t, members)
}

func (s *Service) tellSquads(c *web.Context, q *db.Queries, t db.Tournament, members []db.ListSquadMembersRow) error {
	var to []string
	for _, m := range members {
		if m.PersonID != nil && m.TeamID != "" {
			to = append(to, *m.PersonID)
		}
	}
	return s.Notify.Send(c, q, notify.Message{
		Academy: c.Academy,
		People:  to,
		Kind:    notify.Change,
		Title:   "Fixtures are out: " + t.Name,
		Link:    "/tournaments/" + t.ID,
		Dedupe:  "fixtures/" + t.ID + "/" + store.Stamp(c.Now),
	})
}

func checkSquads(t db.Tournament, set Settings, teams []db.TournamentTeam, members []db.ListSquadMembersRow) error {
	if len(teams) != t.TeamCount {
		return web.Invalid("few_teams", fmt.Sprintf("Add all %d teams first.", t.TeamCount))
	}
	need, err := engine.Starters(engine.Config{Sport: engine.SportID(t.Sport), Rules: set.Rules})
	if err != nil {
		return err
	}
	for _, team := range teams {
		n := 0
		for _, m := range members {
			if m.TeamID == team.ID {
				n++
			}
		}
		if n < need {
			return web.Invalid("small_squad", fmt.Sprintf("%s needs at least %d players.", team.Name, need))
		}
	}
	return nil
}

func (s *Service) plan(c *web.Context, q *db.Queries, t db.Tournament, set Settings, teams []db.TournamentTeam, members []db.ListSquadMembersRow) ([]db.InsertFixtureParams, error) {
	seeded := make([]string, len(teams))
	for i, team := range teams {
		seeded[i] = team.ID
	}
	drawn, groups, err := league.Draw(league.Plan{Format: t.Format, Double: set.Double, Groups: set.Groups, Advance: set.Advance}, seeded)
	if err != nil {
		return nil, web.Invalid("bad_groups", "These teams don't fit this format.")
	}
	for team, group := range groups {
		if err := q.SetTeamGroup(c, db.SetTeamGroupParams{GroupNo: group, ID: team, TournamentID: t.ID}); err != nil {
			return nil, err
		}
	}
	cal, err := s.calendar(c, q, t, set, members)
	if err != nil {
		return nil, err
	}
	rows := make([]db.InsertFixtureParams, len(drawn))
	var games []league.Game
	for i, f := range drawn {
		rows[i] = db.InsertFixtureParams{
			ID:           uuid.NewV7().String(),
			TournamentID: t.ID,
			AcademyID:    t.AcademyID,
			Stage:        f.Stage,
			GroupNo:      f.Group,
			Round:        f.Round,
			Position:     f.Position,
			Home:         f.Home,
			Away:         f.Away,
			HomeFrom:     f.HomeFrom,
			AwayFrom:     f.AwayFrom,
		}
		if f.Bye {
			rows[i].Outcome, rows[i].Winner = bye, f.Home
			continue
		}
		game := league.Game{ID: rows[i].ID}
		for _, team := range []string{f.Home, f.Away} {
			if team != "" {
				game.Teams = append(game.Teams, team)
			}
		}
		for _, r := range rows[:i] {
			if r.Outcome != bye && feeds(r.Stage, r.GroupNo, r.Round, r.Position, f.HomeFrom, f.AwayFrom) {
				game.After = append(game.After, r.ID)
			}
		}
		games = append(games, game)
	}
	placed, err := cal.Fit(games)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if b, ok := placed[rows[i].ID]; ok {
			rows[i].GroundID, rows[i].Slot, rows[i].StartsAt, rows[i].EndsAt = b.Ground, b.Slot, store.Stamp(b.From), store.Stamp(b.To)
		}
	}
	return rows, nil
}

func feeds(stage string, group, round, position int, sources ...string) bool {
	if stage == league.Knockout {
		return slices.Contains(sources, league.Winner(round, position))
	}
	return slices.ContainsFunc(sources, func(from string) bool {
		return strings.HasPrefix(from, league.Ranked(group, 0)[:len(league.Ranked(group, 0))-1])
	})
}

func (s *Service) calendar(c *web.Context, q *db.Queries, t db.Tournament, set Settings, members []db.ListSquadMembersRow) (*league.Calendar, error) {
	loc, err := time.LoadLocation(c.Academy.Timezone)
	if err != nil {
		return nil, err
	}
	first, err := time.ParseInLocation(time.DateOnly, t.StartsOn, loc)
	if err != nil {
		return nil, err
	}
	last, err := time.ParseInLocation(time.DateOnly, t.EndsOn, loc)
	if err != nil {
		return nil, err
	}
	cal := &league.Calendar{
		First:  first,
		Last:   last,
		Length: time.Duration(set.MatchMinutes) * time.Minute,
		Rest:   time.Duration(set.RestMinutes) * time.Minute,
		People: map[string][]string{},
	}
	grounds, err := q.ListGrounds(c, t.AcademyID)
	if err != nil {
		return nil, err
	}
	for _, g := range grounds {
		if slices.Contains(set.Grounds, g.ID) {
			cal.Grounds = append(cal.Grounds, league.Ground{ID: g.ID, Name: g.Name, Slots: g.Slots, Opens: hours(g.Opens), Closes: hours(g.Closes)})
		}
	}
	if len(cal.Grounds) == 0 {
		return nil, web.Invalid("no_ground", "Choose at least one ground.")
	}
	for _, m := range members {
		if m.PersonID != nil && m.TeamID != "" {
			cal.People[m.TeamID] = append(cal.People[m.TeamID], *m.PersonID)
		}
	}
	since, until := store.Stamp(first.AddDate(0, 0, -1)), store.Stamp(last.AddDate(0, 0, 2))
	booked, err := q.GroundBookings(c, db.GroundBookingsParams{AcademyID: t.AcademyID, Since: since, Until: until, TournamentID: t.ID})
	if err != nil {
		return nil, err
	}
	for _, b := range booked {
		from, to, err := span(b.StartsAt, b.EndsAt)
		if err != nil {
			return nil, err
		}
		cal.Busy = append(cal.Busy, league.Booking{ID: b.ID, Ground: b.GroundID, From: from, To: to})
	}
	busy, err := q.BusyMatches(c, db.BusyMatchesParams{AcademyID: &t.AcademyID, TournamentID: t.ID, Since: since, Until: until})
	if err != nil {
		return nil, err
	}
	for _, m := range busy {
		from, err := store.ParseStamp(m.StartsAt)
		if err != nil {
			return nil, err
		}
		b := league.Booking{ID: m.ID, From: from, To: from.Add(cal.Length), Teams: []string{outside + m.ID}}
		if m.TournamentID == "" {
			b.Ground = m.GroundID
		}
		cal.People[b.Teams[0]] = strings.Split(m.People, ",")
		cal.Busy = append(cal.Busy, b)
	}
	return cal, nil
}

func hours(clock string) time.Duration {
	at, err := time.Parse("15:04", clock)
	if err != nil {
		return 0
	}
	return time.Duration(at.Hour())*time.Hour + time.Duration(at.Minute())*time.Minute
}

func span(from, to string) (time.Time, time.Time, error) {
	start, err := store.ParseStamp(from)
	if err != nil {
		return start, start, err
	}
	end, err := store.ParseStamp(to)
	return start, end, err
}

func (s *Service) dropFixtures(c *web.Context, q *db.Queries, t db.Tournament) error {
	fixtures, err := q.ListFixtures(c, t.ID)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(fixtures, begun) {
		return web.Conflict("started", "A match has already been played. Move matches one at a time.")
	}
	for _, f := range fixtures {
		if err := dropMatch(c, q, f.MatchID); err != nil {
			return err
		}
	}
	if err := q.DropStandings(c, t.ID); err != nil {
		return err
	}
	return q.DropFixtures(c, t.ID)
}

func dropMatch(ctx context.Context, q *db.Queries, id string) error {
	if id == "" {
		return nil
	}
	for _, drop := range []func(context.Context, string) error{
		q.DeleteMatchAvailability,
		q.DropMatchLocks,
		q.DropMatchSnapshot,
		q.ClearMatchPlayers,
		q.ClearMatchTeams,
		q.DropMatch,
	} {
		if err := drop(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) unschedule(c *web.Context) (any, error) {
	return s.change(c, func(q *db.Queries) error {
		t, _, err := s.during(c, q, Scheduled)
		if err != nil {
			return err
		}
		if err := s.dropFixtures(c, q, t); err != nil {
			return err
		}
		return q.SetTournamentStatus(c, db.SetTournamentStatusParams{Status: Teams, ID: t.ID})
	})
}

func (s *Service) moveFixture(c *web.Context) (any, error) {
	var in FixtureMove
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	from, err := store.ParseStamp(in.StartsAt)
	if err != nil {
		return nil, web.Invalid("bad_time", "Choose a start time.")
	}
	return s.change(c, func(q *db.Queries) error {
		t, set, err := s.during(c, q, Scheduled, Live)
		if err != nil {
			return err
		}
		fixtures, err := q.ListFixtures(c, t.ID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(fixtures, func(f db.ListFixturesRow) bool { return f.ID == c.Path("fixture") })
		if i < 0 {
			return web.NotFound()
		}
		if fixtures[i].Outcome == bye || begun(fixtures[i]) {
			return web.Conflict("started", "This match can't move any more.")
		}
		members, err := q.ListSquadMembers(c, t.ID)
		if err != nil {
			return err
		}
		if !slices.Contains(set.Grounds, in.GroundID) {
			set.Grounds = append(set.Grounds, in.GroundID)
		}
		cal, err := s.calendar(c, q, t, set, members)
		if err != nil {
			return err
		}
		booked, err := place(cal, fixtures, i, league.Booking{
			ID:     fixtures[i].ID,
			Ground: in.GroundID,
			From:   from.In(cal.First.Location()),
			Teams:  sides(fixtures[i]),
		})
		if err != nil {
			return err
		}
		return s.moveTo(c, q, t, fixtures[i], booked)
	})
}

func sides(f db.ListFixturesRow) []string {
	return slices.DeleteFunc([]string{f.Home, f.Away}, func(team string) bool { return team == "" })
}

func place(cal *league.Calendar, fixtures []db.ListFixturesRow, i int, want league.Booking) (league.Booking, error) {
	me := fixtures[i]
	end := want.From.Add(cal.Length)
	for j, f := range fixtures {
		if j == i || f.StartsAt == "" {
			continue
		}
		from, to, err := span(f.StartsAt, f.EndsAt)
		if err != nil {
			return want, err
		}
		cal.Busy = append(cal.Busy, league.Booking{ID: f.ID, Ground: f.GroundID, Slot: f.Slot, From: from, To: to, Teams: sides(f)})
		if feeds(f.Stage, f.GroupNo, f.Round, f.Position, me.HomeFrom, me.AwayFrom) && want.From.Before(to.Add(cal.Rest)) {
			return want, &league.Blocked{Limit: "order", Message: "This match must come after the matches that decide its teams."}
		}
		if feeds(me.Stage, me.GroupNo, me.Round, me.Position, f.HomeFrom, f.AwayFrom) && from.Before(end.Add(cal.Rest)) {
			return want, &league.Blocked{Limit: "order", Message: "This match must finish before the match its winner plays in."}
		}
	}
	return cal.Check(want)
}

func (s *Service) moveTo(c *web.Context, q *db.Queries, t db.Tournament, f db.ListFixturesRow, b league.Booking) error {
	starts := store.Stamp(b.From)
	if err := q.MoveFixture(c, db.MoveFixtureParams{
		GroundID:     b.Ground,
		Slot:         b.Slot,
		StartsAt:     starts,
		EndsAt:       store.Stamp(b.To),
		ID:           f.ID,
		TournamentID: t.ID,
	}); err != nil {
		return err
	}
	if err := s.record(c, q, t, "fixture.moved", map[string]any{
		"fixture": f.ID,
		"from":    f.StartsAt,
		"to":      starts,
		"ground":  b.Ground,
	}); err != nil || f.MatchID == "" {
		return err
	}
	if err := q.MoveMatch(c, db.MoveMatchParams{StartsAt: starts, GroundID: b.Ground, ID: f.MatchID}); err != nil {
		return err
	}
	m, err := q.GetMatch(c, f.MatchID)
	if err != nil {
		return err
	}
	to, err := q.MatchPeople(c, m.ID)
	if err != nil {
		return err
	}
	return s.Notify.Send(c, q, notify.Message{
		Academy: c.Academy,
		People:  to,
		Kind:    notify.Change,
		Title:   m.Title + " has moved",
		Body:    schedule.When(starts, c.Academy.Timezone),
		Link:    "/matches/" + m.ID,
		Dedupe:  "moved/" + m.ID + "/" + store.Stamp(c.Now),
	})
}

func (s *Service) makeMatch(ctx context.Context, q *db.Queries, t db.Tournament, set Settings, f db.ListFixturesRow, teams []db.TournamentTeam, members []db.ListSquadMembersRow) (string, error) {
	in := matches.Input{
		AcademyID: t.AcademyID,
		GroundID:  f.GroundID,
		Kind:      matches.Tournament,
		Sport:     t.Sport,
		Rules:     set.Rules,
		Knockout:  f.Stage == league.Knockout,
		StartsAt:  f.StartsAt,
	}
	starters, err := engine.Starters(engine.Config{Sport: engine.SportID(t.Sport), Rules: json.RawMessage(set.Rules)})
	if err != nil {
		return "", err
	}
	for side, id := range []string{f.Home, f.Away} {
		team := teams[slices.IndexFunc(teams, func(o db.TournamentTeam) bool { return o.ID == id })]
		in.Teams[side] = matches.TeamInput{Name: team.Name, Crest: team.Crest, TournamentTeamID: team.ID, Players: squad(members, team, starters)}
	}
	in.Title = in.Teams[0].Name + " v " + in.Teams[1].Name
	m, err := matches.Create(ctx, q, in, t.ID, t.Organiser, s.Now())
	return m.ID, err
}

func squad(members []db.ListSquadMembersRow, team db.TournamentTeam, starters int) []matches.PlayerInput {
	var own []db.ListSquadMembersRow
	for _, m := range members {
		if m.TeamID == team.ID {
			own = append(own, m)
		}
	}
	need := func(m db.ListSquadMembersRow) int {
		switch {
		case m.ID == team.Captain:
			return 0
		case m.Role == "keeper" || m.Role == "goalkeeper" || m.Role == "setter":
			return 1
		case m.Role == "libero":
			return 3
		}
		return 2
	}
	slices.SortStableFunc(own, func(a, b db.ListSquadMembersRow) int { return cmp.Compare(need(a), need(b)) })
	out := make([]matches.PlayerInput, len(own))
	kept := false
	for i, m := range own {
		out[i] = matches.PlayerInput{Name: m.Name, Role: m.Role, Starting: i < starters}
		if m.PersonID != nil {
			out[i].PersonID = *m.PersonID
		}
		if !kept && (m.Role == "keeper" || m.Role == "goalkeeper") {
			out[i].Keeper, kept = true, true
		}
		out[i].Libero = m.Role == "libero" && !out[i].Starting
	}
	return out
}
