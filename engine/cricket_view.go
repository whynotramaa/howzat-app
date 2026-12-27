package engine

import (
	"fmt"
	"strings"
)

func (s *CricketState) overs(balls int) string {
	return fmt.Sprintf("%d.%d", balls/s.Rules.BallsPerOver, balls%s.Rules.BallsPerOver)
}

func (s *CricketState) decided() bool {
	n := len(s.Innings)
	return n >= 2 && n%2 == 0 && s.Innings[n-1].Closed && s.lead() != 0
}

func (s *CricketState) lead() int {
	n := len(s.Innings)
	last := s.Innings[n-1]
	return last.Runs - (last.Target - 1)
}

func (cricket) Result(s State) Result { return s.(*CricketState).Result() }

func (s *CricketState) Result() Result {
	n := len(s.Innings)
	r := Result{Metrics: s.metrics()}
	if n < 2 || n%2 == 1 || !s.Innings[n-1].Closed {
		return r
	}
	last := s.Innings[n-1]
	lead := s.lead()
	if lead == 0 {
		r.Summary = "Match tied"
		if s.Knockout {
			r.Summary = "Tied. Super over next"
			return r
		}
		r.Finished, r.Drawn = true, true
		return r
	}
	r.Finished = true
	side := last.Batting
	if lead < 0 {
		side = 1 - side
	}
	team := s.Lineups[side]
	r.Winner = team.ID
	switch {
	case last.SuperOver:
		r.Summary = team.Name + " won the super over"
	case lead > 0:
		left := s.starters(side) - 1 - last.Wickets
		r.Summary = fmt.Sprintf("%s won by %s", team.Name, plural(max(left, 1), "wicket"))
	default:
		r.Summary = fmt.Sprintf("%s won by %s", team.Name, plural(-lead, "run"))
	}
	return r
}

func (s *CricketState) starters(side int) int {
	n := 0
	for _, p := range s.Lineups[side].Players {
		if p.Starting {
			n++
		}
	}
	return n
}

func (s *CricketState) metrics() map[string]map[string]int {
	out := map[string]map[string]int{s.Lineups[0].ID: {}, s.Lineups[1].ID: {}}
	for _, in := range s.mainInnings() {
		balls := in.Balls
		if in.Reason == "all_out" {
			balls = in.Overs * s.Rules.BallsPerOver
		}
		bat, bowl := out[s.Lineups[in.Batting].ID], out[s.Lineups[1-in.Batting].ID]
		bat["for"], bat["balls_faced"] = in.Runs, balls
		bowl["against"], bowl["balls_bowled"] = in.Runs, balls
		bat["balls_per_over"], bowl["balls_per_over"] = s.Rules.BallsPerOver, s.Rules.BallsPerOver
	}
	return out
}

func (cricket) Stats(st State) []PlayerLine {
	s := st.(*CricketState)
	var lines []PlayerLine
	index := map[string]int{}
	for _, t := range s.Lineups {
		for _, p := range t.Players {
			if p.Starting || s.replaced(p.ID) {
				index[p.ID] = len(lines)
				lines = append(lines, PlayerLine{PlayerID: p.ID, TeamID: t.ID, Values: map[string]int{"matches": 1}})
			}
		}
	}
	line := func(id string) map[string]int {
		if i, ok := index[id]; ok {
			return lines[i].Values
		}
		return map[string]int{}
	}
	for _, in := range s.mainInnings() {
		for _, b := range in.Batters {
			v := line(b.ID)
			v["innings"]++
			v["runs"] += b.Runs
			v["balls"] += b.Balls
			v["dots_faced"] += b.Dots
			v["fours"] += b.Fours
			v["sixes"] += b.Sixes
			if b.Out {
				v["dismissals"]++
				v["out_"+b.HowOut]++
			} else {
				v["not_outs"]++
			}
			b.tally(v)
			if i, ok := index[b.ID]; ok {
				lines[i].Progress = b.Progress
			}
			if b.Bowler != "" {
				bump(line(b.Bowler), "took_"+b.HowOut, 1)
				if b.Fielder == b.Bowler {
					bump(line(b.Bowler), "own_catches", 1)
				}
			}
		}
		for _, b := range in.Bowlers {
			if b.Balls+b.Wides+b.NoBalls == 0 {
				continue
			}
			v := line(b.ID)
			v["bowled"]++
			v["balls_bowled"] += b.Balls
			v["conceded"] += b.Runs
			v["wickets"] += b.Wickets
			v["maidens"] += b.Maidens
			v["dots_bowled"] += b.Dots
			v["wides"] += b.Wides
			v["no_balls"] += b.NoBalls
			b.tally(v)
		}
		for _, f := range in.Fielders {
			v := line(f.ID)
			v["catches"] += f.Catches
			v["run_outs"] += f.RunOuts
			v["stumpings"] += f.Stumpings
			bump(v, "dropped", f.Dropped)
			bump(v, "missed_run_outs", f.MissedRunOuts)
			bump(v, "missed_stumpings", f.MissedStumpings)
			bump(v, "misfields", f.Misfields)
		}
		for _, shot := range in.Shots {
			for who, side := range map[string]string{shot.Batter: "shot", shot.Bowler: "hit"} {
				bump(line(who), fmt.Sprintf("%s_%d_runs", side, shot.Zone), shot.Runs)
				bump(line(who), fmt.Sprintf("%s_%d_balls", side, shot.Zone), 1)
			}
		}
	}
	return lines
}

func (s *CricketState) Board() Board {
	b := Board{Phase: "ready", Next: "toss", Status: "Waiting for the toss"}
	for i, t := range s.Lineups {
		b.Teams[i] = TeamScore{TeamID: t.ID, Name: t.Name, Score: "-", Detail: "Yet to bat"}
	}
	for _, in := range s.mainInnings() {
		b.Teams[in.Batting].Score = fmt.Sprintf("%d/%d", in.Runs, in.Wickets)
		b.Teams[in.Batting].Detail = fmt.Sprintf("%s ov", s.overs(in.Balls))
	}
	if n := len(s.Innings); n > 2 {
		for _, in := range s.Innings[(n-1)/2*2:] {
			b.Teams[in.Batting].Detail = fmt.Sprintf("Super over %d/%d", in.Runs, in.Wickets)
		}
	}
	if s.Toss != nil {
		verb := "bat"
		if s.Toss.Decision == "bowl" {
			verb = "bowl"
		}
		b.Status = fmt.Sprintf("%s won the toss and will %s", s.Lineups[s.Lineups.team(s.Toss.Winner)].Name, verb)
		b.Next = "innings_start"
	}
	if r := s.Result(); r.Finished {
		b.Phase, b.Next, b.Status = "finished", "", r.Summary
		return b
	}
	in := s.current()
	if in == nil {
		if n := len(s.Innings); n > 0 {
			b.Phase, b.Next = "break", "innings_start"
			if n >= 2 {
				b.Next = "super_over_start"
				b.Status = "Tied. Super over next"
			}
			if n%2 == 1 {
				b.Status = fmt.Sprintf("Target %d", s.Innings[n-1].Runs+1)
			}
		}
		return b
	}
	b.Phase, b.Next = "live", "ball"
	switch {
	case in.Striker == "" || in.NonStriker == "":
		b.Next = "batter_in"
	case in.Bowler == "":
		b.Next = "bowler_change"
	}
	b.Status = s.chase(in)
	return b
}

func (s *CricketState) chase(in *CricketInnings) string {
	left := in.Overs*s.Rules.BallsPerOver - in.Balls
	if in.Target > 0 {
		return fmt.Sprintf("Need %d from %d", in.Target-in.Runs, left)
	}
	if in.Balls == 0 {
		return "First innings"
	}
	return fmt.Sprintf("Run rate %.1f", float64(in.Runs*s.Rules.BallsPerOver)/float64(in.Balls))
}

func (cricket) Describe(st State, e Event) string {
	s := st.(*CricketState)
	name := s.Lineups.name
	switch e.Type {
	case "cricket.toss":
		return "Toss"
	case "cricket.innings_start":
		return "Start of innings"
	case "cricket.super_over_start":
		return "Start of super over"
	case "cricket.ball":
		b, err := decode[CricketBall](e)
		if err != nil {
			break
		}
		return describeBall(b, name)
	case "cricket.bowler_change":
		if p, err := decode[CricketBowlerChange](e); err == nil {
			return name(p.Bowler) + " to bowl"
		}
	case "cricket.batter_in":
		if p, err := decode[CricketBatterIn](e); err == nil {
			if p.TimedOut {
				return name(p.Batter) + " timed out"
			}
			return name(p.Batter) + " in"
		}
	case "cricket.miss":
		if p, err := decode[CricketMiss](e); err == nil {
			return describeMiss(p, name)
		}
	case "cricket.retire":
		if p, err := decode[CricketRetire](e); err == nil {
			return name(p.Batter) + " retired"
		}
	case "cricket.substitution":
		if p, err := decode[CricketSwap](e); err == nil {
			text := name(p.On) + " on for " + name(p.Off)
			if p.Injury {
				text += ", injured"
			}
			return text
		}
	case "cricket.penalty_runs":
		if p, err := decode[CricketPenalty](e); err == nil {
			return plural(p.Runs, "penalty run")
		}
	case "cricket.revised_target":
		return "New target"
	case "cricket.innings_end":
		return "End of innings"
	}
	return e.Type
}

func describeBall(b CricketBall, name func(string) string) string {
	var text string
	switch {
	case b.Wide:
		text = "Wide"
		if b.Byes > 0 {
			text += fmt.Sprintf(" and %d", b.Byes)
		}
	case b.NoBall:
		text = "No-ball"
		if n := b.BatRuns + b.Byes + b.LegByes; n > 0 {
			text += fmt.Sprintf(" and %d", n)
		}
	case b.Byes > 0:
		text = plural(b.Byes, "bye")
	case b.LegByes > 0:
		text = plural(b.LegByes, "leg bye")
	case b.BatRuns == 0:
		text = "Dot ball"
	default:
		text = plural(b.BatRuns, "run")
	}
	if b.Wicket != nil {
		how := strings.ReplaceAll(b.Wicket.Kind, "_", " ")
		if b.Wide || b.NoBall || b.BatRuns+b.Byes+b.LegByes > 0 {
			return fmt.Sprintf("%s, %s %s", text, name(b.Wicket.Batter), how)
		}
		return fmt.Sprintf("%s %s", name(b.Wicket.Batter), how)
	}
	return fmt.Sprintf("%s, %s", text, name(b.Striker))
}
