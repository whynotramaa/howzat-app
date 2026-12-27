package engine

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

const (
	RecentMatches = 5
	groupNeeds    = 5
	selfLow       = 5.0
	selfHigh      = 95.0
)

type SkillLevel struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Level   float64 `json:"level"`
	Enough  bool    `json:"enough"`
	Text    string  `json:"text"`
	Against string  `json:"against"`
	Minutes int     `json:"minutes"`
}

type SkillWeb struct {
	Lead   string       `json:"lead"`
	Next   string       `json:"next"`
	Levels []SkillLevel `json:"levels"`
}

type amount func(v map[string]int) (made, of int)

type skillRule struct {
	key, label string
	of         amount
	lower      bool
	needs      int
	show       func(rate float64) string
	trains     []string
}

func each(made, of string) amount {
	return func(v map[string]int) (int, int) { return v[made], v[of] }
}

func summed(made []string, of string) amount {
	return func(v map[string]int) (int, int) {
		n := 0
		for _, key := range made {
			n += v[key]
		}
		return n, v[of]
	}
}

func rate(scale float64, format string) func(float64) string {
	return func(r float64) string { return fmt.Sprintf(format, r*scale) }
}

func every(format string) func(float64) string {
	return func(r float64) string {
		if r == 0 {
			return "Not yet"
		}
		return fmt.Sprintf(format, 1/r)
	}
}

func chances(v map[string]int) (int, int) {
	held := v["catches"] + v["run_outs"] + v["stumpings"]
	return held, held + v["dropped"] + v["missed_run_outs"] + v["missed_stumpings"]
}

var skillRules = map[SportID][]skillRule{
	Cricket: {
		{"scoring", "Scoring", each("runs", "balls"), false, 30, rate(100, "%.0f a 100 balls"), []string{"timing", "shot_selection", "footwork"}},
		{"boundaries", "Boundaries", summed([]string{"fours", "sixes"}, "balls"), false, 30, every("One every %.0f balls"), []string{"timing", "backlift", "playing_pace"}},
		{"rotating", "Rotating strike", each("dots_faced", "balls"), true, 30, rate(100, "%.0f%% dots"), []string{"running", "playing_spin"}},
		{"staying", "Staying in", each("dismissals", "balls"), true, 30, every("Out every %.0f balls"), []string{"defence", "balance", "head_position", "footwork"}},
		{"wickets", "Taking wickets", each("wickets", "balls_bowled"), false, 36, every("One every %.0f balls"), []string{"variation", "spin", "pace", "yorker"}},
		{"tight", "Keeping it tight", each("conceded", "balls_bowled"), true, 36, rate(6, "%.1f an over"), []string{"line", "length", "run_up", "bowling_action", "no_balls", "follow_through"}},
		{"hands", "Safe hands", chances, false, 4, rate(100, "%.0f%% held"), []string{"catching", "wicketkeeping"}},
		{"field", "In the field", summed([]string{"catches", "run_outs", "stumpings"}, "matches"), false, 3, rate(1, "%.2f a match"), []string{"ground_fielding", "throwing", "positioning", "catching"}},
	},
	Football: {
		{"finishing", "Finishing", each("goals", "shots"), false, 6, rate(100, "%.0f%% go in"), []string{"shooting", "heading"}},
		{"accuracy", "On target", each("shots_on_target", "shots"), false, 6, rate(100, "%.0f%% on target"), []string{"shooting", "weak_foot"}},
		{"scoring", "Scoring", each("goals", "minutes"), false, 180, rate(90, "%.1f every 90 minutes"), []string{"shooting", "movement"}},
		{"creating", "Creating", each("assists", "minutes"), false, 180, rate(90, "%.1f every 90 minutes"), []string{"passing", "crossing", "dribbling", "first_touch"}},
		{"shape", "Clean sheets", each("clean_sheets", "matches"), false, 4, rate(100, "%.0f%% of matches"), []string{"marking", "tackling", "positioning", "tracking_back", "handling", "diving"}},
	},
	Basketball: {
		{"field_goals", "Field goals", each("fg_made", "fg_attempts"), false, 15, rate(100, "%.0f%%"), []string{"shooting", "layups"}},
		{"threes", "Three-pointers", each("three_made", "three_attempts"), false, 10, rate(100, "%.0f%%"), []string{"shooting", "spacing"}},
		{"free_throws", "Free throws", each("ft_made", "ft_attempts"), false, 8, rate(100, "%.0f%%"), []string{"free_throws"}},
		{"rebounding", "Rebounding", each("rebounds", "minutes"), false, 60, rate(10, "%.1f every 10 minutes"), []string{"rebounding"}},
		{"creating", "Creating", each("assists", "minutes"), false, 60, rate(10, "%.1f every 10 minutes"), []string{"passing", "screens"}},
		{"care", "Looking after the ball", each("turnovers", "minutes"), true, 60, rate(10, "%.1f lost every 10 minutes"), []string{"dribbling", "passing"}},
		{"defence", "Defence", summed([]string{"steals", "blocks"}, "minutes"), false, 60, rate(10, "%.1f every 10 minutes"), []string{"defence", "footwork"}},
	},
	Volleyball: {
		{"attack", "Attack", each("kills", "attempts"), false, 15, rate(100, "%.0f%% score"), []string{"spiking", "timing"}},
		{"care", "Clean hitting", each("attack_errors", "attempts"), true, 15, rate(100, "%.0f%% errors"), []string{"spiking", "footwork"}},
		{"serve", "Serve", each("aces", "matches"), false, 3, rate(1, "%.1f aces a match"), []string{"serve"}},
		{"serving_in", "Serving in", each("serve_errors", "matches"), true, 3, rate(1, "%.1f errors a match"), []string{"serve"}},
		{"blocking", "Blocking", each("blocks", "matches"), false, 3, rate(1, "%.2f a match"), []string{"blocking"}},
		{"digging", "Digging", each("digs", "matches"), false, 3, rate(1, "%.2f a match"), []string{"digging", "serve_receive", "court_coverage"}},
	},
}

func toward(made, of int, mean float64, pull int) float64 {
	return (float64(made) + mean*float64(pull)) / float64(max(of+pull, 1))
}

func portion(made, of int) float64 { return float64(made) / float64(max(of, 1)) }

func (r skillRule) blank(minutes map[string]int) SkillLevel {
	out := SkillLevel{Key: r.key, Label: r.label, Text: "Not enough yet"}
	for _, skill := range r.trains {
		out.Minutes += minutes[skill]
	}
	return out
}

func SkillsInGroup(sport SportID, person string, group map[string]map[string]int, minutes map[string]int) SkillWeb {
	out := SkillWeb{Levels: []SkillLevel{}}
	for _, r := range skillRules[sport] {
		level := r.blank(minutes)
		made, of := r.of(group[person])
		if of >= r.needs {
			level.Text = r.show(portion(made, of))
			r.rank(&level, person, group)
		}
		out.Levels = append(out.Levels, level)
	}
	out.read("Strongest")
	return out
}

func (r skillRule) rank(level *SkillLevel, person string, group map[string]map[string]int) {
	allMade, allOf := 0, 0
	for _, v := range group {
		if made, of := r.of(v); of >= r.needs {
			allMade += made
			allOf += of
		}
	}
	mean := portion(allMade, allOf)
	score := func(v map[string]int) float64 {
		made, of := r.of(v)
		value := toward(made, of, mean, r.needs)
		if r.lower {
			return -value
		}
		return value
	}
	mine, below, others := score(group[person]), 0.0, 0
	for id, v := range group {
		if _, of := r.of(v); id == person || of < r.needs {
			continue
		}
		others++
		switch theirs := score(v); {
		case theirs < mine:
			below++
		case theirs == mine:
			below += 0.5
		}
	}
	if others+1 < groupNeeds {
		return
	}
	level.Enough = true
	level.Level = math.Round((below + 0.5) / float64(others+1) * 100)
	level.Against = "Group: " + r.show(mean)
}

func SkillsOverTime(sport SportID, matches []map[string]int, minutes map[string]int) SkillWeb {
	out := SkillWeb{Levels: []SkillLevel{}}
	split := max(len(matches)-RecentMatches, 0)
	before, lately := map[string]int{}, map[string]int{}
	for i, v := range matches {
		if i < split {
			Merge(before, v)
		} else {
			Merge(lately, v)
		}
	}
	for _, r := range skillRules[sport] {
		level := r.blank(minutes)
		was, wasOf := r.of(before)
		now, nowOf := r.of(lately)
		if wasOf >= r.needs && nowOf*2 >= r.needs {
			level.Enough = true
			usual := toward(was, wasOf, portion(was+now, wasOf+nowOf), r.needs)
			recent := toward(now, nowOf, usual, r.needs)
			change := math.Log2((recent + 1e-6) / (usual + 1e-6))
			if r.lower {
				change = -change
			}
			level.Level = math.Round(min(max(50+50*change, selfLow), selfHigh))
			level.Text, level.Against = r.show(portion(now, nowOf)), "Before: "+r.show(portion(was, wasOf))
		}
		out.Levels = append(out.Levels, level)
	}
	out.read("Most improved")
	return out
}

func (w *SkillWeb) read(best string) {
	var known []SkillLevel
	for _, l := range w.Levels {
		if l.Enough {
			known = append(known, l)
		}
	}
	if len(known) == 0 {
		w.Lead = "Not enough matches to compare yet"
		return
	}
	slices.SortStableFunc(known, func(a, b SkillLevel) int { return cmp.Compare(b.Level, a.Level) })
	w.Lead = best + ": " + known[0].Label
	if len(known) < 2 {
		return
	}
	most := 1
	for _, l := range known {
		most = max(most, l.Minutes)
	}
	need := func(l SkillLevel) float64 { return 100 - l.Level - 25*float64(l.Minutes)/float64(most) }
	next := slices.MaxFunc(known, func(a, b SkillLevel) int { return cmp.Compare(need(a), need(b)) })
	if next.Level < 60 && next.Key != known[0].Key {
		w.Next = next.Key
	}
}
