package engine

import "fmt"

type StatDef struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Group       string `json:"group"`
	LowerBetter bool   `json:"lower_better"`
}

type Stat struct {
	StatDef `tstype:",extends"`
	Value   *float64 `json:"value"`
	Text    string   `json:"text"`
}

type statRule struct {
	StatDef
	of func(v map[string]int) (float64, bool)
	as string
}

func total(key, label, group string) statRule {
	return statRule{StatDef{Key: key, Label: label, Group: group}, func(v map[string]int) (float64, bool) { return float64(v[key]), true }, "%.0f"}
}

func ratio(key, label, group, top, bottom string, scale float64, as string) statRule {
	return statRule{StatDef{Key: key, Label: label, Group: group}, func(v map[string]int) (float64, bool) {
		if v[bottom] == 0 {
			return 0, false
		}
		return float64(v[top]) / float64(v[bottom]) * scale, true
	}, as}
}

func (r statRule) lower() statRule {
	r.LowerBetter = true
	return r
}

var statRules = map[SportID][]statRule{
	Cricket: {
		total("matches", "Matches", "Career"),
		total("innings", "Innings", "Batting"),
		total("runs", "Runs", "Batting"),
		ratio("batting_average", "Average", "Batting", "runs", "dismissals", 1, "%.1f"),
		ratio("strike_rate", "Strike rate", "Batting", "runs", "balls", 100, "%.1f"),
		{StatDef{Key: "boundary_pct", Label: "Boundary runs", Group: "Batting"}, func(v map[string]int) (float64, bool) {
			return float64(4*v["fours"]+6*v["sixes"]) / float64(max(v["runs"], 1)) * 100, v["runs"] > 0
		}, "%.0f%%"},
		ratio("dot_pct", "Dot balls faced", "Batting", "dots_faced", "balls", 100, "%.0f%%").lower(),
		total("fours", "Fours", "Batting"),
		total("sixes", "Sixes", "Batting"),
		total("not_outs", "Not outs", "Batting"),
		total("lives", "Let-offs", "Batting"),
		total("life_runs", "After let-offs", "Batting"),
		total("wickets", "Wickets", "Bowling"),
		ratio("economy", "Economy", "Bowling", "conceded", "balls_bowled", 6, "%.2f").lower(),
		ratio("bowling_average", "Bowling average", "Bowling", "conceded", "wickets", 1, "%.1f").lower(),
		ratio("bowling_dot_pct", "Dot balls bowled", "Bowling", "dots_bowled", "balls_bowled", 100, "%.0f%%"),
		total("maidens", "Maidens", "Bowling"),
		total("catches", "Catches", "Fielding"),
		total("run_outs", "Run outs", "Fielding"),
		total("stumpings", "Stumpings", "Fielding"),
		{StatDef{Key: "catch_pct", Label: "Catches held", Group: "Fielding"}, func(v map[string]int) (float64, bool) {
			chances := v["catches"] + v["dropped"]
			return float64(v["catches"]) / float64(max(chances, 1)) * 100, chances > 0
		}, "%.0f%%"},
		total("misfields", "Misfields", "Fielding").lower(),
	},
	Football: {
		total("matches", "Appearances", "Career"),
		total("starts", "Starts", "Career"),
		total("minutes", "Minutes", "Career"),
		total("goals", "Goals", "Attack"),
		total("assists", "Assists", "Attack"),
		total("shots", "Shots", "Attack"),
		total("shots_on_target", "Shots on target", "Attack"),
		ratio("shot_accuracy", "Shot accuracy", "Attack", "shots_on_target", "shots", 100, "%.0f%%"),
		total("clean_sheets", "Clean sheets", "Defence"),
		total("saves", "Saves", "Defence"),
		total("yellow_cards", "Yellow cards", "Discipline").lower(),
		total("red_cards", "Red cards", "Discipline").lower(),
	},
	Basketball: {
		total("matches", "Matches", "Career"),
		total("minutes", "Minutes", "Career"),
		total("points", "Points", "Scoring"),
		ratio("points_per_match", "Points a match", "Scoring", "points", "matches", 1, "%.1f"),
		ratio("fg_pct", "Field goals", "Scoring", "fg_made", "fg_attempts", 100, "%.0f%%"),
		ratio("three_pct", "Three-pointers", "Scoring", "three_made", "three_attempts", 100, "%.0f%%"),
		ratio("ft_pct", "Free throws", "Scoring", "ft_made", "ft_attempts", 100, "%.0f%%"),
		total("rebounds", "Rebounds", "Play"),
		total("offensive_rebounds", "Offensive rebounds", "Play"),
		total("defensive_rebounds", "Defensive rebounds", "Play"),
		total("assists", "Assists", "Play"),
		total("steals", "Steals", "Play"),
		total("blocks", "Blocks", "Play"),
		total("turnovers", "Turnovers", "Play").lower(),
		total("fouls", "Fouls", "Play").lower(),
	},
	Volleyball: {
		total("matches", "Matches", "Career"),
		total("points", "Points", "Attack"),
		total("kills", "Kills", "Attack"),
		total("attack_errors", "Attack errors", "Attack").lower(),
		{StatDef{Key: "attack_pct", Label: "Attack", Group: "Attack"}, func(v map[string]int) (float64, bool) {
			return float64(v["kills"]-v["attack_errors"]) / float64(max(v["attempts"], 1)) * 100, v["attempts"] > 0
		}, "%.0f%%"},
		total("aces", "Aces", "Serve"),
		total("serve_errors", "Serve errors", "Serve").lower(),
		total("blocks", "Blocks", "Defence"),
		total("digs", "Digs", "Defence"),
	},
}

func Derive(sport SportID, totals map[string]int) []Stat {
	rules := statRules[sport]
	out := make([]Stat, 0, len(rules))
	for _, r := range rules {
		s := Stat{StatDef: r.StatDef, Text: "-"}
		if v, ok := r.of(totals); ok {
			s.Value, s.Text = &v, fmt.Sprintf(r.as, v)
		}
		out = append(out, s)
	}
	return out
}

func Headlines(sport SportID, role string) []string {
	switch sport {
	case Cricket:
		if role == "bowler" {
			return []string{"wickets", "economy", "bowling_average", "matches"}
		}
		if role == "all_rounder" {
			return []string{"runs", "batting_average", "wickets", "economy"}
		}
		return []string{"runs", "batting_average", "strike_rate", "matches"}
	case Football:
		if role == "goalkeeper" {
			return []string{"matches", "clean_sheets", "saves", "minutes"}
		}
		if role == "defender" {
			return []string{"matches", "clean_sheets", "goals", "assists"}
		}
		return []string{"goals", "assists", "matches", "shot_accuracy"}
	case Basketball:
		return []string{"points_per_match", "rebounds", "assists", "fg_pct"}
	case Volleyball:
		return []string{"points", "kills", "aces", "blocks"}
	}
	return nil
}

func Merge(into, from map[string]int) {
	for k, v := range from {
		into[k] += v
	}
}
