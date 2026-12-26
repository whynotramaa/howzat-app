package league

import (
	"errors"
	"fmt"
	"slices"
)

const (
	League   = "league"
	Group    = "group"
	Knockout = "knockout"
)

type Fixture struct {
	Stage    string
	Group    int
	Round    int
	Position int
	Home     string
	Away     string
	HomeFrom string
	AwayFrom string
	Bye      bool
}

type Plan struct {
	Format  string
	Double  bool
	Groups  int
	Advance int
}

var ErrShape = errors.New("the teams don't fit this format")

func Winner(round, position int) string { return fmt.Sprintf("winner:%d:%d", round, position) }

func Ranked(group, rank int) string { return fmt.Sprintf("rank:%d:%d", group, rank) }

func Draw(p Plan, seeded []string) ([]Fixture, map[string]int, error) {
	if len(seeded) < 2 {
		return nil, nil, ErrShape
	}
	switch p.Format {
	case League:
		return number(robin(seeded, p.Double, League, 0)), nil, nil
	case Knockout:
		return bracket(entries(seeded)), nil, nil
	}
	if p.Groups < 2 || p.Advance < 1 || len(seeded) < p.Groups*max(2, p.Advance) {
		return nil, nil, ErrShape
	}
	pools := make([][]string, p.Groups)
	groupOf := map[string]int{}
	for i, team := range seeded {
		g := i % p.Groups
		if (i/p.Groups)%2 == 1 {
			g = p.Groups - 1 - g
		}
		pools[g] = append(pools[g], team)
		groupOf[team] = g + 1
	}
	var out []Fixture
	for g, pool := range pools {
		out = append(out, robin(pool, p.Double, Group, g+1)...)
	}
	return append(number(out), bracket(qualifiers(p.Groups, p.Advance))...), groupOf, nil
}

func robin(teams []string, double bool, stage string, group int) []Fixture {
	ring := slices.Clone(teams)
	if len(ring)%2 == 1 {
		ring = append(ring, "")
	}
	n := len(ring)
	var out []Fixture
	for round := range n - 1 {
		for i := range n / 2 {
			home, away := ring[i], ring[n-1-i]
			if home == "" || away == "" {
				continue
			}
			if (i == 0 && round%2 == 1) || (i > 0 && i%2 == 1) {
				home, away = away, home
			}
			out = append(out, Fixture{Stage: stage, Group: group, Round: round + 1, Home: home, Away: away})
		}
		ring = append([]string{ring[0], ring[n-1]}, ring[1:n-1]...)
	}
	if double {
		for _, f := range slices.Clone(out) {
			f.Round, f.Home, f.Away = f.Round+n-1, f.Away, f.Home
			out = append(out, f)
		}
	}
	return out
}

func number(fixtures []Fixture) []Fixture {
	slices.SortStableFunc(fixtures, func(a, b Fixture) int { return a.Round - b.Round })
	next := map[int]int{}
	for i := range fixtures {
		next[fixtures[i].Round]++
		fixtures[i].Position = next[fixtures[i].Round]
	}
	return fixtures
}

type entry struct {
	team  string
	from  string
	group int
}

func entries(teams []string) []entry {
	out := make([]entry, len(teams))
	for i, t := range teams {
		out[i] = entry{team: t}
	}
	return out
}

func qualifiers(groups, advance int) []entry {
	tier := func(rank, shift int) []entry {
		out := make([]entry, groups)
		for i := range groups {
			g := (i+shift)%groups + 1
			out[i] = entry{from: Ranked(g, rank), group: g}
		}
		return out
	}
	best, clashes := []entry(nil), groups*advance+1
	combinations := 1
	for range advance - 1 {
		combinations *= groups
	}
	for n := range combinations {
		list := tier(1, 0)
		for rank, rest := 2, n; rank <= advance; rank, rest = rank+1, rest/groups {
			list = append(list, tier(rank, rest%groups)...)
		}
		if c := sameGroupTies(list); c < clashes {
			best, clashes = list, c
		}
	}
	return best
}

func sameGroupTies(list []entry) int {
	order := seedOrder(len(list))
	n := 0
	for i := 0; i < len(order); i += 2 {
		if order[i] < len(list) && order[i+1] < len(list) && list[order[i]].group == list[order[i+1]].group {
			n++
		}
	}
	return n
}

func seedOrder(teams int) []int {
	order := []int{0}
	for len(order) < teams {
		size := len(order) * 2
		next := make([]int, 0, size)
		for _, s := range order {
			next = append(next, s, size-1-s)
		}
		order = next
	}
	return order
}

func bracket(list []entry) []Fixture {
	order := seedOrder(len(list))
	var out []Fixture
	for i := 0; i < len(order); i += 2 {
		f := Fixture{Stage: Knockout, Round: 1, Position: i/2 + 1}
		f.Home, f.HomeFrom = list[order[i]].team, list[order[i]].from
		if order[i+1] < len(list) {
			f.Away, f.AwayFrom = list[order[i+1]].team, list[order[i+1]].from
		} else {
			f.Bye = true
		}
		out = append(out, f)
	}
	for round, size := 2, len(order)/4; size >= 1; round, size = round+1, size/2 {
		for p := 1; p <= size; p++ {
			out = append(out, Fixture{Stage: Knockout, Round: round, Position: p, HomeFrom: Winner(round-1, 2*p-1), AwayFrom: Winner(round-1, 2*p)})
		}
	}
	return out
}
