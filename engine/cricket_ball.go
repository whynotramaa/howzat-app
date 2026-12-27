package engine

import (
	"fmt"
	"slices"
)

var bowlerWickets = []string{"bowled", "caught", "lbw", "stumped", "hit_wicket"}

var dismissals = append([]string{"run_out", "hit_twice", "obstructing", "timed_out"}, bowlerWickets...)

func (s *CricketState) ball(in *CricketInnings, e Event) error {
	b, err := decode[CricketBall](e)
	if err != nil {
		return err
	}
	if err := s.checkBall(in, b); err != nil {
		return err
	}
	batter, bowler := in.batter(in.Striker), in.bowler(in.Bowler)
	legal := !b.Wide && !b.NoBall
	stage := s.stage(in)
	ran := b.BatRuns + b.Byes + b.LegByes
	conceded := b.BatRuns

	switch {
	case b.Wide:
		in.Extras.Wides += s.Rules.WideRuns + ran
		conceded = s.Rules.WideRuns + ran
		bowler.Wides++
	default:
		if b.NoBall {
			in.Extras.NoBalls += s.Rules.NoBallRuns
			conceded += s.Rules.NoBallRuns
			bowler.NoBalls++
		}
		in.Extras.Byes += b.Byes
		in.Extras.LegByes += b.LegByes
		batter.face(b, stage)
		bowler.Gave[min(b.BatRuns, 6)]++
	}
	total := ran
	if b.Wide {
		total += s.Rules.WideRuns
	}
	if b.NoBall {
		total += s.Rules.NoBallRuns
	}
	in.Runs += total
	in.OverRuns += conceded
	bowler.Runs += conceded
	bowler.Stages[stage].Runs += conceded
	if legal {
		in.Balls++
		bowler.Balls++
		bowler.Stages[stage].Balls++
		if conceded == 0 {
			bowler.Dots++
		}
	}
	pair := &in.Partnerships[len(in.Partnerships)-1]
	pair.Runs += total
	if !b.Wide {
		pair.Balls++
	}
	if b.Zone > 0 && !b.Wide {
		in.Shots = append(in.Shots, CricketShot{Batter: b.Striker, Bowler: b.Bowler, Zone: b.Zone, X: b.ReachX, Y: b.ReachY, Runs: b.BatRuns})
	}
	if b.Length > 0 {
		in.Pitches = append(in.Pitches, CricketPitch{
			Batter: b.Striker, Bowler: b.Bowler, Length: b.Length, Line: b.Line, X: b.SpotX, Y: b.SpotY, Runs: conceded,
			Wicket: b.Wicket != nil && slices.Contains(bowlerWickets, b.Wicket.Kind),
		})
	}
	in.ThisOver = append(in.ThisOver, markFor(e.ID, b, total, ran, legal))
	in.FreeHit = s.Rules.FreeHit && (b.NoBall || (in.FreeHit && b.Wide))

	if ran%2 == 1 && !b.Boundary {
		in.swap()
	}
	if b.Wicket != nil {
		s.dismiss(in, b, stage)
	}
	if legal && in.Balls%s.Rules.BallsPerOver == 0 {
		s.finishOver(in, bowler)
	}
	if b.SwapStrike != nil && *b.SwapStrike {
		in.swap()
	}
	s.closeIfDone(in)
	return nil
}

func (s *CricketState) checkBall(in *CricketInnings, b CricketBall) error {
	switch {
	case in.Striker == "" || in.NonStriker == "":
		return reject("need_batter", "Choose the next batter first.")
	case in.Bowler == "":
		return reject("need_bowler", "Choose the next bowler first.")
	case b.Striker != in.Striker || b.NonStriker != in.NonStriker:
		return reject("wrong_batter", "%s is on strike.", s.Lineups.name(in.Striker))
	case b.Bowler != in.Bowler:
		return reject("wrong_bowler", "%s is bowling.", s.Lineups.name(in.Bowler))
	case b.BatRuns < 0 || b.Byes < 0 || b.LegByes < 0 || b.BatRuns+b.Byes+b.LegByes > 12 || b.Zone < 0 || b.Zone > 12:
		return reject("bad_runs", "Check the runs for this ball.")
	case (b.ReachX != 0 || b.ReachY != 0) && (b.Zone == 0 || min(b.ReachX, b.ReachY) < 1 || max(b.ReachX, b.ReachY) > spotEdge):
		return reject("bad_ball", "Choose a spot on the ground.")
	case b.pitched() != (PitchSpot{}) && !b.pitched().valid():
		return reject("bad_pitch", "Tap where the ball pitched again.")
	case b.Wide && b.NoBall:
		return reject("bad_extra", "A ball is a wide or a no-ball, not both.")
	case b.Wide && (b.BatRuns > 0 || b.LegByes > 0):
		return reject("bad_extra", "Runs on a wide are all wides.")
	case (b.BatRuns > 0 && b.Byes+b.LegByes > 0) || (b.Byes > 0 && b.LegByes > 0):
		return reject("bad_extra", "Runs come off the bat, as byes or as leg byes, not a mix.")
	case b.Boundary && b.BatRuns+b.Byes+b.LegByes != 4 && b.BatRuns != 6:
		return reject("bad_runs", "A boundary is worth 4 or 6.")
	}
	if b.Wicket != nil {
		return s.checkWicket(in, b)
	}
	return nil
}

func (s *CricketState) checkWicket(in *CricketInnings, b CricketBall) error {
	w := b.Wicket
	if !slices.Contains(dismissals, w.Kind) || w.Kind == "timed_out" {
		return reject("bad_wicket", "That dismissal can't happen on a ball.")
	}
	eitherEnd := w.Kind == "run_out" || w.Kind == "obstructing"
	if w.Batter != in.Striker && (!eitherEnd || w.Batter != in.NonStriker) {
		return reject("bad_wicket", "Only the batter on strike can be out this way.")
	}
	if (b.NoBall || in.FreeHit) && !slices.Contains([]string{"run_out", "hit_twice", "obstructing"}, w.Kind) {
		if b.NoBall {
			return reject("bad_wicket", "A batter can't be out this way on a no-ball.")
		}
		return reject("bad_wicket", "A batter can't be out this way on a free hit.")
	}
	if b.Wide && !slices.Contains([]string{"run_out", "stumped", "hit_wicket", "obstructing"}, w.Kind) {
		return reject("bad_wicket", "A batter can't be out this way on a wide.")
	}
	if !eitherEnd && b.BatRuns+b.Byes+b.LegByes > 0 {
		return reject("bad_wicket", "No runs count with this dismissal.")
	}
	if w.Fielder != "" {
		if _, side := s.Lineups.player(w.Fielder); side != 1-in.Batting {
			return reject("unknown_player", "The fielder must be in the bowling team.")
		}
	}
	return nil
}

func (s *CricketState) dismiss(in *CricketInnings, b CricketBall, stage int) {
	w := b.Wicket
	out := in.batter(w.Batter)
	out.Out, out.HowOut, out.Fielder = true, w.Kind, w.Fielder
	if slices.Contains(bowlerWickets, w.Kind) {
		out.Bowler = b.Bowler
		in.bowler(b.Bowler).Wickets++
		in.bowler(b.Bowler).Stages[stage].Wickets++
	}
	if w.Fielder != "" {
		f := in.fielder(w.Fielder)
		switch w.Kind {
		case "caught":
			f.Catches++
		case "run_out":
			f.RunOuts++
		case "stumped":
			f.Stumpings++
		}
	}
	s.fall(in, w.Batter)
}

func (s *CricketState) fall(in *CricketInnings, batter string) {
	in.Wickets++
	in.Falls = append(in.Falls, CricketFall{Batter: batter, Wicket: in.Wickets, Runs: in.Runs, Over: s.overs(in.Balls)})
	in.vacate(batter)
}

func (s *CricketState) finishOver(in *CricketInnings, bowler *CricketBowler) {
	if in.OverRuns == 0 && !in.OverSplit {
		bowler.Maidens++
	}
	in.swap()
	in.PrevBowler, in.Bowler = in.Bowler, ""
	in.OverRuns, in.OverSplit = 0, false
}

func (s *CricketState) closeIfDone(in *CricketInnings) {
	switch {
	case in.Target > 0 && in.Runs >= in.Target:
		in.close("target_reached")
	case s.allOut(in):
		in.close("all_out")
	case in.Balls >= in.Overs*s.Rules.BallsPerOver:
		in.close("overs_complete")
	}
}

func (s *CricketState) allOut(in *CricketInnings) bool {
	if in.SuperOver && in.Wickets >= 2 {
		return true
	}
	return (in.Striker == "" || in.NonStriker == "") && len(s.waiting(in)) == 0
}

func (s *CricketState) waiting(in *CricketInnings) []string {
	var ids []string
	for _, p := range s.Lineups[in.Batting].Players {
		if !p.Starting || p.ID == in.Striker || p.ID == in.NonStriker {
			continue
		}
		if s.canStillBat(in, p.ID) {
			ids = append(ids, p.ID)
		}
	}
	return ids
}

func (b *CricketBatter) face(ball CricketBall, stage int) {
	b.Balls++
	b.Runs += ball.BatRuns
	b.Scored[min(ball.BatRuns, 6)]++
	b.Stages[stage].Balls++
	b.Stages[stage].Runs += ball.BatRuns
	if b.Lives > 0 {
		b.LifeRuns += ball.BatRuns
	}
	switch {
	case ball.BatRuns == 0:
		b.Dots++
	case ball.Boundary && ball.BatRuns == 4:
		b.Fours++
	case ball.Boundary && ball.BatRuns == 6:
		b.Sixes++
	}
	b.Progress = append(slices.Clip(b.Progress), Point{At: b.Balls, Value: b.Runs})
}

func (in *CricketInnings) batter(id string) *CricketBatter {
	for i := range in.Batters {
		if in.Batters[i].ID == id {
			return &in.Batters[i]
		}
	}
	return nil
}

func (in *CricketInnings) bowler(id string) *CricketBowler {
	for i := range in.Bowlers {
		if in.Bowlers[i].ID == id {
			return &in.Bowlers[i]
		}
	}
	return nil
}

func (in *CricketInnings) fielder(id string) *CricketFielder {
	for i := range in.Fielders {
		if in.Fielders[i].ID == id {
			return &in.Fielders[i]
		}
	}
	in.Fielders = append(in.Fielders, CricketFielder{ID: id})
	return &in.Fielders[len(in.Fielders)-1]
}

func (in *CricketInnings) swap() { in.Striker, in.NonStriker = in.NonStriker, in.Striker }

func (in *CricketInnings) vacate(id string) {
	if in.Striker == id {
		in.Striker = ""
	} else {
		in.NonStriker = ""
	}
}

func markFor(id string, b CricketBall, total, ran int, legal bool) CricketMark {
	m := CricketMark{EventID: id, Legal: legal, Kind: "run", Text: fmt.Sprint(total)}
	suffix := func(kind, label string) {
		m.Kind, m.Text = kind, label
		if ran > 0 {
			m.Text = fmt.Sprintf("%d%s", ran, label)
		}
	}
	switch {
	case b.Wicket != nil:
		suffix("wicket", "W")
	case b.Wide:
		suffix("extra", "wd")
	case b.NoBall:
		suffix("extra", "nb")
	case b.Byes > 0:
		suffix("extra", "b")
	case b.LegByes > 0:
		suffix("extra", "lb")
	case b.BatRuns == 0:
		m.Kind = "dot"
	case b.Boundary && b.BatRuns == 4:
		m.Kind = "four"
	case b.Boundary && b.BatRuns == 6:
		m.Kind = "six"
	}
	return m
}
