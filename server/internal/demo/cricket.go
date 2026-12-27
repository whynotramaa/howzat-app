package demo

import (
	"slices"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
)

const (
	perBall = 25 * time.Second
	perOver = 45 * time.Second
	restFor = 10 * time.Minute
)

type outcome struct {
	runs   int
	weight float64
}

func playCricket(g *game) error {
	decision := "bat"
	if g.chance(0.4) {
		decision = "bowl"
	}
	if err := g.add("cricket.toss", engine.CricketToss{Winner: g.setup.Lineups[g.rng.IntN(2)].ID, Decision: decision}); err != nil {
		return err
	}
	for !g.Result().Finished {
		s := g.State().(*engine.CricketState)
		var err error
		if n := len(s.Innings); n == 0 || s.Innings[n-1].Closed {
			err = g.openInnings(s)
		} else {
			err = g.nextBall(s, &s.Innings[n-1])
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *game) openInnings(s *engine.CricketState) error {
	n, side, kind := len(s.Innings), 0, "cricket.innings_start"
	switch {
	case n == 0:
		if (s.Lineups[0].ID == s.Toss.Winner) != (s.Toss.Decision == "bat") {
			side = 1
		}
	case n%2 == 0:
		side = s.Innings[n-1].Batting
	default:
		side = 1 - s.Innings[n-1].Batting
	}
	if n >= 2 {
		kind = "cricket.super_over_start"
	}
	g.at = g.at.Add(restFor)
	bat := starters(s.Lineups[side])
	return g.add(kind, engine.CricketOpen{
		Batting:    s.Lineups[side].ID,
		Striker:    bat[0].ID,
		NonStriker: bat[1].ID,
		Bowler:     g.bowler(s, &engine.CricketInnings{Batting: side}),
	})
}

func (g *game) bowler(s *engine.CricketState, in *engine.CricketInnings) string {
	bowled := map[string]int{}
	for _, b := range in.Bowlers {
		bowled[b.ID] = b.Balls / s.Rules.BallsPerOver
	}
	var able, rest []engine.Player
	for _, p := range starters(s.Lineups[1-in.Batting]) {
		switch {
		case p.Role == "bowler" || p.Role == "all_rounder":
			able = append(able, p)
		case !p.Keeper:
			rest = append(rest, p)
		}
	}
	for len(able)*s.Rules.MaxOversPerBowler < s.Rules.Overs+s.Rules.MaxOversPerBowler && len(rest) > 0 {
		able, rest = append(able, rest[len(rest)-1]), rest[:len(rest)-1]
	}
	chosen, _ := pick(g.rng, able, func(p engine.Player) float64 {
		left := s.Rules.MaxOversPerBowler - bowled[p.ID]
		if left <= 0 || p.ID == in.PrevBowler {
			return 0
		}
		return float64(left*left*left) * (0.5 + g.talent(p.ID))
	})
	return chosen.ID
}

func (g *game) nextBall(s *engine.CricketState, in *engine.CricketInnings) error {
	if in.Striker == "" || in.NonStriker == "" {
		g.at = g.at.Add(perOver)
		for _, p := range starters(s.Lineups[in.Batting]) {
			if !slices.ContainsFunc(in.Batters, func(b engine.CricketBatter) bool { return b.ID == p.ID }) {
				return g.add("cricket.batter_in", engine.CricketBatterIn{Batter: p.ID})
			}
		}
	}
	if in.Bowler == "" {
		g.at = g.at.Add(perOver)
		return g.add("cricket.bowler_change", engine.CricketBowlerChange{Bowler: g.bowler(s, in)})
	}
	g.at = g.at.Add(perBall)
	return g.add("cricket.ball", g.ball(s, in))
}

func (g *game) ball(s *engine.CricketState, in *engine.CricketInnings) engine.CricketBall {
	b := engine.CricketBall{Striker: in.Striker, NonStriker: in.NonStriker, Bowler: in.Bowler}
	bat, bowl := g.talent(in.Striker), g.talent(in.Bowler)
	if g.chance(0.05 - 0.03*bowl) {
		b.Wide = true
		return b
	}
	b.NoBall = g.chance(0.008)
	if !b.NoBall && !in.FreeHit && g.chance(0.035+0.05*bowl-0.045*bat) {
		b.Wicket = g.wicket(s, in)
		return b
	}
	if g.chance(0.02) {
		b.LegByes = 1
		return b
	}
	runs, _ := pick(g.rng, []outcome{
		{0, 48 - 22*bat + 10*bowl},
		{1, 32},
		{2, 8},
		{3, 1},
		{4, 5 + 12*bat},
		{6, 0.5 + 5*bat*bat},
	}, func(o outcome) float64 { return o.weight })
	b.BatRuns, b.Boundary = runs.runs, runs.runs >= 4
	if runs.runs > 0 {
		b.Zone = 1 + g.rng.IntN(12)
	}
	return b
}

func (g *game) wicket(s *engine.CricketState, in *engine.CricketInnings) *engine.CricketWicket {
	w := &engine.CricketWicket{Batter: in.Striker}
	kind, _ := pick(g.rng, []struct {
		name   string
		weight float64
	}{{"caught", 46}, {"bowled", 27}, {"lbw", 12}, {"run_out", 9}, {"stumped", 6}}, func(k struct {
		name   string
		weight float64
	}) float64 {
		return k.weight
	})
	w.Kind = kind.name
	field := starters(s.Lineups[1-in.Batting])
	switch w.Kind {
	case "caught", "run_out":
		f, _ := pick(g.rng, field, func(p engine.Player) float64 {
			if p.ID == in.Bowler {
				return 0.3
			}
			return 0.5 + g.talent(p.ID)
		})
		w.Fielder = f.ID
	case "stumped":
		if i := slices.IndexFunc(field, func(p engine.Player) bool { return p.Keeper }); i >= 0 {
			w.Fielder = field[i].ID
		} else {
			w.Kind = "bowled"
		}
	}
	return w
}
