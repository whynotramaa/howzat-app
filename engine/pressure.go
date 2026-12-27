package engine

import (
	"fmt"
	"math"
)

const (
	pressureNeeds = 24
	pressurePull  = 40
	pressureSure  = 1.64
	lookBack      = 6
	manyDots      = 4
	heavyHit      = 10
	steepChase    = 1.25
)

type PressureRow struct {
	Key     string  `json:"key"`
	Label   string  `json:"label"`
	Meaning string  `json:"meaning"`
	Balls   int     `json:"balls"`
	Change  float64 `json:"change"`
	Low     float64 `json:"low"`
	High    float64 `json:"high"`
	Verdict Verdict `json:"verdict"`
}

type Pressure struct {
	Unit   string        `json:"unit"`
	Lead   string        `json:"lead"`
	Needed int           `json:"needed"`
	Rows   []PressureRow `json:"rows"`
}

type situation struct {
	key, label, meaning string
	holds               func(recent []Delivery, d Delivery, par Par) bool
}

func dried(recent []Delivery, _ Delivery, _ Par) bool {
	dots := 0
	for _, d := range recent {
		if d.Total == 0 {
			dots++
		}
	}
	return dots >= manyDots
}

func afterWicket(recent []Delivery, _ Delivery, _ Par) bool {
	for _, d := range recent {
		if d.Out != "" {
			return true
		}
	}
	return false
}

func rateNeeded(d Delivery, par Par) float64 {
	return float64(d.Target-d.Score) / float64(max(d.BallsLeft, 1)) / par.model().perBall()
}

func steep(_ []Delivery, d Delivery, par Par) bool {
	return d.Target > 0 && rateNeeded(d, par) >= steepChase
}

func afterHit(recent []Delivery, _ Delivery, _ Par) bool {
	runs := 0
	for _, d := range recent {
		runs += d.Conceded
	}
	return runs >= heavyHit
}

func closeFinish(_ []Delivery, d Delivery, par Par) bool {
	if d.Target == 0 || d.Stage != 2 {
		return false
	}
	rate := rateNeeded(d, par)
	return rate >= 0.6 && rate <= 1.8
}

var (
	batterPressure = []situation{
		{"wicket", "A wicket has just gone", "Within 6 balls of a wicket", afterWicket},
		{"dots", "Runs have dried up", "4 or more of the last 6 balls were dots", dried},
		{"chase", "The chase is steep", "Runs needed are a quarter above the usual rate", steep},
	}
	bowlerPressure = []situation{
		{"hit", "Runs are flowing", "10 or more runs came off the last 6 balls", afterHit},
		{"finish", "A close finish", "Closing overs of a chase that either side can win", closeFinish},
	}
)

type sample struct {
	n          int
	sum, power float64
}

func (s *sample) add(v float64) {
	s.n++
	s.sum += v
	s.power += v * v
}

func (s sample) mean() float64 { return s.sum / math.Max(float64(s.n), 1) }

func (s sample) spread() float64 {
	if s.n < 2 {
		return 0
	}
	mean := s.mean()
	return math.Max(s.power/float64(s.n)-mean*mean, 0) / float64(s.n)
}

func PressureOf(games [][]Delivery, person string, bowling bool, par Par) Pressure {
	kinds, scale := batterPressure, 100.0
	out := Pressure{Unit: "runs a 100 balls", Needed: pressureNeeds, Rows: []PressureRow{}}
	if bowling {
		kinds, scale = bowlerPressure, 6
		out.Unit = "runs an over"
	}
	calm, all, each := sample{}, sample{}, make([]sample, len(kinds))
	for _, balls := range games {
		for i, d := range balls {
			var value float64
			switch {
			case bowling && d.Bowler == person:
				value = par.held(d)
			case !bowling && d.Batter == person && !d.Wide:
				value = par.over(d)
			default:
				continue
			}
			tight := false
			for k, kind := range kinds {
				if kind.holds(recent(balls, i), d, par) {
					each[k].add(value)
					tight = true
				}
			}
			if tight {
				all.add(value)
			} else {
				calm.add(value)
			}
		}
	}
	out.Rows = append(out.Rows, compare("all", "All pressure balls", "Any of the situations below", all, calm, scale))
	for k, kind := range kinds {
		out.Rows = append(out.Rows, compare(kind.key, kind.label, kind.meaning, each[k], calm, scale))
	}
	out.Lead = pressureLead(out.Rows[0], calm.n)
	return out
}

func recent(balls []Delivery, at int) []Delivery {
	from := at
	for from > 0 && at-from < lookBack && balls[from-1].Innings == balls[at].Innings {
		from--
	}
	return balls[from:at]
}

func compare(key, label, meaning string, tight, calm sample, scale float64) PressureRow {
	row := PressureRow{Key: key, Label: label, Meaning: meaning, Balls: tight.n, Verdict: Early}
	if tight.n < pressureNeeds || calm.n < pressureNeeds {
		return row
	}
	trust := float64(tight.n) / float64(tight.n+pressurePull)
	change := (tight.mean() - calm.mean()) * trust
	doubt := math.Sqrt(tight.spread()+calm.spread()) * trust * pressureSure
	row.Change, row.Low, row.High = tidy(change*scale), tidy((change-doubt)*scale), tidy((change+doubt)*scale)
	switch {
	case row.Low > 0:
		row.Verdict = Ahead
	case row.High < 0:
		row.Verdict = Behind
	default:
		row.Verdict = Even
	}
	return row
}

func tidy(v float64) float64 { return math.Round(v*10) / 10 }

func pressureLead(row PressureRow, calm int) string {
	switch row.Verdict {
	case Ahead:
		return "Better than usual when it gets tight"
	case Behind:
		return "Below usual when it gets tight"
	case Even:
		return "Holds the usual level when it gets tight"
	}
	if row.Balls >= pressureNeeds && calm < pressureNeeds {
		return "Not enough calm balls to compare with yet"
	}
	return fmt.Sprintf("%s so far, %d needed", plural(row.Balls, "pressure ball"), pressureNeeds)
}
