package engine

import (
	"fmt"
	"strings"
)

var (
	PitchLengths = []string{"Short", "Back of a length", "Good length", "Full", "Yorker", "Full toss"}
	PitchLines   = []string{"Outside off", "On the stumps", "Down leg"}
)

const (
	pitchNeeds = 12
	spotEdge   = 99
	spotsShown = 600
)

type PitchSpot struct {
	Length int  `json:"length"`
	Line   int  `json:"line"`
	X      int  `json:"x"`
	Y      int  `json:"y"`
	Runs   int  `json:"runs"`
	Wicket bool `json:"wicket"`
	Nets   bool `json:"nets"`
}

func (s PitchSpot) valid() bool {
	placed := s.X >= 1 && s.X <= spotEdge && s.Y >= 1 && s.Y <= spotEdge
	return s.Length >= 1 && s.Length <= len(PitchLengths) && s.Line >= 1 && s.Line <= len(PitchLines) && (placed || s.X == 0 && s.Y == 0)
}

func (b CricketBall) pitched() PitchSpot {
	return PitchSpot{Length: b.Length, Line: b.Line, X: b.SpotX, Y: b.SpotY}
}

type PitchCell struct {
	Length  int `json:"length"`
	Line    int `json:"line"`
	Balls   int `json:"balls"`
	Nets    int `json:"nets"`
	Runs    int `json:"runs"`
	Dots    int `json:"dots"`
	Wickets int `json:"wickets"`
}

type PitchMap struct {
	Balls int         `json:"balls"`
	Nets  int         `json:"nets"`
	Lead  string      `json:"lead"`
	Cells []PitchCell `json:"cells"`
	Spots []PitchSpot `json:"spots"`
}

type pitchGrid [6][3]PitchCell

func (g *pitchGrid) add(s PitchSpot) {
	c := &g[s.Length-1][s.Line-1]
	if s.Nets {
		c.Nets++
		return
	}
	c.Balls++
	c.Runs += s.Runs
	if s.Runs == 0 {
		c.Dots++
	}
	if s.Wicket {
		c.Wickets++
	}
}

func (g pitchGrid) read(bowling bool) PitchMap {
	out := PitchMap{Cells: []PitchCell{}}
	var best, worst *PitchCell
	score := func(c *PitchCell) float64 {
		return (float64(c.Runs) - wicketWorth*float64(c.Wickets) + 6) / float64(c.Balls+6)
	}
	for length := range g {
		for line := range g[length] {
			c := g[length][line]
			if c.Balls+c.Nets == 0 {
				continue
			}
			c.Length, c.Line = length+1, line+1
			out.Balls += c.Balls
			out.Nets += c.Nets
			out.Cells = append(out.Cells, c)
			if c.Balls < pitchNeeds {
				continue
			}
			if best == nil || score(&c) < score(best) {
				best = &c
			}
			if worst == nil || score(&c) > score(worst) {
				worst = &c
			}
		}
	}
	switch {
	case best == nil:
		out.Lead = "Not enough balls in one place yet"
	case best.Length == worst.Length && best.Line == worst.Line:
		out.Lead = fmt.Sprintf("Most balls: %s (%s)", best.place(), best.line())
	case bowling:
		out.Lead = fmt.Sprintf("Best: %s (%s). Costs most: %s (%s)", best.place(), best.line(), worst.place(), worst.line())
	default:
		out.Lead = fmt.Sprintf("Scores best: %s (%s). Hardest: %s (%s)", worst.place(), worst.line(), best.place(), best.line())
	}
	return out
}

func (c PitchCell) place() string {
	return strings.ToLower(PitchLengths[c.Length-1] + ", " + PitchLines[c.Line-1])
}

func (c PitchCell) line() string {
	text := fmt.Sprintf("%s, %s", plural(c.Balls, "ball"), plural(c.Runs, "run"))
	if c.Wickets > 0 {
		text += ", " + plural(c.Wickets, "wicket")
	}
	return text
}

func PitchOf(games [][]Delivery, person string, bowling bool, nets []PitchSpot) PitchMap {
	spots := []PitchSpot{}
	for _, s := range nets {
		s.Nets = true
		spots = append(spots, s)
	}
	for _, balls := range games {
		for _, d := range balls {
			if d.Length == 0 || bowling && d.Bowler != person || !bowling && (d.Batter != person || d.Wide) {
				continue
			}
			runs := d.Runs
			if bowling {
				runs = d.Conceded
			}
			spots = append(spots, PitchSpot{Length: d.Length, Line: d.Line, X: d.SpotX, Y: d.SpotY, Runs: runs, Wicket: d.BowlerWicket()})
		}
	}
	var grid pitchGrid
	for _, s := range spots {
		grid.add(s)
	}
	out := grid.read(bowling)
	out.Spots = spots[max(len(spots)-spotsShown, 0):]
	return out
}

func CheckPitch(spots []PitchSpot, balls int) error {
	for _, s := range spots {
		if !s.valid() || s.Runs != 0 || s.Wicket || s.Nets {
			return reject("bad_pitch", "Tap where each ball pitched again.")
		}
	}
	if len(spots) > balls {
		return reject("bad_pitch", "There are more balls on the pitch than were bowled.")
	}
	return nil
}
