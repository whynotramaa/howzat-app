package engine

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
)

const (
	duelNeeds   = 12
	duelPull    = 24
	duelEdge    = 0.12
	stripLength = 18
	pairNeeds   = 3
	pairPull    = 2
	shownRows   = 12
)

type Verdict string

const (
	Ahead  Verdict = "ahead"
	Even   Verdict = "even"
	Behind Verdict = "behind"
	Early  Verdict = "early"
)

type Duel struct {
	Rival   string  `json:"rival"`
	Balls   int     `json:"balls"`
	Runs    int     `json:"runs"`
	Dots    int     `json:"dots"`
	Fours   int     `json:"fours"`
	Sixes   int     `json:"sixes"`
	Outs    int     `json:"outs"`
	Strip   []int   `json:"strip"`
	Verdict Verdict `json:"verdict"`
	Text    string  `json:"text"`
}

type Pair struct {
	Partner string  `json:"partner"`
	Stands  int     `json:"stands"`
	Broken  int     `json:"broken"`
	Runs    int     `json:"runs"`
	Balls   int     `json:"balls"`
	Best    int     `json:"best"`
	Average float64 `json:"average"`
	Enough  bool    `json:"enough"`
	Text    string  `json:"text"`
}

type duelSum struct {
	Duel
	over float64
}

func top[T any](rows []T) []T { return rows[:min(len(rows), shownRows)] }

func Duels(games [][]Delivery, person string, bowling bool, par Par) []Duel {
	found := map[string]*duelSum{}
	for _, balls := range games {
		for _, d := range balls {
			me, rival := d.Batter, d.Bowler
			if bowling {
				me, rival = rival, me
			}
			if me != person || d.Wide {
				continue
			}
			sum, ok := found[rival]
			if !ok {
				sum = &duelSum{Duel: Duel{Rival: rival}}
				found[rival] = sum
			}
			sum.add(d, par)
		}
	}
	rows := make([]Duel, 0, len(found))
	for _, sum := range found {
		rows = append(rows, sum.read(bowling))
	}
	slices.SortFunc(rows, func(a, b Duel) int {
		return cmp.Or(b.Balls-a.Balls, b.Runs-a.Runs, cmp.Compare(a.Rival, b.Rival))
	})
	return top(rows)
}

func (s *duelSum) add(d Delivery, par Par) {
	s.Balls++
	s.Runs += d.Runs
	s.over += par.over(d)
	mark := d.Runs
	switch {
	case d.Out != "" && d.BowlerWicket():
		s.Outs++
		mark = -1
	case d.Runs == 0:
		s.Dots++
	case d.Boundary && d.Runs == 4:
		s.Fours++
	case d.Boundary && d.Runs == 6:
		s.Sixes++
	}
	s.Strip = append(s.Strip, mark)
}

func (s *duelSum) read(bowling bool) Duel {
	out := s.Duel
	out.Strip = out.Strip[max(0, len(out.Strip)-stripLength):]
	out.Text = fmt.Sprintf("%s off %d", plural(out.Runs, "run"), out.Balls)
	switch {
	case bowling && out.Outs > 0:
		out.Text = fmt.Sprintf("%s for %s in %s", plural(out.Outs, "wicket"), plural(out.Runs, "run"), plural(out.Balls, "ball"))
	case out.Outs > 0:
		out.Text += fmt.Sprintf(", out %s", times(out.Outs))
	}
	edge := s.over / float64(s.Balls+duelPull)
	if bowling {
		edge = -edge
	}
	switch {
	case out.Balls < duelNeeds:
		out.Verdict = Early
	case edge > duelEdge:
		out.Verdict = Ahead
	case edge < -duelEdge:
		out.Verdict = Behind
	default:
		out.Verdict = Even
	}
	return out
}

func times(n int) string {
	switch n {
	case 1:
		return "once"
	case 2:
		return "twice"
	}
	return fmt.Sprintf("%d times", n)
}

type stand struct{ game, innings, stand int }

func Pairs(games [][]Delivery, person string) []Pair {
	type tally struct {
		Pair
		runs   map[stand]int
		broken map[stand]bool
	}
	found := map[string]*tally{}
	for game, balls := range games {
		for _, d := range balls {
			partner := ""
			switch person {
			case d.Batter:
				partner = d.Partner
			case d.Partner:
				partner = d.Batter
			default:
				continue
			}
			sum, ok := found[partner]
			if !ok {
				sum = &tally{Pair: Pair{Partner: partner}, runs: map[stand]int{}, broken: map[stand]bool{}}
				found[partner] = sum
			}
			key := stand{game, d.Innings, d.Stand}
			sum.runs[key] += d.Total
			sum.Runs += d.Total
			if !d.Wide {
				sum.Balls++
			}
			if d.Out != "" {
				sum.broken[key] = true
			}
		}
	}
	rows := make([]Pair, 0, len(found))
	for _, sum := range found {
		p := sum.Pair
		p.Stands, p.Broken = len(sum.runs), len(sum.broken)
		p.Best = slices.Max(slices.Collect(maps.Values(sum.runs)))
		p.Average = tidy(float64(p.Runs) / float64(p.Stands))
		p.Enough = p.Stands >= pairNeeds
		p.Text = fmt.Sprintf("%s in %s, best %d", plural(p.Runs, "run"), plural(p.Stands, "stand"), p.Best)
		rows = append(rows, p)
	}
	mean := typicalStand(rows)
	rank := func(p Pair) float64 { return (float64(p.Runs) + mean*pairPull) / float64(p.Stands+pairPull) }
	slices.SortFunc(rows, func(a, b Pair) int {
		return cmp.Or(cmp.Compare(rank(b), rank(a)), b.Runs-a.Runs, cmp.Compare(a.Partner, b.Partner))
	})
	return top(rows)
}

func typicalStand(rows []Pair) float64 {
	runs, stands := 0, 0
	for _, p := range rows {
		runs += p.Runs
		stands += p.Stands
	}
	return float64(runs) / math.Max(float64(stands), 1)
}
