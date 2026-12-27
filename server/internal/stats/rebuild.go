package stats

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	version  = 5
	stateKey = "stats_version"
	allJob   = "stats.all"

	PersonJob = "stats.person"

	career   = "career"
	practice = "practice"
)

type Hook func(ctx context.Context, q *db.Queries, rebuilt []db.Match) error

type Service struct {
	app.Deps
	hooks []Hook
}

type line struct {
	db.PersonMatchStatsRow
	values map[string]int
}

func Register(r *web.Router, d app.Deps) *Service {
	s := &Service{Deps: d}
	r.Handle("GET /me/stats/{sport}", web.Ready, s.mine)
	r.Handle("GET /me/ghost/{sport}", web.Ready, s.myGhost)
	r.Academy("GET /people/{person}/stats", web.Player, s.person)
	r.Academy("GET /people/{person}/ghost", web.Player, s.personGhost)
	d.Jobs.On(matches.StatsJob, 5, s.onMatch, nil)
	d.Jobs.On(PersonJob, 5, s.onPerson, nil)
	d.Jobs.On(allJob, 3, func(ctx context.Context, _ raw.JSON) error { return s.RebuildAll(ctx) }, nil)
	d.Jobs.Every("stats version", time.Minute, s.checkVersion)
	return s
}

func (s *Service) OnRebuilt(h Hook) { s.hooks = append(s.hooks, h) }

func (s *Service) checkVersion(ctx context.Context) error {
	have, err := s.Store.Q().GetState(ctx, stateKey)
	if err != nil && !store.Missing(err) || have == strconv.Itoa(version) {
		return err
	}
	return s.Store.Tx(ctx, func(q *db.Queries) error {
		if have != "" {
			if err := s.Jobs.Add(ctx, q, allJob, "all", struct{}{}, s.Now()); err != nil {
				return err
			}
		}
		return q.SetState(ctx, db.SetStateParams{Key: stateKey, Value: strconv.Itoa(version)})
	})
}

func (s *Service) onMatch(ctx context.Context, payload raw.JSON) error {
	var job struct {
		Match string `json:"match"`
	}
	if err := payload.Into(&job); err != nil {
		return err
	}
	return s.RebuildMatch(ctx, job.Match)
}

func (s *Service) onPerson(ctx context.Context, payload raw.JSON) error {
	var job struct {
		Person string `json:"person"`
	}
	if err := payload.Into(&job); err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *db.Queries) error {
		if err := q.AlignMatchStats(ctx, &job.Person); err != nil {
			return err
		}
		for _, sport := range engine.Sports() {
			if err := rebuildPerson(ctx, q, job.Person, string(sport)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) RebuildMatch(ctx context.Context, id string) error {
	return s.Store.Tx(ctx, func(q *db.Queries) error { return s.Rebuild(ctx, q, id) })
}

func (s *Service) Rebuild(ctx context.Context, q *db.Queries, ids ...string) error {
	type owner struct{ person, sport string }
	touched := map[owner]bool{}
	var rebuilt []db.Match
	for _, id := range ids {
		m, err := q.GetMatch(ctx, id)
		if store.Missing(err) {
			continue
		}
		if err != nil {
			return err
		}
		people, err := rebuildLines(ctx, q, m)
		if err != nil {
			return err
		}
		for _, person := range people {
			touched[owner{person, m.Sport}] = true
		}
		rebuilt = append(rebuilt, m)
	}
	for who := range touched {
		if err := rebuildPerson(ctx, q, who.person, who.sport); err != nil {
			return err
		}
	}
	for _, hook := range s.hooks {
		if err := hook(ctx, q, rebuilt); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) RebuildAll(ctx context.Context) error {
	ids, err := s.Store.Q().EveryMatch(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.RebuildMatch(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) RebuildAndCompare(ctx context.Context) ([]string, error) {
	before, err := s.dump(ctx)
	if err != nil {
		return nil, err
	}
	for _, table := range []string{"player_match_stats", "player_totals", "personal_best", "badge", "match_snapshot", "match_balls", "standing"} {
		if err := s.Store.Exec(ctx, "DELETE FROM "+table); err != nil {
			return nil, err
		}
	}
	if err := s.RebuildAll(ctx); err != nil {
		return nil, err
	}
	after, err := s.dump(ctx)
	if err != nil {
		return nil, err
	}
	var changed []string
	for key, body := range before {
		if after[key] != body {
			changed = append(changed, key)
		}
		delete(after, key)
	}
	for key := range after {
		changed = append(changed, key)
	}
	slices.Sort(changed)
	return changed, nil
}

func (s *Service) dump(ctx context.Context) (map[string]string, error) {
	rows, err := s.Store.Q().DumpStats(ctx)
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		out[r.Key] = r.Body
	}
	return out, err
}

func rebuildLines(ctx context.Context, q *db.Queries, m db.Match) ([]string, error) {
	old, err := q.DropMatchStats(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	if err := q.DropMatchBalls(ctx, m.ID); err != nil {
		return nil, err
	}
	touched := map[string]bool{}
	for _, p := range old {
		if p != nil {
			touched[*p] = true
		}
	}
	if m.Status == matches.Draft {
		return keys(touched), nil
	}
	game, err := matches.Replay(ctx, q, m)
	if err != nil {
		return nil, err
	}
	if m.Seq > 0 {
		if err := matches.SaveSnapshot(ctx, q, m.ID, game); err != nil {
			return nil, err
		}
	}
	if m.Status != matches.Finished && m.Status != matches.Confirmed {
		return keys(touched), nil
	}
	if err := saveBalls(ctx, q, m, game); err != nil {
		return nil, err
	}
	players, err := q.ListMatchPlayers(ctx, m.ID)
	if err != nil {
		return nil, err
	}
	person := map[string]*string{}
	for _, p := range players {
		person[p.ID] = p.PersonID
	}
	for _, l := range game.Stats() {
		if l.Values["matches"] == 0 {
			continue
		}
		who := person[l.PlayerID]
		if who != nil {
			touched[*who] = true
		}
		if l.Progress == nil {
			l.Progress = []engine.Point{}
		}
		if err := q.InsertMatchStats(ctx, db.InsertMatchStatsParams{
			MatchID: m.ID, PlayerID: l.PlayerID, PersonID: who, AcademyID: m.AcademyID, TournamentID: m.TournamentID, TeamID: l.TeamID,
			Sport: m.Sport, Kind: m.Kind, PlayedAt: m.StartsAt, Counts: raw.Of(l.Values), Progress: raw.Of(l.Progress),
		}); err != nil {
			return nil, err
		}
	}
	return keys(touched), nil
}

func saveBalls(ctx context.Context, q *db.Queries, m db.Match, game *engine.Match) error {
	balls, err := game.Deliveries()
	if err != nil || len(balls) == 0 {
		return err
	}
	return q.PutMatchBalls(ctx, db.PutMatchBallsParams{MatchID: m.ID, AcademyID: m.AcademyID, Balls: raw.Of(balls)})
}

func keys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func loadLines(ctx context.Context, q *db.Queries, person, sport, academy string) ([]line, error) {
	rows, err := q.PersonMatchStats(ctx, db.PersonMatchStatsParams{PersonID: &person, Sport: sport, AcademyID: academy})
	if err != nil {
		return nil, err
	}
	out := make([]line, len(rows))
	for i, r := range rows {
		out[i].PersonMatchStatsRow = r
		if err := r.Counts.Into(&out[i].values); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (l line) counts() bool { return l.Kind != matches.Practice }

func (l line) season() string {
	at, err := store.ParseStamp(l.PlayedAt)
	if err != nil {
		return ""
	}
	if loc, err := time.LoadLocation(l.Timezone); err == nil {
		at = at.In(loc)
	}
	return strconv.Itoa(at.Year())
}

func (l line) scopes() []string {
	base := []string{practice}
	if l.counts() {
		base = []string{career, "season:" + l.season()}
		if l.TournamentID != "" {
			base = append(base, "tournament:"+l.TournamentID)
		}
	}
	if l.AcademyID == nil {
		return base
	}
	out := slices.Clone(base)
	for _, b := range base {
		out = append(out, academyScope(*l.AcademyID, b))
	}
	return out
}

func academyScope(academy, base string) string {
	if academy == "" {
		return base
	}
	return "academy:" + academy + "/" + base
}

func sum(lines []line) map[string]int {
	out := map[string]int{}
	for _, l := range lines {
		engine.Merge(out, l.values)
	}
	return out
}

func rebuildPerson(ctx context.Context, q *db.Queries, person, sport string) error {
	for _, drop := range []func() error{
		func() error { return q.DropTotals(ctx, db.DropTotalsParams{PersonID: person, Sport: sport}) },
		func() error { return q.DropBests(ctx, db.DropBestsParams{PersonID: person, Sport: sport}) },
		func() error { return q.DropBadges(ctx, db.DropBadgesParams{PersonID: person, Sport: sport}) },
	} {
		if err := drop(); err != nil {
			return err
		}
	}
	lines, err := loadLines(ctx, q, person, sport, "")
	if err != nil {
		return err
	}
	groups := map[string][]line{}
	var official []line
	for _, l := range lines {
		for _, scope := range l.scopes() {
			groups[scope] = append(groups[scope], l)
		}
		if l.counts() {
			official = append(official, l)
		}
	}
	for scope, group := range groups {
		if err := q.InsertTotals(ctx, db.InsertTotalsParams{
			PersonID:     person,
			Sport:        sport,
			Scope:        scope,
			Matches:      len(group),
			Counts:       raw.Of(sum(group)),
			StatsVersion: version,
		}); err != nil {
			return err
		}
	}
	return rebuildHonours(ctx, q, person, sport, official)
}

func scopeOf(academy, scope string) (string, bool) {
	prefix := academyScope(academy, "")
	base, ok := strings.CutPrefix(scope, prefix)
	return base, ok && !strings.HasPrefix(base, "academy:")
}
