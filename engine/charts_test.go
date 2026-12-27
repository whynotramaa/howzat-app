package engine

import (
	"encoding/json"
	"os"
	"testing"
)

func TestChartsReadOnlyWhatWasScored(t *testing.T) {
	raw, err := os.ReadFile("testdata/cricket_misses.json")
	if err != nil {
		t.Fatal(err)
	}
	var g golden
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	leads := map[string]map[string]string{
		"a1": {
			"shot":    "Most runs through long off: 5 from 1 shot",
			"scored":  "Balls by runs scored. Scores off 60% of them",
			"batting": "Runs a 100 balls",
			"settle":  "Runs a 100 balls",
			"out":     "Bowled most often, 1 of 1",
		},
		"b1": {
			"hit":     "Hit most through long off: 5 from 1 shot",
			"gave":    "Balls by runs scored. Batters score off 67% of them",
			"bowling": "Runs an over",
			"took":    "Caught most often, 1 of 1",
			"hands":   "1 of 1 chances taken",
			"part":    "Had a hand in 1 wicket",
		},
		"b3": {},
	}
	for _, line := range play(t, g).Stats() {
		want, ok := leads[line.PlayerID]
		if !ok {
			continue
		}
		charts := Charts(Cricket, line.Values)
		if len(charts) != len(want) {
			t.Errorf("%s has %d charts, want %d", line.PlayerID, len(charts), len(want))
		}
		for _, c := range charts {
			if c.Lead != want[c.Key] {
				t.Errorf("%s %s says %q, want %q", line.PlayerID, c.Key, c.Lead, want[c.Key])
			}
		}
	}
}

func TestEverySportHasCharts(t *testing.T) {
	for sport, counts := range map[SportID]map[string]int{
		Football:   {"shots": 8, "shots_on_target": 4, "goals": 2, "assists": 1},
		Basketball: {"fg_made": 5, "fg_attempts": 9, "three_made": 1, "three_attempts": 3, "steals": 2},
		Volleyball: {"kills": 6, "attempts": 11, "aces": 2},
	} {
		if len(Charts(sport, counts)) < 2 {
			t.Errorf("%s has too few charts", sport)
		}
		if n := len(Charts(sport, map[string]int{"matches": 1})); n != 0 {
			t.Errorf("%s draws %d charts from nothing", sport, n)
		}
	}
}
