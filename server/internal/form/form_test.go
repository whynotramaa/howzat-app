package form

import (
	"fmt"
	"testing"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
)

var rules = Rules{Recent: 5, Needed: 10, Earlier: 20, DropPct: 25}

func batting(runs ...int) []Row {
	rows := make([]Row, len(runs))
	for i, n := range runs {
		rows[i] = Row{MatchID: fmt.Sprint(i), Counts: raw.Of(map[string]int{"matches": 1, "innings": 1, "runs": n, "dismissals": 1, "balls": 20})}
		if n < 0 {
			rows[i].Counts = raw.Of(map[string]int{"matches": 1})
		}
	}
	return rows
}

func repeat(n, times int) []int {
	out := make([]int, times)
	for i := range out {
		out[i] = n
	}
	return out
}

func TestForm(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		role   string
		rows   []Row
		status string
		played int
		change int
		dip    bool
	}{
		"nine matches are not enough":          {"batter", batting(repeat(30, 9)...), NotEnough, 9, 0, false},
		"matches without batting do not count": {"batter", batting(append(repeat(-1, 4), repeat(30, 9)...)...), NotEnough, 9, 0, false},
		"a quarter down is a dip":              {"batter", batting(append(repeat(30, 5), repeat(40, 5)...)...), Measured, 10, -25, true},
		"just under a quarter is not":          {"batter", batting(append(repeat(31, 5), repeat(40, 5)...)...), Measured, 10, -22, false},
		"older matches are left out":           {"batter", batting(append(append(repeat(40, 5), repeat(40, 20)...), repeat(500, 30)...)...), Measured, 25, 0, false},
		"no earlier runs gives no change":      {"batter", batting(append(repeat(30, 5), repeat(0, 5)...)...), NotEnough, 10, 0, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := Judge(engine.Cricket, c.role, c.rows, rules)
			if err != nil || got.Status != c.status || got.Played != c.played || got.Change != c.change || got.Dip != c.dip {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
	if _, err := Judge(engine.Cricket, "batter", []Row{{Counts: raw.JSON("{")}}, rules); err == nil {
		t.Fatal("broken counts were accepted")
	}
}

func TestRating(t *testing.T) {
	t.Parallel()
	got, err := Rate(engine.Cricket, "batter", batting(10, 20, 30))
	if err != nil || !got.Known || got.Value != 20 || got.Fact != "60 runs, average 20.0 over the last 3" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if got, _ := Rate(engine.Cricket, "batter", nil); got.Known {
		t.Fatalf("got %+v", got)
	}
}
