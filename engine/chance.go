package engine

import "math"

type intent struct{ risk, reward float64 }

var intents = []intent{{0.6, 0.55}, {1, 0.96}, {2, 1.25}}

type table struct {
	wickets, top int
	cells        []float32
}

func newTable(balls, wickets, top int) *table {
	return &table{wickets: wickets, top: top, cells: make([]float32, (balls+1)*(wickets+1)*(top+1))}
}

func (t *table) at(balls, wickets, runs int) *float32 {
	return &t.cells[(balls*(t.wickets+1)+wickets)*(t.top+1)+runs]
}

type Odds struct {
	balls, wickets int
	model          model
	chase, set     *table
}

func (m model) with(i intent) model {
	out := m
	out.wicket = m.wicket * i.risk
	left := 1 - out.wicket
	for score := 1; score < len(m.scores); score++ {
		lift := i.reward
		if score < 4 {
			lift = 1 + (i.reward-1)*0.25
		}
		out.scores[score] = m.scores[score] * lift
		left -= out.scores[score]
	}
	if left < 0 {
		shrink := (1 - out.wicket) / (1 - out.wicket - left)
		for score := range out.scores {
			out.scores[score] *= shrink
		}
		left = 0
	}
	out.scores[0] = left
	return out
}

func NewOdds(par Par, balls, wickets int) *Odds {
	o := &Odds{balls: max(balls, 1), wickets: max(wickets, 1), model: par.model()}
	top := int(math.Ceil(float64(o.balls)*o.model.perBall()*2.2)) + 40
	o.chase = newTable(o.balls, o.wickets, top)
	o.fill(o.chase, true, func(_, need int) float32 {
		switch need {
		case 0:
			return 1
		case 1:
			return 0.5
		}
		return 0
	})
	o.set = newTable(o.balls, o.wickets, top)
	o.fill(o.set, false, func(_, scored int) float32 { return 1 - *o.chase.at(o.balls, o.wickets, min(scored+1, top)) })
	return o
}

func (o *Odds) fill(t *table, chasing bool, end func(wickets, runs int) float32) {
	var plays []model
	for _, i := range intents {
		plays = append(plays, o.model.with(i))
	}
	step := func(runs, scored int) int {
		if chasing {
			return max(runs-scored, 0)
		}
		return min(runs+scored, t.top)
	}
	for balls := 0; balls <= o.balls; balls++ {
		for wickets := 0; wickets <= o.wickets; wickets++ {
			for i := 0; i <= t.top; i++ {
				runs := i
				if !chasing {
					runs = t.top - i
				}
				cell := t.at(balls, wickets, runs)
				if balls == 0 || wickets == 0 || chasing && runs == 0 {
					*cell = end(wickets, runs)
					continue
				}
				best := 0.0
				for _, play := range plays {
					value := play.wicket * float64(*t.at(balls-1, wickets-1, runs))
					for scored, chance := range play.scores {
						if chance > 0 {
							value += chance * float64(*t.at(balls-1, wickets, step(runs, scored)))
						}
					}
					best = max(best, value)
				}
				extra := best
				if next := step(runs, 1); next != runs {
					extra = float64(*t.at(balls, wickets, next))
				}
				*cell = float32((1-o.model.extra)*best + o.model.extra*extra)
			}
		}
	}
}

func (o *Odds) Batting(ballsLeft, wicketsLeft, score, target int) float64 {
	balls, wickets := min(max(ballsLeft, 0), o.balls), min(max(wicketsLeft, 0), o.wickets)
	if target > 0 {
		return float64(*o.chase.at(balls, wickets, min(max(target-score, 0), o.chase.top)))
	}
	return float64(*o.set.at(balls, wickets, min(score, o.set.top)))
}
