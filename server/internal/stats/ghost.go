package stats

import (
	"cmp"
	"slices"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const ghostChoices = 10

type Curve struct {
	Key    string         `json:"key"`
	Label  string         `json:"label"`
	Total  int            `json:"total"`
	Live   bool           `json:"live"`
	Points []engine.Point `json:"points"`
}

type Ghost struct {
	Across  string  `json:"across"`
	Up      string  `json:"up"`
	Current *Curve  `json:"current"`
	Past    *Curve  `json:"past"`
	Choices []Curve `json:"choices"`
}

var axes = map[engine.SportID][2]string{
	engine.Cricket:    {"Balls faced", "Runs"},
	engine.Football:   {"Matches", "Goals and assists"},
	engine.Basketball: {"Minutes", "Points"},
	engine.Volleyball: {"Set", "Points won"},
}

func (s *Service) myGhost(c *web.Context) (any, error) {
	return s.ghost(c, c.Path("sport"), "", c.Viewer.PersonID)
}

func (s *Service) personGhost(c *web.Context) (any, error) {
	if err := access.StudentOrSelf(c, s.Store.Q(), c.Path("person")); err != nil {
		return nil, err
	}
	return s.ghost(c, c.Academy.Sport, c.Academy.ID, c.Path("person"))
}

func (s *Service) ghost(c *web.Context, sport, academy, person string) (Ghost, error) {
	id := engine.SportID(sport)
	out := Ghost{Across: axes[id][0], Up: axes[id][1], Choices: []Curve{}}
	lines, err := loadLines(c, s.Store.Q(), person, sport, academy)
	if err != nil {
		return out, err
	}
	lines = slices.DeleteFunc(lines, func(l line) bool { return !l.counts() })
	var curves []Curve
	if id == engine.Football {
		curves = seasons(lines)
	} else if curves, err = matchCurves(lines); err != nil {
		return out, err
	}
	wanted := c.Query("current")
	if live, err := s.liveCurve(c, academy, person, wanted); err != nil {
		return out, err
	} else if live != nil {
		out.Current = live
	}
	if out.Current == nil {
		at := len(curves) - 1
		if i := slices.IndexFunc(curves, func(v Curve) bool { return v.Key == wanted }); i >= 0 {
			at = i
		}
		if at >= 0 {
			current := curves[at]
			out.Current, curves = &current, slices.Delete(curves, at, at+1)
		}
	}
	slices.Reverse(curves)
	out.Choices = append(out.Choices, curves[:min(len(curves), ghostChoices)]...)
	if len(out.Choices) == 0 {
		return out, nil
	}
	past := slices.MaxFunc(out.Choices, func(a, b Curve) int { return cmp.Compare(a.Total, b.Total) })
	if i := slices.IndexFunc(out.Choices, func(v Curve) bool { return v.Key == c.Query("against") }); i >= 0 {
		past = out.Choices[i]
	}
	out.Past = &past
	return out, nil
}

func matchCurves(lines []line) ([]Curve, error) {
	var out []Curve
	for _, l := range lines {
		curve := Curve{Key: l.MatchID, Label: l.Title}
		if err := l.Progress.Into(&curve.Points); err != nil {
			return nil, err
		}
		if n := len(curve.Points); n > 0 {
			curve.Total = curve.Points[n-1].Value
			out = append(out, curve)
		}
	}
	return out, nil
}

func seasons(lines []line) []Curve {
	var out []Curve
	for _, l := range lines {
		year := l.season()
		if len(out) == 0 || out[len(out)-1].Key != year {
			out = append(out, Curve{Key: year, Label: year + " season"})
		}
		current := &out[len(out)-1]
		current.Total += l.values["contributions"]
		current.Points = append(current.Points, engine.Point{At: len(current.Points) + 1, Value: current.Total})
	}
	return out
}

func (s *Service) liveCurve(c *web.Context, academy, person, match string) (*Curve, error) {
	if match == "" {
		return nil, nil
	}
	q := s.Store.Q()
	m, err := q.GetMatch(c, match)
	if err != nil || m.Status != matches.Live && m.Status != matches.Paused || academy != "" && matches.AcademyOf(m) != academy {
		return nil, nil
	}
	players, err := q.ListMatchPlayers(c, m.ID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(players, func(p db.ListMatchPlayersRow) bool { return p.PersonID != nil && *p.PersonID == person })
	if i < 0 {
		return nil, nil
	}
	game, err := matches.Replay(c, q, m)
	if err != nil {
		return nil, err
	}
	out := &Curve{Key: m.ID, Label: m.Title, Live: true, Points: []engine.Point{}}
	for _, l := range game.Stats() {
		if l.PlayerID == players[i].ID && len(l.Progress) > 0 {
			out.Points, out.Total = l.Progress, l.Progress[len(l.Progress)-1].Value
		}
	}
	return out, nil
}
