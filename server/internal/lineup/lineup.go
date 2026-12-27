package lineup

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/whynotramaa/howzat-app/engine"
)

const (
	formWeight       = 0.5
	seasonWeight     = 0.3
	attendanceWeight = 0.2
	provenAfter      = 3
	fourThreeThree   = "4-3-3"
)

type Candidate struct {
	ID         string
	Name       string
	Role       string
	SecondRole string
	Matches    int
	Recent     *float64
	Season     *float64
	Attendance *float64
	Lately     int
	Fact       string
}

type Request struct {
	Sport     engine.SportID
	Formation string
	Players   []Candidate
	Pins      []string
	Removed   []string
}

type Pick struct {
	PersonID string `json:"person_id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Score    int    `json:"score"`
	New      bool   `json:"new"`
	Pinned   bool   `json:"pinned"`
	Reason   string `json:"reason"`
}

type Gap struct {
	Role  string `json:"role"`
	Count int    `json:"count"`
}

type Suggestion struct {
	Size  int    `json:"size"`
	Picks []Pick `json:"picks"`
	Gaps  []Gap  `json:"gaps"`
	Bench []Pick `json:"bench"`
}

type need struct {
	label string
	roles []string
	count int
}

type shape struct {
	size  int
	needs []need
	extra []string
}

var RoleLabels = map[string]string{
	"batter": "Batter", "bowler": "Bowler", "all_rounder": "All-rounder", "keeper": "Keeper",
	"goalkeeper": "Goalkeeper", "defender": "Defender", "midfielder": "Midfielder", "forward": "Forward",
	"guard": "Guard", "centre": "Centre", "setter": "Setter", "outside": "Outside hitter", "opposite": "Opposite", "middle": "Middle blocker", "libero": "Libero",
}

func shapeOf(sport engine.SportID, formation string) (shape, bool) {
	switch sport {
	case engine.Cricket:
		return shape{size: 11, needs: []need{
			{"Wicketkeeper", []string{"keeper"}, 1},
			{"Bowling option", []string{"bowler", "all_rounder"}, 5},
			{"Batter", []string{"batter", "all_rounder"}, 5},
		}, extra: []string{"batter", "bowler", "all_rounder", "keeper"}}, true
	case engine.Football:
		lines, ok := parseFormation(cmp.Or(formation, fourThreeThree))
		if !ok {
			return shape{}, false
		}
		middle := 0
		for _, n := range lines[1 : len(lines)-1] {
			middle += n
		}
		return shape{size: 11, needs: []need{
			{"Goalkeeper", []string{"goalkeeper"}, 1}, {"Defender", []string{"defender"}, lines[0]},
			{"Midfielder", []string{"midfielder"}, middle}, {"Forward", []string{"forward"}, lines[len(lines)-1]},
		}}, true
	case engine.Basketball:
		return shape{
			size:  5,
			needs: []need{{"Guard", []string{"guard"}, 1}, {"Centre or forward", []string{"centre", "forward"}, 1}},
			extra: []string{"guard", "forward", "centre"},
		}, true
	case engine.Volleyball:
		return shape{
			size:  7,
			needs: []need{{"Setter", []string{"setter"}, 1}, {"Libero", []string{"libero"}, 1}},
			extra: []string{"setter", "outside", "opposite", "middle"},
		}, true
	}
	return shape{}, false
}

func parseFormation(text string) ([]int, bool) {
	var lines []int
	total := 0
	for part := range strings.SplitSeq(text, "-") {
		n, err := strconv.Atoi(part)
		if err != nil || n < 1 {
			return nil, false
		}
		lines = append(lines, n)
		total += n
	}
	return lines, len(lines) >= 3 && total == 10
}

type builder struct {
	shape
	left  []Pick
	picks []Pick
	spare map[string]string
}

func Suggest(r Request) (Suggestion, bool) {
	s, ok := shapeOf(r.Sport, r.Formation)
	if !ok {
		return Suggestion{}, false
	}
	b := &builder{shape: s, spare: map[string]string{}}
	b.left = rank(slices.DeleteFunc(slices.Clone(r.Players), func(c Candidate) bool { return slices.Contains(r.Removed, c.ID) }))
	for _, c := range r.Players {
		b.spare[c.ID] = c.SecondRole
	}
	for _, id := range r.Pins {
		if i := slices.IndexFunc(b.left, func(p Pick) bool { return p.PersonID == id }); i >= 0 && len(b.picks) < s.size {
			b.left[i].Pinned = true
			b.take(i, b.left[i].Role)
		}
	}
	out := Suggestion{Size: s.size, Gaps: []Gap{}}
	reserved := 0
	for _, n := range s.needs {
		for b.has(n) < n.count && len(b.picks)+reserved < s.size && (b.fill(n, false) || b.fill(n, true)) {
		}
		if short := min(n.count-b.has(n), s.size-len(b.picks)-reserved); short > 0 {
			out.Gaps = append(out.Gaps, Gap{Role: n.label, Count: short})
			reserved += short
		}
	}
	for len(b.picks)+reserved < s.size && b.fill(need{roles: s.extra}, false) {
	}
	if open := s.size - len(b.picks) - reserved; open > 0 {
		out.Gaps = append(out.Gaps, Gap{Role: "Any role", Count: open})
	}
	order := roleOrder(s)
	slices.SortStableFunc(b.picks, func(x, y Pick) int { return cmp.Compare(order[x.Role], order[y.Role]) })
	out.Picks, out.Bench = b.picks, b.left
	if out.Picks == nil {
		out.Picks = []Pick{}
	}
	return out, true
}

func roleOrder(s shape) map[string]int {
	order := map[string]int{}
	for _, n := range s.needs {
		for _, r := range n.roles {
			order[r] = len(order)
		}
	}
	for _, r := range s.extra {
		if _, ok := order[r]; !ok {
			order[r] = len(order)
		}
	}
	return order
}

func (b *builder) has(n need) int {
	count := 0
	for _, p := range b.picks {
		if slices.Contains(n.roles, p.Role) {
			count++
		}
	}
	return count
}

func (b *builder) fill(n need, second bool) bool {
	for i, p := range b.left {
		role := p.Role
		if second {
			role = b.spare[p.PersonID]
		}
		if slices.Contains(n.roles, role) {
			b.take(i, role)
			return true
		}
	}
	return false
}

func (b *builder) take(i int, role string) {
	p := b.left[i]
	if p.Role != role {
		p.Reason = "Can also play " + strings.ToLower(RoleLabels[role]) + ". " + p.Reason
		p.Role = role
	}
	b.left = slices.Delete(b.left, i, i+1)
	b.picks = append(b.picks, p)
}

func rank(players []Candidate) []Pick {
	type scored struct {
		Pick
		attendance float64
		lately     int
	}
	groups := map[string][]Candidate{}
	for _, p := range players {
		groups[p.Role] = append(groups[p.Role], p)
	}
	var all []scored
	for _, group := range groups {
		for _, p := range group {
			fresh := p.Matches < provenAfter
			score := attendanceWeight * place(group, p, func(c Candidate) *float64 { return c.Attendance })
			if !fresh {
				score += formWeight*place(group, p, func(c Candidate) *float64 { return proven(c, c.Recent) }) + seasonWeight*place(group, p, func(c Candidate) *float64 { return proven(c, c.Season) })
			}
			s := scored{Pick: Pick{PersonID: p.ID, Name: p.Name, Role: p.Role, Score: int(score + 0.5), New: fresh, Reason: reason(p, fresh)}, lately: p.Lately}
			if p.Attendance != nil {
				s.attendance = *p.Attendance
			}
			all = append(all, s)
		}
	}
	slices.SortFunc(all, func(a, b scored) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(b.attendance, a.attendance), cmp.Compare(a.lately, b.lately), cmp.Compare(a.Name, b.Name), cmp.Compare(a.PersonID, b.PersonID))
	})
	out := make([]Pick, len(all))
	for i, s := range all {
		out[i] = s.Pick
	}
	return out
}

func Strengths(players []Candidate) map[string]int {
	groups := map[string][]Candidate{}
	for _, p := range players {
		if proven(p, p.Recent) != nil {
			groups[p.Role] = append(groups[p.Role], p)
		}
	}
	out := map[string]int{}
	for _, group := range groups {
		for _, p := range group {
			if len(group) > 1 {
				out[p.ID] = int(place(group, p, func(c Candidate) *float64 { return c.Recent }) + 0.5)
			}
		}
	}
	return out
}

func proven(c Candidate, v *float64) *float64 {
	if c.Matches < provenAfter {
		return nil
	}
	return v
}

func place(group []Candidate, p Candidate, value func(Candidate) *float64) float64 {
	mine := value(p)
	if mine == nil {
		return 0
	}
	below, others := 0.0, 0.0
	for _, c := range group {
		v := value(c)
		if v == nil || c.ID == p.ID {
			continue
		}
		others++
		switch {
		case *v < *mine:
			below++
		case *v == *mine:
			below += 0.5
		}
	}
	if others == 0 {
		return 100
	}
	return 100 * below / others
}

func reason(p Candidate, fresh bool) string {
	label := RoleLabels[p.Role]
	if label == "" {
		label = "No role set"
	}
	parts := []string{label}
	switch {
	case fresh && p.Matches == 1:
		parts = append(parts, "New, 1 match so far")
	case fresh:
		parts = append(parts, fmt.Sprintf("New, %d matches so far", p.Matches))
	case p.Fact != "":
		parts = append(parts, p.Fact)
	}
	if p.Attendance != nil {
		parts = append(parts, fmt.Sprintf("Attended %.0f%% in 30 days", *p.Attendance))
	}
	return strings.Join(parts, ". ") + "."
}
