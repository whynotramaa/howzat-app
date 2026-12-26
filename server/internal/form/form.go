package form

import (
	"context"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const (
	Measured    = "measured"
	NotEnough   = "not_enough"
	NotMeasured = "not_measured"
)

type Rules struct {
	Recent  int
	Needed  int
	Earlier int
	DropPct int
}

type State struct {
	Status  string  `json:"status"`
	Played  int     `json:"played"`
	Needed  int     `json:"needed"`
	Label   string  `json:"label"`
	Recent  float64 `json:"recent"`
	Before  float64 `json:"before"`
	Change  int     `json:"change"`
	Dip     bool    `json:"dip"`
	Matches []Point `json:"matches"`
}

type Point struct {
	MatchID  string  `json:"match_id"`
	Title    string  `json:"title"`
	PlayedAt string  `json:"played_at"`
	Value    float64 `json:"value"`
	Text     string  `json:"text"`
}

type Row struct {
	MatchID  string
	Title    string
	PlayedAt string
	Counts   map[string]int
}

type measure struct {
	label string
	lower bool
	value func(v map[string]int) (float64, bool)
	text  func(v map[string]int) string
}

type Book struct {
	sport engine.SportID
	rules Rules
	rows  map[string][]Row
}

func ForAcademy(ctx context.Context, q *db.Queries, a db.Academy, rules Rules) (Book, error) {
	b := Book{sport: engine.SportID(a.Sport), rules: rules, rows: map[string][]Row{}}
	rows, err := q.RecentCounts(ctx, db.RecentCountsParams{Sport: a.Sport, AcademyID: &a.ID})
	if err != nil {
		return b, err
	}
	for _, r := range rows {
		if r.PersonID == nil {
			continue
		}
		row := Row{MatchID: r.MatchID, Title: r.Title, PlayedAt: r.PlayedAt}
		if err := r.Counts.Into(&row.Counts); err != nil {
			return b, err
		}
		b.rows[*r.PersonID] = append(b.rows[*r.PersonID], row)
	}
	return b, nil
}

func (b Book) Rows(person string) []Row { return b.rows[person] }

func (b Book) Of(person, role string) State { return Judge(b.sport, role, b.rows[person], b.rules) }

func ForPerson(ctx context.Context, q *db.Queries, sport engine.SportID, academy, person, role string, rules Rules) (State, error) {
	rows, err := q.PersonCounts(ctx, db.PersonCountsParams{Sport: string(sport), PersonID: &person, AcademyID: academy})
	if err != nil {
		return State{}, err
	}
	list := make([]Row, len(rows))
	for i, r := range rows {
		list[i] = Row{MatchID: r.MatchID, Title: r.Title, PlayedAt: r.PlayedAt}
		if err := r.Counts.Into(&list[i].Counts); err != nil {
			return State{}, err
		}
	}
	return Judge(sport, role, list, rules), nil
}

func Judge(sport engine.SportID, role string, newestFirst []Row, rules Rules) State {
	out := State{Status: NotMeasured, Needed: rules.Needed, Matches: []Point{}}
	m, ok := measureFor(sport, role)
	if !ok {
		return out
	}
	out.Label, out.Status = m.label, NotEnough
	for _, r := range newestFirst {
		if v, ok := m.value(r.Counts); ok {
			out.Matches = append(out.Matches, Point{MatchID: r.MatchID, Title: r.Title, PlayedAt: r.PlayedAt, Value: v, Text: m.text(r.Counts)})
		}
	}
	out.Played = len(out.Matches)
	out.Recent = average(out.Matches[:min(rules.Recent, out.Played)])
	if out.Played < rules.Needed {
		out.Matches = out.Matches[:min(rules.Recent, out.Played)]
		return out
	}
	out.Before = average(out.Matches[rules.Recent:min(rules.Recent+rules.Earlier, out.Played)])
	out.Matches = out.Matches[:rules.Recent]
	if out.Before == 0 {
		return out
	}
	out.Status = Measured
	change := (out.Recent - out.Before) / out.Before * 100
	if m.lower {
		change = -change
	}
	out.Change = int(change)
	out.Dip = change <= -float64(rules.DropPct)
	return out
}

func average(points []Point) float64 {
	if len(points) == 0 {
		return 0
	}
	sum := 0.0
	for _, p := range points {
		sum += p.Value
	}
	return sum / float64(len(points))
}
