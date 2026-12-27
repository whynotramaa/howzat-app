package engine

import "testing"

func TestCommentaryNamesTheShotFromLengthAndZone(t *testing.T) {
	s := &CricketState{Lineups: Lineups{{Name: "Tigers", Players: []Player{{ID: "a", Name: "Krish Mehta"}}}, {Name: "Lions", Players: []Player{{ID: "b", Name: "Isha Rao"}}}}}
	for want, b := range map[string]CricketBall{
		"Short down leg, and Krish pulls it through square leg for four!": {BatRuns: 4, Boundary: true, Zone: 2, Length: 1, Line: 3},
		"Short outside off, cut to point for one.":                        {BatRuns: 1, Zone: 7, Length: 1, Line: 1},
		"Full, and Krish drives it past long off for four!":               {BatRuns: 4, Boundary: true, Zone: 5, Length: 4, Line: 2},
		"Krish hits it over long on for six!":                             {BatRuns: 6, Boundary: true, Zone: 4},
		"Yorker, and Krish lifts it over point for six!":                  {BatRuns: 6, Boundary: true, Zone: 7, Length: 5, Line: 2},
		"Hit for two.":                                         {BatRuns: 2},
		"Good length outside off, no run.":                     {Length: 3, Line: 1},
		"Yorker, dug out.":                                     {Length: 5, Line: 2},
		"Yorker, and Krish is bowled!":                         {Length: 5, Line: 2, Wicket: &CricketWicket{Kind: "bowled", Batter: "a"}},
		"Short, and Krish is caught at midwicket by Isha Rao!": {Length: 1, Line: 2, Zone: 3, Wicket: &CricketWicket{Kind: "caught", Batter: "a", Fielder: "b"}},
		"1 run, then Krish is run out by Isha Rao!":            {BatRuns: 1, Wicket: &CricketWicket{Kind: "run_out", Batter: "a", Fielder: "b"}},
		"Wide outside off.":                                    {Wide: true, Length: 1, Line: 1},
		"No-ball! Krish plays it through cover for four!":      {NoBall: true, BatRuns: 4, Boundary: true, Zone: 6},
		"Off the pads for 1 leg bye.":                          {LegByes: 1},
	} {
		b.Striker = "a"
		if got := tell(b, s); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
