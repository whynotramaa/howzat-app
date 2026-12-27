package form

import (
	"context"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const (
	Measured    = "measured"
	NotEnough   = "not_enough"
	NotMeasured = "not_measured"
)

const (
	Lately = 60
	Season = 366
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
	Counts   raw.JSON
}

func (r Row) read() (counts map[string]int, err error) {
	return counts, r.Counts.Into(&counts)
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

func ForAcademy(ctx context.Context, q *db.Queries, a db.Academy, rules Rules, most int64) (Book, error) {
	b := Book{sport: engine.SportID(a.Sport), rules: rules, rows: map[string][]Row{}}
	rows, err := q.RecentCounts(ctx, db.RecentCountsParams{Sport: a.Sport, AcademyID: a.ID, Most: most})
	if err != nil {
		return b, err
	}
	for _, r := range rows {
		if r.PersonID == nil {
			continue
		}
		b.rows[*r.PersonID] = append(b.rows[*r.PersonID], Row{r.MatchID, r.Title, r.PlayedAt, r.Counts})
	}
	return b, nil
}

func (b Book) Rows(person string) []Row { return b.rows[person] }

func (b Book) Of(person, role string) (State, error) {
	return Judge(b.sport, role, b.rows[person], b.rules)
}

func ForPerson(ctx context.Context, q *db.Queries, sport engine.SportID, academy, person, role string, rules Rules) (State, error) {
	rows, err := q.PersonCounts(ctx, db.PersonCountsParams{Sport: string(sport), PersonID: &person, AcademyID: academy})
	if err != nil {
		return State{}, err
	}
	list := make([]Row, len(rows))
	for i, r := range rows {
		list[i] = Row{r.MatchID, r.Title, r.PlayedAt, r.Counts}
	}
	return Judge(sport, role, list, rules)
}

func Judge(sport engine.SportID, role string, newestFirst []Row, rules Rules) (State, error) {
	out := State{Status: NotMeasured, Needed: rules.Needed, Matches: []Point{}}
	m, ok := measureFor(sport, role)
	if !ok {
		return out, nil
	}
	out.Label, out.Status = m.label, NotEnough
	for _, r := range newestFirst {
		counts, err := r.read()
		if err != nil {
			return out, err
		}
		if v, ok := m.value(counts); ok {
			out.Matches = append(out.Matches, Point{MatchID: r.MatchID, Title: r.Title, PlayedAt: r.PlayedAt, Value: v, Text: m.text(counts)})
		}
		if len(out.Matches) >= max(rules.Needed, rules.Recent+rules.Earlier) {
			break
		}
	}
	out.Played = len(out.Matches)
	out.Recent = average(out.Matches[:min(rules.Recent, out.Played)])
	if out.Played < rules.Needed {
		out.Matches = out.Matches[:min(rules.Recent, out.Played)]
		return out, nil
	}
	out.Before = average(out.Matches[rules.Recent:min(rules.Recent+rules.Earlier, out.Played)])
	out.Matches = out.Matches[:rules.Recent]
	if out.Before == 0 {
		return out, nil
	}
	out.Status = Measured
	change := (out.Recent - out.Before) / out.Before * 100
	if m.lower {
		change = -change
	}
	out.Change = int(change)
	out.Dip = change <= -float64(rules.DropPct)
	return out, nil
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
