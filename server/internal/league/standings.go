package league

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/whynotramaa/howzat-app/engine"
)

const (
	NetRunRate      = "net_run_rate"
	HeadToHead      = "head_to_head"
	Wins            = "wins"
	GoalDifference  = "goal_difference"
	GoalsScored     = "goals_scored"
	PointDifference = "point_difference"
	PointsScored    = "points_scored"
	SetRatio        = "set_ratio"
	PointRatio      = "point_ratio"

	Played    = "played"
	Walkover  = "walkover"
	Abandoned = "abandoned"
)

type Points struct {
	Win       int `json:"win"`
	Draw      int `json:"draw"`
	Loss      int `json:"loss"`
	Forfeit   int `json:"forfeit"`
	CloseWin  int `json:"close_win"`
	CloseLoss int `json:"close_loss"`
}

type Result struct {
	Home    string
	Away    string
	Winner  string
	Outcome string
	Metrics map[string]map[string]int
}

type Row struct {
	TeamID string `json:"team_id"`
	Rank   int    `json:"rank"`
	Played int    `json:"played"`
	Won    int    `json:"won"`
	Drawn  int    `json:"drawn"`
	Lost   int    `json:"lost"`
	Points int    `json:"points"`
	Extra  string `json:"extra"`
	Tied   bool   `json:"tied"`
	totals map[string]int
}

func DefaultPoints(sport engine.SportID) Points {
	switch sport {
	case engine.Football:
		return Points{Win: 3, Draw: 1, CloseWin: 3}
	case engine.Basketball:
		return Points{Win: 2, Draw: 1, Loss: 1, CloseWin: 2, CloseLoss: 1}
	case engine.Volleyball:
		return Points{Win: 3, CloseWin: 2, CloseLoss: 1}
	}
	return Points{Win: 2, Draw: 1, CloseWin: 2}
}

func DefaultTiebreakers(sport engine.SportID) []string {
	switch sport {
	case engine.Football:
		return []string{GoalDifference, GoalsScored, HeadToHead}
	case engine.Basketball:
		return []string{HeadToHead, PointDifference, PointsScored}
	case engine.Volleyball:
		return []string{Wins, SetRatio, PointRatio}
	}
	return []string{NetRunRate, HeadToHead, Wins}
}

func Table(teams []string, results []Result, points Points, breakers []string, lots map[string]int) []Row {
	rows := tally(teams, results, points)
	ordered := slices.SortedStableFunc(slices.Values(teams), func(a, b string) int { return cmp.Compare(rows[b].Points, rows[a].Points) })
	var out []Row
	for _, group := range ties(ordered, func(t string) float64 { return float64(rows[t].Points) }) {
		out = append(out, settle(group, rows, results, points, breakers, lots)...)
	}
	for i := range out {
		out[i].Rank = i + 1
		out[i].Extra = extra(out[i].totals, breakers)
	}
	return out
}

func tally(teams []string, results []Result, points Points) map[string]*Row {
	rows := map[string]*Row{}
	for _, t := range teams {
		rows[t] = &Row{TeamID: t, totals: map[string]int{}}
	}
	for _, r := range results {
		home, away := rows[r.Home], rows[r.Away]
		if home == nil || away == nil {
			continue
		}
		home.Played++
		away.Played++
		switch {
		case r.Outcome == Abandoned || r.Winner == "":
			home.Drawn++
			away.Drawn++
			home.Points += points.Draw
			away.Points += points.Draw
		default:
			won, lost := home, away
			if r.Winner == r.Away {
				won, lost = away, home
			}
			won.Won++
			lost.Lost++
			win, loss := points.Win, points.Loss
			if r.Outcome == Walkover {
				loss = points.Forfeit
			} else if closeRun(r) {
				win, loss = points.CloseWin, points.CloseLoss
			}
			won.Points += win
			lost.Points += loss
		}
		if r.Outcome == Played {
			engine.Merge(home.totals, r.Metrics[r.Home])
			engine.Merge(away.totals, r.Metrics[r.Away])
			home.totals["counted"]++
			away.totals["counted"]++
		}
	}
	return rows
}

func closeRun(r Result) bool {
	m := r.Metrics[r.Winner]
	return m["sets_for"] > 0 && m["sets_for"]-m["sets_against"] == 1
}

func ties(ordered []string, value func(string) float64) [][]string {
	var out [][]string
	for i, t := range ordered {
		if i > 0 && value(ordered[i-1]) == value(t) {
			out[len(out)-1] = append(out[len(out)-1], t)
		} else {
			out = append(out, []string{t})
		}
	}
	return out
}

func settle(group []string, rows map[string]*Row, results []Result, points Points, breakers []string, lots map[string]int) []Row {
	if len(group) == 1 {
		return []Row{*rows[group[0]]}
	}
	if len(breakers) == 0 {
		return byLots(group, rows, lots)
	}
	value := func(t string) float64 { return measure(rows[t].totals, breakers[0]) }
	switch breakers[0] {
	case Wins:
		value = func(t string) float64 { return float64(rows[t].Won) }
	case HeadToHead:
		between := tally(group, slices.DeleteFunc(slices.Clone(results), func(r Result) bool { return !slices.Contains(group, r.Home) || !slices.Contains(group, r.Away) }), points)
		value = func(t string) float64 { return float64(between[t].Points) }
	}
	scores := map[string]float64{}
	for _, t := range group {
		scores[t] = value(t)
	}
	ordered := slices.SortedStableFunc(slices.Values(group), func(a, b string) int { return cmp.Compare(scores[b], scores[a]) })
	var out []Row
	for _, tied := range ties(ordered, func(t string) float64 { return scores[t] }) {
		out = append(out, settle(tied, rows, results, points, breakers[1:], lots)...)
	}
	return out
}

func byLots(group []string, rows map[string]*Row, lots map[string]int) []Row {
	drawn := map[int]bool{}
	for _, t := range group {
		if lots[t] > 0 {
			drawn[lots[t]] = true
		}
	}
	ordered := slices.SortedStableFunc(slices.Values(group), func(a, b string) int { return cmp.Compare(lots[a], lots[b]) })
	out := make([]Row, len(ordered))
	for i, t := range ordered {
		out[i] = *rows[t]
		out[i].Tied = len(drawn) < len(group) && rows[t].Played > 0
	}
	return out
}

func per(top, bottom int) float64 {
	if bottom == 0 {
		if top > 0 {
			return 1e9
		}
		return 0
	}
	return float64(top) / float64(bottom)
}

func runRate(m map[string]int) float64 {
	if m["counted"] == 0 {
		return 0
	}
	balls := float64(m["balls_per_over"]) / float64(m["counted"])
	rate := 0.0
	if m["balls_faced"] > 0 {
		rate += float64(m["for"]) * balls / float64(m["balls_faced"])
	}
	if m["balls_bowled"] > 0 {
		rate -= float64(m["against"]) * balls / float64(m["balls_bowled"])
	}
	return rate
}

func measure(m map[string]int, breaker string) float64 {
	switch breaker {
	case NetRunRate:
		return runRate(m)
	case GoalDifference, PointDifference:
		return float64(m["for"] - m["against"])
	case GoalsScored, PointsScored:
		return float64(m["for"])
	case SetRatio:
		return per(m["sets_for"], m["sets_against"])
	case PointRatio:
		return per(m["for"], m["against"])
	}
	return 0
}

func extra(m map[string]int, breakers []string) string {
	for _, b := range breakers {
		switch b {
		case NetRunRate:
			return fmt.Sprintf("%+.3f", runRate(m))
		case GoalDifference, PointDifference:
			return fmt.Sprintf("%+d", m["for"]-m["against"])
		case SetRatio:
			return fmt.Sprintf("%d-%d", m["sets_for"], m["sets_against"])
		}
	}
	return ""
}

func Breakers() []string {
	return []string{NetRunRate, HeadToHead, Wins, GoalDifference, GoalsScored, PointDifference, PointsScored, SetRatio, PointRatio}
}
