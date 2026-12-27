package engine

import (
	"fmt"
	"slices"
)

var misses = []string{"catch", "run_out", "stumping", "misfield"}

func (s *CricketState) stage(in *CricketInnings) int {
	over, opening, closing := in.Balls/s.Rules.BallsPerOver, (3*in.Overs+5)/10, in.Overs/4
	if in.Overs >= 40 {
		opening, closing = in.Overs/5, in.Overs/5
	}
	switch {
	case over < opening:
		return 0
	case over >= in.Overs-closing:
		return 2
	}
	return 1
}

func (s *CricketState) miss(in *CricketInnings, e Event) error {
	p, err := decode[CricketMiss](e)
	if err != nil {
		return err
	}
	batter, bowler := in.batter(p.Batter), in.bowler(p.Bowler)
	if !slices.Contains(misses, p.Kind) {
		return reject("bad_miss", "Choose what was missed.")
	}
	if batter == nil || bowler == nil {
		return reject("unknown_player", "Choose the batter and bowler from this innings.")
	}
	if p.Fielder != "" {
		if _, side := s.Lineups.player(p.Fielder); side != 1-in.Batting {
			return reject("unknown_player", "The fielder must be in the bowling team.")
		}
		f := in.fielder(p.Fielder)
		switch p.Kind {
		case "catch":
			f.Dropped++
		case "run_out":
			f.MissedRunOuts++
		case "stumping":
			f.MissedStumpings++
		case "misfield":
			f.Misfields++
		}
	}
	if p.Kind == "misfield" {
		return nil
	}
	batter.Lives++
	if p.Kind != "run_out" {
		bowler.Missed++
	}
	return nil
}

func describeMiss(p CricketMiss, name func(string) string) string {
	who := name(p.Batter)
	text := map[string]string{
		"catch":    who + " dropped",
		"run_out":  "Run out of " + who + " missed",
		"stumping": "Stumping of " + who + " missed",
		"misfield": "Misfield",
	}[p.Kind]
	if p.Fielder != "" {
		text += " by " + name(p.Fielder)
	}
	return text
}

const settleEvery = 10

func bump(v map[string]int, key string, n int) {
	if n != 0 {
		v[key] += n
	}
}

func (b *CricketBatter) tally(v map[string]int) {
	bump(v, "lives", b.Lives)
	bump(v, "life_runs", b.LifeRuns)
	countRuns(v, "scored", b.Scored)
	b.Stages.tally(v, "batting")
	before := 0
	for i, p := range b.Progress {
		spell := min(i/settleEvery, 2) + 1
		bump(v, fmt.Sprintf("settle_%d_balls", spell), 1)
		bump(v, fmt.Sprintf("settle_%d_runs", spell), p.Value-before)
		before = p.Value
	}
}

func (b *CricketBowler) tally(v map[string]int) {
	bump(v, "chances_missed", b.Missed)
	countRuns(v, "gave", b.Gave)
	b.Stages.tally(v, "bowling")
}

func (s Stages) tally(v map[string]int, side string) {
	for i, stage := range s {
		bump(v, fmt.Sprintf("%s_%d_runs", side, i+1), stage.Runs)
		bump(v, fmt.Sprintf("%s_%d_balls", side, i+1), stage.Balls)
		bump(v, fmt.Sprintf("%s_%d_wickets", side, i+1), stage.Wickets)
	}
}

func countRuns(v map[string]int, side string, balls [7]int) {
	for runs, n := range balls {
		bump(v, fmt.Sprintf("%s_%d", side, runs), n)
	}
}
