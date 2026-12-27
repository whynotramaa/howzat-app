package engine

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	storyTurns  = 5
	storyMovers = 3
	bigSwing    = 5.0
)

type StoryPoint struct {
	Innings int     `json:"innings"`
	Ball    int     `json:"ball"`
	Score   int     `json:"score"`
	Wickets int     `json:"wickets"`
	Chance  float64 `json:"chance"`
	Mark    string  `json:"mark"`
}

type StoryTurn struct {
	Innings int     `json:"innings"`
	Over    int     `json:"over"`
	Point   int     `json:"point"`
	TeamID  string  `json:"team_id"`
	Swing   float64 `json:"swing"`
	From    float64 `json:"from"`
	To      float64 `json:"to"`
	Text    string  `json:"text"`
}

type StoryMover struct {
	PlayerID string  `json:"player_id"`
	TeamID   string  `json:"team_id"`
	Swing    float64 `json:"swing"`
	Text     string  `json:"text"`
}

type Story struct {
	TeamID string       `json:"team_id"`
	Over   bool         `json:"over"`
	Lead   string       `json:"lead"`
	Points []StoryPoint `json:"points"`
	Turns  []StoryTurn  `json:"turns"`
	Movers []StoryMover `json:"movers"`
}

func (m *Match) Story(par Par) (Story, error) {
	out := Story{TeamID: m.setup.Lineups[0].ID, Points: []StoryPoint{}, Turns: []StoryTurn{}, Movers: []StoryMover{}}
	balls, err := m.Deliveries()
	if err != nil || len(balls) == 0 {
		return out, err
	}
	s := m.state.(*CricketState)
	odds := NewOdds(par, s.Rules.Overs*s.Rules.BallsPerOver, max(s.starters(0), s.starters(1))-1)
	result := m.Result()
	out.Over = result.Finished
	chance := func(side, left, wickets, score, target int) float64 {
		batting := odds.Batting(left, wickets, score, target) * 100
		if side == 1 {
			batting = 100 - batting
		}
		return batting
	}
	before := chance(balls[0].Side, balls[0].BallsLeft, balls[0].WicketsLeft, 0, 0)
	out.Points = append(out.Points, StoryPoint{Chance: tidy(before)})
	moved := map[string]float64{}
	for i, d := range balls {
		left, wickets := d.BallsLeft, d.WicketsLeft
		if d.Legal {
			left--
		}
		if d.Out != "" {
			wickets--
		}
		after := chance(d.Side, left, wickets, d.Score+d.Total, d.Target)
		if i == len(balls)-1 && result.Finished {
			after = settle(result, out.TeamID)
		} else if i+1 < len(balls) && balls[i+1].Innings != d.Innings {
			next := balls[i+1]
			after = chance(next.Side, next.BallsLeft, next.WicketsLeft, next.Score, next.Target)
		}
		out.Points = append(out.Points, StoryPoint{
			Innings: d.Innings, Ball: d.Ball + 1, Score: d.Score + d.Total, Wickets: s.starters(d.Side) - 1 - wickets, Chance: tidy(after), Mark: markOf(d),
		})
		gain := after - before
		if d.Side == 1 {
			gain = -gain
		}
		credit(moved, d, gain)
		before = after
	}
	out.Turns = s.turns(balls, out.Points)
	out.Movers = s.movers(balls, moved)
	out.Lead = s.storyLead(out, result)
	return out, nil
}

func settle(r Result, team string) float64 {
	switch {
	case r.Drawn:
		return 50
	case r.Winner == team:
		return 100
	}
	return 0
}

func markOf(d Delivery) string {
	switch {
	case d.Out != "":
		return "wicket"
	case d.Boundary && d.Runs == 6:
		return "six"
	case d.Boundary:
		return "four"
	}
	return ""
}

func credit(moved map[string]float64, d Delivery, gain float64) {
	moved[d.Bowler] -= gain
	switch {
	case d.Out == "run_out" && d.Fielder != "":
		moved[d.Bowler] += gain
		moved[d.Fielder] -= gain
		moved[d.OutID] += gain
	case d.Out == "caught" && d.Fielder != "" && d.Fielder != d.Bowler:
		moved[d.Bowler] += gain / 4
		moved[d.Fielder] -= gain / 4
		moved[d.Batter] += gain
	case !d.Wide:
		moved[d.Batter] += gain
	}
}

func (s *CricketState) turns(balls []Delivery, points []StoryPoint) []StoryTurn {
	rows := []StoryTurn{}
	for from := 0; from < len(balls); {
		to := from
		for to < len(balls) && balls[to].Innings == balls[from].Innings && balls[to].Over == balls[from].Over {
			to++
		}
		start, end := points[from].Chance, points[to].Chance
		turn := StoryTurn{
			Innings: balls[from].Innings, Over: balls[from].Over + 1, Point: to, Swing: tidy(math.Abs(end - start)), From: start, To: end, Text: overText(balls[from:to], s.Lineups.name), TeamID: s.Lineups[0].ID,
		}
		if end < start {
			turn.TeamID, turn.From, turn.To = s.Lineups[1].ID, tidy(100-start), tidy(100-end)
		}
		if turn.Swing >= bigSwing {
			rows = append(rows, turn)
		}
		from = to
	}
	slices.SortStableFunc(rows, func(a, b StoryTurn) int { return cmp.Compare(b.Swing, a.Swing) })
	rows = rows[:min(len(rows), storyTurns)]
	slices.SortFunc(rows, func(a, b StoryTurn) int { return a.Point - b.Point })
	return rows
}

func overText(balls []Delivery, name func(string) string) string {
	runs, sixes, fours, dropped := 0, 0, 0, 0
	var out []string
	for _, d := range balls {
		runs += d.Total
		switch {
		case d.Out != "":
			out = append(out, name(d.OutID))
		case d.Boundary && d.Runs == 6:
			sixes++
		case d.Boundary && d.Runs == 4:
			fours++
		}
		if d.Missed == "catch" {
			dropped++
		}
	}
	parts := []string{plural(runs, "run")}
	if runs == 0 {
		parts[0] = "No runs"
	}
	if len(out) > 0 {
		parts = append([]string{strings.Join(out, " and ") + " out"}, strings.ToLower(parts[0]))
	}
	if sixes == 1 {
		parts = append(parts, "1 six")
	} else if sixes > 1 {
		parts = append(parts, fmt.Sprintf("%d sixes", sixes))
	}
	if fours > 0 {
		parts = append(parts, plural(fours, "four"))
	}
	if dropped == 1 {
		parts = append(parts, "a dropped catch")
	} else if dropped > 1 {
		parts = append(parts, fmt.Sprintf("%d dropped catches", dropped))
	}
	return strings.Join(parts, ", ")
}

func (s *CricketState) movers(balls []Delivery, moved map[string]float64) []StoryMover {
	rows := []StoryMover{}
	for id, swing := range moved {
		if swing < bigSwing {
			continue
		}
		_, side := s.Lineups.player(id)
		rows = append(rows, StoryMover{PlayerID: id, TeamID: s.Lineups[side].ID, Swing: tidy(swing), Text: matchLine(balls, id)})
	}
	slices.SortFunc(rows, func(a, b StoryMover) int {
		return cmp.Or(cmp.Compare(b.Swing, a.Swing), cmp.Compare(a.PlayerID, b.PlayerID))
	})
	return rows[:min(len(rows), storyMovers)]
}

func matchLine(balls []Delivery, id string) string {
	runs, faced, wickets, conceded, bowled, held := 0, 0, 0, 0, 0, 0
	for _, d := range balls {
		if d.Batter == id && !d.Wide {
			runs += d.Runs
			faced++
		}
		if d.Bowler == id {
			bowled++
			conceded += d.Conceded
			if d.BowlerWicket() {
				wickets++
			}
		}
		if d.Fielder == id {
			held++
		}
	}
	var parts []string
	if faced > 0 {
		parts = append(parts, fmt.Sprintf("%d off %d", runs, faced))
	}
	if bowled > 0 {
		parts = append(parts, fmt.Sprintf("%d for %d", wickets, conceded))
	}
	if held > 0 {
		parts = append(parts, plural(held, "dismissal")+" in the field")
	}
	return strings.Join(parts, ", ")
}

func (s *CricketState) storyLead(st Story, r Result) string {
	now := st.Points[len(st.Points)-1].Chance
	home, away := s.Lineups[0].Name, s.Lineups[1].Name
	if !r.Finished {
		if now < 50 {
			return fmt.Sprintf("%s are favourites, %.0f%%", away, 100-now)
		}
		return fmt.Sprintf("%s are favourites, %.0f%%", home, now)
	}
	if r.Drawn {
		return "Finished level"
	}
	lowest, winner := 100.0, home
	if r.Winner != s.Lineups[0].ID {
		winner = away
	}
	for _, p := range st.Points {
		at := p.Chance
		if winner == away {
			at = 100 - at
		}
		lowest = min(lowest, at)
	}
	switch {
	case lowest < 25:
		return fmt.Sprintf("%s came back from %.0f%%", winner, max(lowest, 1))
	case lowest > 45:
		return winner + " led all the way"
	}
	return fmt.Sprintf("%s won it, never below %.0f%%", winner, lowest)
}
