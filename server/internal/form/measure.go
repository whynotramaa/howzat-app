package form

import (
	"fmt"

	"github.com/whynotramaa/howzat-app/engine"
)

func measureFor(sport engine.SportID, role string) (measure, bool) {
	switch sport {
	case engine.Cricket:
		if role == "bowler" {
			return measure{label: "Economy", lower: true, value: economy, text: bowlingText}, true
		}
		return measure{label: "Runs", value: runs, text: runsText}, true
	case engine.Football:
		if role == "defender" || role == "goalkeeper" {
			return measure{}, false
		}
		return counted("Goals and assists", "contributions"), true
	case engine.Basketball, engine.Volleyball:
		return counted("Points", "points"), true
	}
	return measure{}, false
}

func counted(label, key string) measure {
	return measure{
		label: label,
		value: func(v map[string]int) (float64, bool) { return float64(v[key]), v["matches"] > 0 },
		text:  func(v map[string]int) string { return fmt.Sprint(v[key]) },
	}
}

func economy(v map[string]int) (float64, bool) {
	if v["balls_bowled"] == 0 {
		return 0, false
	}
	return float64(v["conceded"]) * 6 / float64(v["balls_bowled"]), true
}

func bowlingText(v map[string]int) string { return fmt.Sprintf("%d/%d", v["wickets"], v["conceded"]) }

func runs(v map[string]int) (float64, bool) { return float64(v["runs"]), v["innings"] > 0 }

func runsText(v map[string]int) string {
	if v["not_outs"] > 0 {
		return fmt.Sprintf("%d*", v["runs"])
	}
	return fmt.Sprint(v["runs"])
}
