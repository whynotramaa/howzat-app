package engine

import (
	"fmt"
	"slices"
	"strings"
)

type ChartKind string

const (
	GroundChart ChartKind = "ground"
	MixChart    ChartKind = "mix"
	CurveChart  ChartKind = "curve"
	SliceChart  ChartKind = "slices"
	RingChart   ChartKind = "rings"
	FunnelChart ChartKind = "funnel"
	TallyChart  ChartKind = "tally"
)

type Chart struct {
	Key   string      `json:"key"`
	Kind  ChartKind   `json:"kind"`
	Group string      `json:"group"`
	Title string      `json:"title"`
	Lead  string      `json:"lead"`
	Total int         `json:"total"`
	Next  int         `json:"next"`
	Parts []ChartPart `json:"parts"`
}

type ChartPart struct {
	Label string  `json:"label"`
	Value float64 `json:"value"`
	Of    float64 `json:"of"`
	Text  string  `json:"text"`
	Note  string  `json:"note"`
}

var CricketZones = []string{"Fine leg", "Square leg", "Midwicket", "Long on", "Long off", "Cover", "Point", "Third man"}

var (
	stageNames  = [3]string{"Opening overs", "Middle overs", "Closing overs"}
	settleNames = [3]string{"First 10 balls", "Next 10", "After 20"}
	runNames    = [7]string{"Dots", "1s", "2s", "3s", "4s", "5s", "6s"}
)

func Charts(sport SportID, v map[string]int) []Chart {
	var all []Chart
	switch sport {
	case Cricket:
		all = cricketCharts(v)
	case Football:
		all = footballCharts(v)
	case Basketball:
		all = basketballCharts(v)
	case Volleyball:
		all = volleyballCharts(v)
	}
	return slices.DeleteFunc(all, func(c Chart) bool { return c.Total == 0 })
}

func cricketCharts(v map[string]int) []Chart {
	hand := v["wickets"] + v["catches"] + v["run_outs"] + v["stumpings"] - v["own_catches"]
	return []Chart{
		ground(v, "shot", "Batting", "Where the runs go", "Most runs through %s: %d from %s"),
		runMix(v, "scored", "Batting", "How the runs come", "Balls by runs scored. Scores off %.0f%% of them"),
		rates(v, "batting", "Batting", "Through the innings", stageNames, 100, "%.0f", "runs a 100 balls", false),
		rates(v, "settle", "Batting", "Getting set", settleNames, 100, "%.0f", "runs a 100 balls", false),
		kindsOf(v, "out_", "Batting", "How the innings ends", []string{"caught", "bowled", "lbw", "run_out", "stumped", "hit_wicket", "hit_twice", "obstructing", "timed_out", "retired_out"}, "%s most often, %d of %d"),
		ground(v, "hit", "Bowling", "Where batters hit", "Hit most through %s: %d from %s"),
		runMix(v, "gave", "Bowling", "What batters score", "Balls by runs scored. Batters score off %.0f%% of them"),
		rates(v, "bowling", "Bowling", "Through the overs", stageNames, 6, "%.1f", "runs an over", true),
		kindsOf(v, "took_", "Bowling", "How the wickets come", []string{"caught", "bowled", "lbw", "stumped", "hit_wicket"}, "%s most often, %d of %d"),
		rings("hands", "Fielding", "Safe hands", "%d of %d chances taken", []ring{
			{"Catches", v["catches"], v["catches"] + v["dropped"]},
			{"Run outs", v["run_outs"], v["run_outs"] + v["missed_run_outs"]},
			{"Stumpings", v["stumpings"], v["stumpings"] + v["missed_stumpings"]},
		}),
		tally("part", "Career", "Batters sent back", "Had a hand in %s", "wicket", hand, []ring{
			{"Bowling", v["wickets"], 0}, {"Catches", v["catches"], 0}, {"Run outs", v["run_outs"], 0}, {"Stumpings", v["stumpings"], 0},
		}),
	}
}

func footballCharts(v map[string]int) []Chart {
	return []Chart{
		funnel("finishing", "Attack", "From shot to goal", "%.0f%% of shots go in", []ring{{"Shots", v["shots"], 0}, {"On target", v["shots_on_target"], 0}, {"Goals", v["goals"], 0}}),
		tally("made", "Career", "Goals made", "Had a part in %s", "goal", v["goals"]+v["assists"], []ring{{"Scored", v["goals"], 0}, {"Set up", v["assists"], 0}}),
	}
}

func basketballCharts(v map[string]int) []Chart {
	twos, tries := v["fg_made"]-v["three_made"], v["fg_attempts"]-v["three_attempts"]
	return []Chart{
		rings("shooting", "Scoring", "Shots that drop", "%d of %d shots made", []ring{
			{"Two-pointers", twos, tries}, {"Three-pointers", v["three_made"], v["three_attempts"]}, {"Free throws", v["ft_made"], v["ft_attempts"]},
		}),
		parts("points", "Scoring", "Where the points come from", "%s give the most, %d of %d", []ring{
			{"Two-pointers", twos * 2, 0}, {"Three-pointers", v["three_made"] * 3, 0}, {"Free throws", v["ft_made"], 0},
		}),
		parts("work", "Play", "Extra work", "%s most, %d of %d", []ring{
			{"Rebounds", v["rebounds"], 0}, {"Assists", v["assists"], 0}, {"Steals", v["steals"], 0}, {"Blocks", v["blocks"], 0},
		}),
	}
}

func volleyballCharts(v map[string]int) []Chart {
	return []Chart{
		parts("points", "Attack", "Where the points come from", "%s give the most, %d of %d", []ring{
			{"Kills", v["kills"], 0}, {"Aces", v["aces"], 0}, {"Blocks", v["blocks"], 0},
		}),
		rings("attack", "Attack", "Attacks that score", "%d of %d attacks score", []ring{{"Kills", v["kills"], v["attempts"]}}),
	}
}

type ring struct {
	label    string
	made, of int
}

func share(made, of int) float64 { return float64(made) / float64(max(of, 1)) * 100 }

func ground(v map[string]int, side, group, title, lead string) Chart {
	c := Chart{Key: side, Kind: GroundChart, Group: group, Title: title}
	best := 0
	for i, zone := range CricketZones {
		runs, balls := v[fmt.Sprintf("%s_%d_runs", side, i+1)], v[fmt.Sprintf("%s_%d_balls", side, i+1)]
		c.Total += runs
		c.Parts = append(c.Parts, ChartPart{Label: zone, Value: float64(runs), Text: fmt.Sprint(runs), Note: plural(balls, "shot")})
		if runs > best {
			best, c.Lead = runs, fmt.Sprintf(lead, strings.ToLower(zone), runs, plural(balls, "shot"))
		}
	}
	return c
}

func runMix(v map[string]int, side, group, title, lead string) Chart {
	c := Chart{Key: side, Kind: MixChart, Group: group, Title: title}
	for runs := range runNames {
		c.Total += v[fmt.Sprintf("%s_%d", side, runs)]
	}
	for runs, name := range runNames {
		if n := v[fmt.Sprintf("%s_%d", side, runs)]; n > 0 {
			c.Parts = append(c.Parts, ChartPart{Label: name, Value: float64(n), Text: fmt.Sprint(n), Note: fmt.Sprintf("%.0f%%", share(n, c.Total))})
		}
	}
	c.Lead = fmt.Sprintf(lead, 100-share(v[side+"_0"], c.Total))
	return c
}

func rates(v map[string]int, side, group, title string, names [3]string, scale float64, as, unit string, wickets bool) Chart {
	c := Chart{Key: side, Kind: CurveChart, Group: group, Title: title, Lead: strings.ToUpper(unit[:1]) + unit[1:]}
	for i, name := range names {
		key := func(what string) int { return v[fmt.Sprintf("%s_%d_%s", side, i+1, what)] }
		runs, balls := key("runs"), key("balls")
		if balls == 0 {
			continue
		}
		c.Total += balls
		value := float64(runs) / float64(balls) * scale
		note := fmt.Sprintf("%d off %d", runs, balls)
		if wickets {
			note = plural(key("wickets"), "wicket")
		}
		c.Parts = append(c.Parts, ChartPart{Label: name, Value: value, Text: fmt.Sprintf(as, value), Note: note})
	}
	return c
}

func kindsOf(v map[string]int, prefix, group, title string, kinds []string, lead string) Chart {
	rows := make([]ring, len(kinds))
	for i, kind := range kinds {
		label := strings.ReplaceAll(kind, "_", " ")
		if kind == "lbw" {
			label = "LBW"
		}
		rows[i] = ring{strings.ToUpper(label[:1]) + label[1:], v[prefix+kind], 0}
	}
	return parts(strings.TrimSuffix(prefix, "_"), group, title, lead, rows)
}

func parts(key, group, title, lead string, rows []ring) Chart {
	c := Chart{Key: key, Kind: SliceChart, Group: group, Title: title}
	rows = slices.DeleteFunc(slices.Clone(rows), func(r ring) bool { return r.made <= 0 })
	slices.SortStableFunc(rows, func(a, b ring) int { return b.made - a.made })
	for _, r := range rows {
		c.Total += r.made
	}
	for _, r := range rows {
		c.Parts = append(c.Parts, ChartPart{Label: r.label, Value: float64(r.made), Text: fmt.Sprint(r.made), Note: fmt.Sprintf("%.0f%%", share(r.made, c.Total))})
	}
	if len(rows) > 0 {
		c.Lead = fmt.Sprintf(lead, rows[0].label, rows[0].made, c.Total)
	}
	return c
}

func rings(key, group, title, lead string, rows []ring) Chart {
	c := Chart{Key: key, Kind: RingChart, Group: group, Title: title}
	made := 0
	for _, r := range rows {
		if r.of == 0 {
			continue
		}
		made += r.made
		c.Total += r.of
		c.Parts = append(c.Parts, ChartPart{Label: r.label, Value: float64(r.made), Of: float64(r.of), Text: fmt.Sprintf("%.0f%%", share(r.made, r.of)), Note: fmt.Sprintf("%d of %d", r.made, r.of)})
	}
	c.Lead = fmt.Sprintf(lead, made, c.Total)
	return c
}

func funnel(key, group, title, lead string, rows []ring) Chart {
	c := Chart{Key: key, Kind: FunnelChart, Group: group, Title: title, Total: rows[0].made}
	for _, r := range rows {
		c.Parts = append(c.Parts, ChartPart{Label: r.label, Value: float64(r.made), Text: fmt.Sprint(r.made), Note: fmt.Sprintf("%.0f%%", share(r.made, c.Total))})
	}
	c.Lead = fmt.Sprintf(lead, share(rows[len(rows)-1].made, c.Total))
	return c
}

func milestone(total int) int {
	for _, mark := range []int{5, 10, 25, 50, 100, 150, 200, 250, 300, 400, 500} {
		if total < mark {
			return mark
		}
	}
	return (total/250 + 1) * 250
}

func tally(key, group, title, lead, noun string, total int, rows []ring) Chart {
	c := Chart{Key: key, Kind: TallyChart, Group: group, Title: title, Total: total, Next: milestone(total), Lead: fmt.Sprintf(lead, plural(total, noun))}
	for _, r := range rows {
		if r.made > 0 {
			c.Parts = append(c.Parts, ChartPart{Label: r.label, Value: float64(r.made), Text: fmt.Sprint(r.made)})
		}
	}
	return c
}
