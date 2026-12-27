package engine

import (
	"math/rand/v2"
	"testing"
)

func topLevel() Par {
	return Par{Scores: [7]int{42000, 45000, 7500, 500, 13200, 0, 6300}, Extras: 5200, Wickets: 6100, Recorded: 119700}
}

func TestWinChanceMatchesKnownSituations(t *testing.T) {
	o := NewOdds(topLevel(), 120, 10)
	for _, c := range []struct {
		name                 string
		balls, wickets, need int
		low, high            float64
	}{
		{"par chase", 120, 10, 165, 0.38, 0.65},
		{"big chase", 120, 10, 210, 0.03, 0.27},
		{"ten off the last over", 6, 5, 10, 0.4, 0.7},
		{"fifteen off the last over", 6, 5, 15, 0.08, 0.32},
		{"thirty off thirty with wickets", 30, 7, 30, 0.88, 1},
		{"sixty off thirty", 30, 7, 60, 0.12, 0.45},
		{"last pair needing twenty", 18, 1, 20, 0.1, 0.45},
	} {
		if got := o.Batting(c.balls, c.wickets, 0, c.need); got < c.low || got > c.high {
			t.Errorf("%s: %.2f, want %.2f to %.2f", c.name, got, c.low, c.high)
		}
	}
	if start := o.Batting(120, 10, 0, 0); start < 0.42 || start > 0.58 {
		t.Errorf("before a ball the match is %.2f, want about even", start)
	}
}

func TestWinChanceMovesTheRightWay(t *testing.T) {
	o := NewOdds(Par{}, 72, 10)
	for need := 2; need < 120; need++ {
		if o.Batting(60, 8, 0, need) > o.Batting(60, 8, 0, need-1)+1e-6 {
			t.Fatalf("needing %d is likelier than needing %d", need, need-1)
		}
	}
	for wickets := 1; wickets < 10; wickets++ {
		if o.Batting(60, wickets, 0, 80) > o.Batting(60, wickets+1, 0, 80)+1e-6 {
			t.Fatalf("%d wickets in hand beat %d", wickets, wickets+1)
		}
	}
	for score := range 100 {
		if o.Batting(30, 6, score, 0) > o.Batting(30, 6, score+1, 0)+1e-6 {
			t.Fatalf("%d on the board beats %d", score, score+1)
		}
	}
	if o.Batting(10, 5, 90, 90) != 1 || o.Batting(0, 5, 88, 90) != 0 || o.Batting(0, 5, 89, 90) != 0.5 {
		t.Error("a won, lost or tied chase must be certain")
	}
}

func TestWinChanceComesTrue(t *testing.T) {
	o := NewOdds(Par{}, 72, 10)
	rng := rand.New(rand.NewPCG(7, 7))
	plays := []model{}
	for _, i := range intents {
		plays = append(plays, o.model.with(i))
	}
	const games = 4000
	won, expected := 0, 0.0
	for range games {
		balls, wickets, need := 48, 7, 45+rng.IntN(20)
		expected += o.Batting(balls, wickets, 0, need)
		for balls > 0 && wickets > 0 && need > 0 {
			if rng.Float64() < o.model.extra {
				need--
				continue
			}
			best, choice := -1.0, plays[0]
			for _, play := range plays {
				value := play.wicket * o.Batting(balls-1, wickets-1, 0, need)
				for scored, chance := range play.scores {
					value += chance * o.Batting(balls-1, wickets, scored, need)
				}
				if value > best {
					best, choice = value, play
				}
			}
			balls--
			roll := rng.Float64() - choice.wicket
			if roll < 0 {
				wickets--
				continue
			}
			for scored, chance := range choice.scores {
				if roll -= chance; roll < 0 {
					need = max(need-scored, 0)
					break
				}
			}
		}
		if need == 0 {
			won++
		}
	}
	if got, want := float64(won)/games, expected/games; got < want-0.03 || got > want+0.03 {
		t.Errorf("won %.3f of chases, the model said %.3f", got, want)
	}
}

func BenchmarkOdds(b *testing.B) {
	for b.Loop() {
		NewOdds(Par{}, 120, 10)
	}
}
