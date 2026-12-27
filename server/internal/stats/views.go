package stats

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/form"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	cardNeeds    = 3
	recentShown  = 20
	seasonPrefix = "season:"
)

type Scope struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Matches int    `json:"matches"`
}

type CardStat struct {
	engine.Stat `tstype:",extends"`
	Before      string `json:"before"`
}

type Card struct {
	Matches  int        `json:"matches"`
	Needed   int        `json:"needed"`
	Unlocked bool       `json:"unlocked"`
	Stats    []CardStat `json:"stats"`
}

type MatchLine struct {
	MatchID  string `json:"match_id"`
	Title    string `json:"title"`
	PlayedAt string `json:"played_at"`
	Kind     string `json:"kind"`
	Text     string `json:"text"`
}

type Honour struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Value   int    `json:"value"`
	MatchID string `json:"match_id"`
	Match   string `json:"match"`
	At      string `json:"at"`
}

type PersonStats struct {
	Sport   string         `json:"sport"`
	Role    string         `json:"role"`
	Scope   string         `json:"scope"`
	Scopes  []Scope        `json:"scopes"`
	Stats   []engine.Stat  `json:"stats"`
	Charts  []engine.Chart `json:"charts"`
	Card    Card           `json:"card"`
	Form    form.State     `json:"form"`
	Matches []MatchLine    `json:"matches"`
	Bests   []Honour       `json:"bests"`
	Badges  []Honour       `json:"badges"`
}

func (s *Service) mine(c *web.Context) (any, error) {
	return s.View(c, c.Path("sport"), "", c.Viewer.PersonID)
}

func (s *Service) person(c *web.Context) (any, error) {
	if err := access.StudentOrSelf(c, s.Store.Q(), c.Path("person")); err != nil {
		return nil, err
	}
	return s.View(c, c.Academy.Sport, c.Academy.ID, c.Path("person"))
}

func (s *Service) View(c *web.Context, sport, academy, person string) (PersonStats, error) {
	q := s.Store.Q()
	out := PersonStats{Sport: sport, Scope: cmp.Or(c.Query("scope"), career), Scopes: []Scope{}, Matches: []MatchLine{}, Bests: []Honour{}, Badges: []Honour{}}
	profile, err := q.GetPersonSport(c, db.GetPersonSportParams{PersonID: person, Sport: sport})
	if err != nil && !store.Missing(err) {
		return out, err
	}
	out.Role = profile.Role
	if err := s.fillScopes(c, q, &out, academy, person); err != nil {
		return out, err
	}
	lines, err := loadLines(c, q, person, sport, academy)
	if err != nil {
		return out, err
	}
	var official []line
	for _, l := range lines {
		if l.counts() {
			official = append(official, l)
		}
		if _, inScope := slices.BinarySearch(sorted(l.scopes()), academyScope(academy, out.Scope)); inScope {
			out.Matches = append(out.Matches, MatchLine{
				MatchID:  l.MatchID,
				Title:    l.Title,
				PlayedAt: l.PlayedAt,
				Kind:     l.Kind,
				Text:     describe(engine.SportID(sport), l.values),
			})
		}
	}
	slices.Reverse(out.Matches)
	out.Matches = out.Matches[:min(len(out.Matches), recentShown)]
	out.Card = cardOf(engine.SportID(sport), out.Role, official)
	if out.Form, err = form.ForPerson(c, q, engine.SportID(sport), academy, person, out.Role, s.Config.Form); err != nil {
		return out, err
	}
	if person == c.Viewer.PersonID {
		out.Form.Dip, out.Form.Change = false, 0
	}
	return out, s.fillHonours(c, q, &out, academy, person)
}

func sorted(s []string) []string {
	slices.Sort(s)
	return s
}

func (s *Service) fillScopes(c *web.Context, q *db.Queries, out *PersonStats, academy, person string) error {
	totals, err := q.ListTotals(c, db.ListTotalsParams{PersonID: person, Sport: out.Sport})
	if err != nil {
		return err
	}
	cups, err := q.TournamentNames(c, &person)
	if err != nil {
		return err
	}
	counts := map[string]int{}
	for _, t := range totals {
		base, ok := scopeOf(academy, t.Scope)
		if !ok {
			continue
		}
		out.Scopes = append(out.Scopes, Scope{Key: base, Label: scopeLabel(base, cups), Matches: t.Matches})
		if base == out.Scope {
			if err := t.Counts.Into(&counts); err != nil {
				return err
			}
		}
	}
	slices.SortFunc(out.Scopes, func(a, b Scope) int { return cmp.Compare(scopeOrder(a.Key), scopeOrder(b.Key)) })
	out.Stats = engine.Derive(engine.SportID(out.Sport), counts)
	out.Charts = engine.Charts(engine.SportID(out.Sport), counts)
	return nil
}

func scopeOrder(key string) string {
	switch {
	case key == career:
		return "0"
	case strings.HasPrefix(key, seasonPrefix):
		return "1" + fmt.Sprint(9999-len(key)) + invert(key)
	case key == practice:
		return "3"
	}
	return "2" + key
}

func invert(s string) string {
	b := []byte(s)
	for i := range b {
		b[i] = 255 - b[i]
	}
	return string(b)
}

func scopeLabel(key string, cups []db.TournamentNamesRow) string {
	switch {
	case key == career:
		return "Career"
	case key == practice:
		return "Practice"
	case strings.HasPrefix(key, seasonPrefix):
		return strings.TrimPrefix(key, seasonPrefix) + " season"
	}
	for _, t := range cups {
		if key == "tournament:"+t.ID {
			return t.Name
		}
	}
	return "Tournament"
}

func cardOf(sport engine.SportID, role string, official []line) Card {
	out := Card{Matches: len(official), Needed: cardNeeds, Unlocked: len(official) >= cardNeeds, Stats: []CardStat{}}
	now := engine.Derive(sport, sum(official))
	var before []engine.Stat
	if len(official) > 1 {
		before = engine.Derive(sport, sum(official[:len(official)-1]))
	}
	find := func(stats []engine.Stat, key string) (engine.Stat, bool) {
		i := slices.IndexFunc(stats, func(s engine.Stat) bool { return s.Key == key })
		if i < 0 {
			return engine.Stat{}, false
		}
		return stats[i], true
	}
	for _, key := range engine.Headlines(sport, role) {
		current, ok := find(now, key)
		if !ok {
			continue
		}
		stat := CardStat{Stat: current}
		if old, ok := find(before, key); ok && old.Text != current.Text {
			stat.Before = old.Text
		}
		out.Stats = append(out.Stats, stat)
	}
	return out
}

func (s *Service) fillHonours(c *web.Context, q *db.Queries, out *PersonStats, academy, person string) error {
	top, err := q.ListBests(c, db.ListBestsParams{PersonID: person, Sport: out.Sport, AcademyID: academy})
	if err != nil {
		return err
	}
	for _, b := range bests[engine.SportID(out.Sport)] {
		if i := slices.IndexFunc(top, func(r db.ListBestsRow) bool { return r.Key == b.key }); i >= 0 {
			out.Bests = append(out.Bests, Honour{Key: b.key, Label: b.label, Value: top[i].Value, MatchID: top[i].MatchID, Match: top[i].Title, At: top[i].AchievedAt})
		}
	}
	won, err := q.ListBadges(c, db.ListBadgesParams{PersonID: person, Sport: out.Sport, AcademyID: academy})
	if err != nil {
		return err
	}
	all := awardsFor(out.Sport)
	for _, w := range won {
		if i := slices.IndexFunc(all, func(a award) bool { return a.kind == w.Kind }); i >= 0 {
			out.Badges = append(out.Badges, Honour{Key: w.Kind, Label: all[i].label, MatchID: w.MatchID, Match: w.Title, At: w.EarnedAt})
		}
	}
	return nil
}

func describe(sport engine.SportID, v map[string]int) string {
	var parts []string
	add := func(ok bool, format string, args ...any) {
		if ok {
			parts = append(parts, fmt.Sprintf(format, args...))
		}
	}
	count := func(key, one string) {
		switch n := v[key]; {
		case n == 1:
			parts = append(parts, "1 "+one)
		case n > 1:
			parts = append(parts, fmt.Sprintf("%d %ss", n, one))
		}
	}
	switch sport {
	case engine.Cricket:
		star := ""
		if v["not_outs"] > 0 {
			star = "*"
		}
		add(v["innings"] > 0, "%d%s (%d)", v["runs"], star, v["balls"])
		add(v["bowled"] > 0, "%d/%d", v["wickets"], v["conceded"])
	case engine.Football:
		count("goals", "goal")
		count("assists", "assist")
		add(v["clean_sheets"] > 0, "Clean sheet")
		add(len(parts) == 0, "%d min", v["minutes"])
	case engine.Basketball:
		count("points", "point")
		count("rebounds", "rebound")
		count("assists", "assist")
	case engine.Volleyball:
		count("points", "point")
		count("digs", "dig")
	}
	if len(parts) == 0 {
		return "Played"
	}
	return strings.Join(parts, ", ")
}
