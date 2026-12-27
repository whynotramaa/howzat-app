package lineup

import (
	"fmt"
	"strings"
	"testing"

	"github.com/whynotramaa/howzat-app/engine"
)

func number(v float64) *float64 { return &v }

func squad(roles map[string]int) []Candidate {
	var out []Candidate
	for role, n := range roles {
		for i := range n {
			out = append(out, Candidate{
				ID:         fmt.Sprintf("%s%d", role, i),
				Name:       fmt.Sprintf("%s %d", role, i),
				Role:       role,
				Matches:    5,
				Recent:     number(float64(i)),
				Season:     number(float64(i)),
				Attendance: number(50),
			})
		}
	}
	return out
}

func count(s Suggestion, roles ...string) (n int) {
	for _, p := range s.Picks {
		for _, r := range roles {
			if p.Role == r {
				n++
			}
		}
	}
	return n
}

func suggest(t *testing.T, r Request) Suggestion {
	t.Helper()
	s, ok := Suggest(r)
	if !ok {
		t.Fatal("refused")
	}
	return s
}

func TestCricketBalance(t *testing.T) {
	s := suggest(t, Request{Sport: engine.Cricket, Players: squad(map[string]int{"batter": 3, "all_rounder": 4, "bowler": 5, "keeper": 2})})
	if len(s.Picks) != 11 || len(s.Gaps) != 0 || count(s, "keeper") < 1 || count(s, "bowler", "all_rounder") < 5 || count(s, "batter", "all_rounder") < 5 {
		t.Fatalf("got %+v", s)
	}
}

func TestMissingRoleLeavesAnEmptySlot(t *testing.T) {
	s := suggest(t, Request{Sport: engine.Cricket, Players: squad(map[string]int{"batter": 9, "bowler": 9})})
	if len(s.Picks) != 10 || len(s.Gaps) != 1 || s.Gaps[0] != (Gap{"Wicketkeeper", 1}) {
		t.Fatalf("got %d picks, gaps %+v", len(s.Picks), s.Gaps)
	}
	s = suggest(t, Request{Sport: engine.Football, Players: squad(map[string]int{"goalkeeper": 1, "defender": 2, "midfielder": 6, "forward": 6})})
	if len(s.Picks) != 9 || len(s.Gaps) != 1 || s.Gaps[0] != (Gap{"Defender", 2}) {
		t.Fatalf("got %d picks, gaps %+v", len(s.Picks), s.Gaps)
	}
}

func TestSecondPositionFillsAGap(t *testing.T) {
	players := squad(map[string]int{"goalkeeper": 1, "defender": 3, "midfielder": 4, "forward": 3})
	for i := range players {
		if players[i].ID == "midfielder0" {
			players[i].SecondRole = "defender"
		}
	}
	s := suggest(t, Request{Sport: engine.Football, Players: players})
	if len(s.Picks) != 11 || count(s, "defender") != 4 {
		t.Fatalf("got %+v", s)
	}
}

func TestPinsRemovalsAndNewPlayers(t *testing.T) {
	players := squad(map[string]int{"guard": 4, "forward": 3, "centre": 1})
	players = append(players, Candidate{ID: "new", Name: "New", Role: "guard", Matches: 1, Recent: number(99), Attendance: number(100)})
	s := suggest(t, Request{Sport: engine.Basketball, Players: players, Pins: []string{"guard0"}, Removed: []string{"centre0"}})
	seen := map[string]Pick{}
	for _, p := range append(s.Picks, s.Bench...) {
		seen[p.PersonID] = p
	}
	if !seen["guard0"].Pinned || seen["centre0"].Name != "" {
		t.Fatalf("got %+v", s)
	}
	if n := seen["new"]; !n.New || n.Score != 20 || !strings.Contains(n.Reason, "New, 1 match so far") {
		t.Fatalf("new player %+v", n)
	}
}

func TestVolleyballHasOneLibero(t *testing.T) {
	s := suggest(t, Request{Sport: engine.Volleyball, Players: squad(map[string]int{"setter": 2, "outside": 3, "middle": 2, "libero": 3})})
	if len(s.Picks) != 7 || count(s, "libero") != 1 {
		t.Fatalf("got %+v", s)
	}
}

func TestBadFormation(t *testing.T) {
	for _, f := range []string{"4-4", "4-4-3", "a-b-c", "0-5-5"} {
		if _, ok := Suggest(Request{Sport: engine.Football, Formation: f}); ok {
			t.Errorf("%s was accepted", f)
		}
	}
}
