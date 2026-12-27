package engine

import "math"

const (
	wicketWorth = 5.0
	settledAt   = 10
	parPrior    = 300.0
)

type Phase struct {
	Balls   int `json:"balls"`
	Runs    int `json:"runs"`
	Wickets int `json:"wickets"`
}

type Par struct {
	Phases   [3][2]Phase `json:"phases"`
	Scores   [7]int      `json:"scores"`
	Extras   int         `json:"extras"`
	Wickets  int         `json:"wickets"`
	Recorded int         `json:"recorded"`
}

var usual = Par{
	Phases: [3][2]Phase{
		{{Balls: 600, Runs: 470, Wickets: 30}, {Balls: 400, Runs: 440, Wickets: 14}},
		{{Balls: 600, Runs: 480, Wickets: 30}, {Balls: 800, Runs: 880, Wickets: 30}},
		{{Balls: 400, Runs: 440, Wickets: 32}, {Balls: 200, Runs: 300, Wickets: 16}},
	},
	Scores: [7]int{1250, 1080, 210, 20, 300, 0, 100}, Extras: 160, Wickets: 150, Recorded: 3000,
}

func settled(faced int) int {
	if faced >= settledAt {
		return 1
	}
	return 0
}

func (p *Par) Add(d Delivery) {
	p.Recorded++
	if d.Wide {
		p.Extras++
		return
	}
	cell := &p.Phases[d.Stage][settled(d.Faced)]
	cell.Balls++
	cell.Runs += d.Runs
	p.Scores[min(d.Runs, 6)]++
	if d.BatterOut() {
		cell.Wickets++
		p.Wickets++
	}
}

func ParOf(games [][]Delivery) Par {
	var p Par
	for _, balls := range games {
		for _, d := range balls {
			p.Add(d)
		}
	}
	return p
}

func (p Par) worth(d Delivery) float64 {
	own, prior := p.Phases[d.Stage][settled(d.Faced)], usual.Phases[d.Stage][settled(d.Faced)]
	pull := parPrior / float64(prior.Balls)
	runs := float64(own.Runs) + float64(prior.Runs)*pull
	outs := float64(own.Wickets) + float64(prior.Wickets)*pull
	return (runs - wicketWorth*outs) / (float64(own.Balls) + parPrior)
}

func (p Par) over(d Delivery) float64 {
	value := float64(d.Runs)
	if d.BatterOut() {
		value -= wicketWorth
	}
	return value - p.worth(d)
}

func (p Par) held(d Delivery) float64 {
	value := p.worth(d) - float64(d.Conceded)
	if d.BowlerWicket() {
		value += wicketWorth
	}
	return value
}

type model struct {
	extra  float64
	wicket float64
	scores [7]float64
}

func (p Par) model() model {
	pull := parPrior / float64(usual.Recorded)
	total := float64(p.Recorded) + parPrior
	m := model{extra: (float64(p.Extras) + float64(usual.Extras)*pull) / total}
	faced := total * (1 - m.extra)
	m.wicket = (float64(p.Wickets) + float64(usual.Wickets)*pull) / faced
	for i := range m.scores {
		m.scores[i] = (float64(p.Scores[i]) + float64(usual.Scores[i])*pull) / faced
	}
	m.scores[0] = math.Max(m.scores[0]-m.wicket, 0)
	return m
}

func (m model) perBall() float64 {
	runs := m.extra
	for score, chance := range m.scores {
		runs += float64(score) * chance * (1 - m.extra)
	}
	return runs / (1 - m.extra)
}
