package league

import (
	"cmp"
	"slices"
)

type Member struct {
	ID    string
	Role  string
	Score int
}

func Balance(teams []string, started map[string]Member, members []Member, required [][]string) (map[string]string, map[string]int) {
	placed, totals, sizes := map[string]string{}, map[string]int{}, map[string]int{}
	left := slices.Clone(members)
	slices.SortStableFunc(left, func(a, b Member) int { return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.ID, b.ID)) })
	full := (len(members) + len(started) + len(teams) - 1) / len(teams)
	for team, m := range started {
		totals[team], sizes[team] = m.Score, 1
	}
	put := func(m Member, allowed func(team string) bool) bool {
		best := ""
		for _, t := range teams {
			if sizes[t] >= full || !allowed(t) {
				continue
			}
			if best == "" || totals[t] < totals[best] || totals[t] == totals[best] && sizes[t] < sizes[best] {
				best = t
			}
		}
		if best == "" {
			return false
		}
		placed[m.ID] = best
		totals[best] += m.Score
		sizes[best]++
		return true
	}
	for _, roles := range required {
		has := map[string]bool{}
		for team, m := range started {
			if slices.Contains(roles, m.Role) {
				has[team] = true
			}
		}
		left = slices.DeleteFunc(left, func(m Member) bool {
			if len(has) == len(teams) || !slices.Contains(roles, m.Role) || !put(m, func(t string) bool { return !has[t] }) {
				return false
			}
			has[placed[m.ID]] = true
			return true
		})
	}
	for _, m := range left {
		put(m, func(string) bool { return true })
	}
	return placed, totals
}

func SnakeTurn(teams []string, picks int) string {
	round, at := picks/len(teams), picks%len(teams)
	if round%2 == 1 {
		at = len(teams) - 1 - at
	}
	return teams[at]
}
