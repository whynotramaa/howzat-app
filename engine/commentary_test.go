package engine

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

var tellers = &CricketState{Lineups: Lineups{
	{Name: "Tigers", Players: []Player{{ID: "a", Name: "Krish Mehta"}}},
	{Name: "Lions", Players: []Player{{ID: "b", Name: "Isha Rao"}, {ID: "c", Name: "Sam Dias"}}},
}}

func TestEveryLineKeepsTheFacts(t *testing.T) {
	broken := regexp.MustCompile(`[{}\x{2014}]|\s{2}|[.!,]{2}|^[a-z]|! ?\.`)
	for _, c := range []struct {
		ball CricketBall
		says []string
	}{
		{CricketBall{BatRuns: 4, Boundary: true, Zone: 2, Length: 1, Line: 3}, []string{"Krish pulls it through square leg", "our", "down leg|Short"}},
		{CricketBall{BatRuns: 4, Boundary: true, Zone: 6, Length: 2, Line: 1}, []string{"Krish punches it through cover", "our"}},
		{CricketBall{BatRuns: 4, Boundary: true, Zone: 5, Length: 4, Line: 2}, []string{"Krish drives it past long off", "our"}},
		{CricketBall{BatRuns: 6, Boundary: true, Zone: 4}, []string{"Krish hits it over long on", "[Ss]ix"}},
		{CricketBall{BatRuns: 6, Boundary: true, Zone: 7, Length: 5, Line: 2}, []string{"Krish lifts it over point", "[Ss]ix"}},
		{CricketBall{BatRuns: 1, Zone: 7, Length: 1, Line: 1}, []string{"^Short outside off. Cut to point", "one|single|One"}},
		{CricketBall{BatRuns: 2}, []string{"^Hit", "two|Two|second"}},
		{CricketBall{BatRuns: 3, Zone: 6, Length: 4, Line: 2}, []string{"Driven to cover", "three|Three|third"}},
		{CricketBall{BatRuns: 5, Zone: 6}, []string{"to cover", "five"}},
		{CricketBall{}, nil},
		{CricketBall{Length: 3, Line: 1}, []string{"outside off"}},
		{CricketBall{Length: 5, Line: 2}, nil},
		{CricketBall{Wide: true, Length: 1, Line: 1}, []string{"[Ww]ide", "outside off"}},
		{CricketBall{Wide: true, Byes: 2}, []string{"[Ww]ide", "They run 2"}},
		{CricketBall{NoBall: true, BatRuns: 4, Boundary: true, Zone: 6}, []string{"^No-ball! Krish", "through cover"}},
		{CricketBall{Byes: 1}, []string{"1 bye"}},
		{CricketBall{LegByes: 2}, []string{"2 leg byes"}},
		{CricketBall{Length: 5, Line: 2, Wicket: &CricketWicket{Kind: "bowled", Batter: "a"}}, []string{"^Yorker. ", "[Bb]owled", "Krish", "!$"}},
		{CricketBall{Wicket: &CricketWicket{Kind: "lbw", Batter: "a"}}, []string{"lbw", "Krish"}},
		{CricketBall{Length: 1, Line: 2, Zone: 3, Wicket: &CricketWicket{Kind: "caught", Batter: "a", Fielder: "b"}}, []string{"Krish is caught at midwicket by Isha Rao"}},
		{CricketBall{Wicket: &CricketWicket{Kind: "caught", Batter: "a", Fielder: "c"}}, []string{"[Cc]aught and bowled", "Krish"}},
		{CricketBall{Wicket: &CricketWicket{Kind: "stumped", Batter: "a", Fielder: "b"}}, []string{"Krish is stumped by Isha Rao"}},
		{CricketBall{BatRuns: 1, Wicket: &CricketWicket{Kind: "run_out", Batter: "a", Fielder: "b"}}, []string{"Krish is run out by Isha Rao"}},
		{CricketBall{Wicket: &CricketWicket{Kind: "hit_wicket", Batter: "a"}}, []string{"hit wicket", "Krish"}},
		{CricketBall{Wicket: &CricketWicket{Kind: "timed_out", Batter: "a"}}, []string{"Krish is out, timed out"}},
	} {
		c.ball.Striker, c.ball.Bowler = "a", "c"
		var talk voice
		seen, last := map[string]bool{}, ""
		for i := range 300 {
			got := talk.ball(fmt.Sprint(i), c.ball, tellers)
			if broken.MatchString(got) || len(got) > 150 {
				t.Fatalf("badly made line: %q", got)
			}
			if got == last {
				t.Fatalf("said twice in a row: %q", got)
			}
			for _, want := range c.says {
				if !regexp.MustCompile(want).MatchString(got) {
					t.Fatalf("%q doesn't say %q", got, want)
				}
			}
			seen[got], last = true, got
		}
		if len(seen) < 2 {
			t.Errorf("only %d ways to tell %+v", len(seen), c.ball)
		}
	}
}

func TestTheSameBallIsToldTheSameWay(t *testing.T) {
	ball := CricketBall{Striker: "a", Bowler: "c", BatRuns: 4, Boundary: true, Zone: 6}
	for i := range 20 {
		var one, two voice
		if a, b := one.ball(fmt.Sprint(i), ball, tellers), two.ball(fmt.Sprint(i), ball, tellers); a != b {
			t.Fatalf("%q then %q", a, b)
		}
	}
}

func TestBigMomentsAreStamped(t *testing.T) {
	for want, e := range map[string]Event{
		"four 4":     {Type: "cricket.ball", Payload: []byte(`{"bat_runs":4,"boundary":true}`)},
		"six 6":      {Type: "cricket.ball", Payload: []byte(`{"bat_runs":6,"boundary":true}`)},
		"wicket W":   {Type: "cricket.ball", Payload: []byte(`{"wicket":{"kind":"bowled"}}`)},
		"dot":        {Type: "cricket.ball", Payload: []byte(`{}`)},
		"injury INJ": {Type: "cricket.retire", Payload: []byte(`{"hurt":true}`)},
		"miss DROP":  {Type: "cricket.miss", Payload: []byte(`{"kind":"catch"}`)},
		"red CARD":   {Type: "football.card", Payload: []byte(`{"color":"red"}`)},
		"goal GOAL":  {Type: "football.goal", Payload: []byte(`{}`)},
		"":           {Type: "football.clock_pause", Payload: []byte(`{}`)},
	} {
		kind, stamp := momentOf(e)
		if got := strings.TrimSpace(kind + " " + stamp); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
