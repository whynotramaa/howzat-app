package form

import (
	"fmt"

	"github.com/whynotramaa/howzat-app/engine"
)

const wicketWorth = 20

type Rating struct {
	Value float64
	Known bool
	Fact  string
}

func Rate(sport engine.SportID, role string, rows []Row) (Rating, error) {
	total := map[string]int{}
	for _, r := range rows {
		counts, err := r.read()
		if err != nil {
			return Rating{}, err
		}
		engine.Merge(total, counts)
	}
	return rate(sport, role, total, len(rows)), nil
}

func rate(sport engine.SportID, role string, total map[string]int, played int) Rating {
	matches := total["matches"]
	if matches == 0 {
		return Rating{}
	}
	each := func(n int) float64 { return float64(n) / float64(matches) }
	last := fmt.Sprintf(" over the last %d", played)
	switch {
	case sport == engine.Cricket && role == "bowler":
		runs, ok := economy(total)
		return Rating{Value: -runs, Known: ok, Fact: fmt.Sprintf("Economy %.1f and %s%s", runs, count(total["wickets"], "wicket"), last)}
	case sport == engine.Cricket && role == "all_rounder":
		return Rating{
			Value: each(total["runs"] + wicketWorth*total["wickets"]),
			Known: true,
			Fact:  fmt.Sprintf("%s and %s%s", count(total["runs"], "run"), count(total["wickets"], "wicket"), last),
		}
	case sport == engine.Cricket:
		if total["innings"] == 0 {
			return Rating{}
		}
		return Rating{
			Value: float64(total["runs"]) / float64(max(total["dismissals"], 1)),
			Known: true,
			Fact:  count(total["runs"], "run") + ", " + battingAverage(total) + last,
		}
	case sport == engine.Football && (role == "defender" || role == "goalkeeper"):
		return Rating{Value: each(total["clean_sheets"]), Known: true, Fact: count(total["clean_sheets"], "clean sheet") + last}
	case sport == engine.Football:
		return Rating{Value: each(total["contributions"]), Known: true, Fact: count(total["goals"], "goal") + " and " + count(total["assists"], "assist") + last}
	}
	return Rating{Value: each(total["points"]), Known: true, Fact: fmt.Sprintf("%.1f points a match%s", each(total["points"]), last)}
}

func battingAverage(total map[string]int) string {
	if total["dismissals"] == 0 {
		return "not out"
	}
	return fmt.Sprintf("average %.1f", float64(total["runs"])/float64(total["dismissals"]))
}

func count(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %ss", n, one)
}
