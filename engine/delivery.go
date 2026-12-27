package engine

import "slices"

type Delivery struct {
	Innings     int    `json:"innings,omitempty"`
	Side        int    `json:"side,omitempty"`
	Over        int    `json:"over,omitempty"`
	Ball        int    `json:"ball,omitempty"`
	Stage       int    `json:"stage,omitempty"`
	Stand       int    `json:"stand,omitempty"`
	Batter      string `json:"batter,omitempty"`
	Partner     string `json:"partner,omitempty"`
	Bowler      string `json:"bowler,omitempty"`
	Runs        int    `json:"runs,omitempty"`
	Conceded    int    `json:"conceded,omitempty"`
	Total       int    `json:"total,omitempty"`
	Legal       bool   `json:"legal,omitempty"`
	Wide        bool   `json:"wide,omitempty"`
	Boundary    bool   `json:"boundary,omitempty"`
	Out         string `json:"out,omitempty"`
	OutID       string `json:"out_id,omitempty"`
	Fielder     string `json:"fielder,omitempty"`
	Zone        int    `json:"zone,omitempty"`
	Length      int    `json:"length,omitempty"`
	Line        int    `json:"line,omitempty"`
	SpotX       int    `json:"spot_x,omitempty"`
	SpotY       int    `json:"spot_y,omitempty"`
	Missed      string `json:"missed,omitempty"`
	Faced       int    `json:"faced,omitempty"`
	Score       int    `json:"score,omitempty"`
	Target      int    `json:"target,omitempty"`
	BallsLeft   int    `json:"balls_left,omitempty"`
	WicketsLeft int    `json:"wickets_left,omitempty"`
}

func (d Delivery) BowlerWicket() bool { return slices.Contains(bowlerWickets, d.Out) }

func (d Delivery) BatterOut() bool { return d.OutID == d.Batter && d.Out != "" }

func (m *Match) Deliveries() ([]Delivery, error) {
	out := []Delivery{}
	if m.setup.Config.Sport != Cricket {
		return out, nil
	}
	resolved, _, err := resolve(m.log)
	if err != nil {
		return nil, err
	}
	state, err := m.sport.Init(m.setup.Config, m.setup.Lineups)
	if err != nil {
		return nil, err
	}
	for _, e := range resolved {
		before := state.(*CricketState)
		if state, err = m.sport.Apply(state, e); err != nil {
			return nil, err
		}
		after := state.(*CricketState)
		if n := len(after.Innings); n == 0 || after.Innings[n-1].SuperOver {
			continue
		}
		switch e.Type {
		case "cricket.ball":
			d, err := before.delivery(after, e)
			if err != nil {
				return nil, err
			}
			out = append(out, d)
		case "cricket.miss":
			if p, err := decode[CricketMiss](e); err == nil && len(out) > 0 {
				out[len(out)-1].Missed = p.Kind
			}
		}
	}
	return out, nil
}

func (s *CricketState) delivery(after *CricketState, e Event) (Delivery, error) {
	b, err := decode[CricketBall](e)
	if err != nil {
		return Delivery{}, err
	}
	n := len(s.Innings) - 1
	in, next := &s.Innings[n], &after.Innings[n]
	d := Delivery{
		Innings: n, Side: in.Batting, Over: in.Balls / s.Rules.BallsPerOver, Ball: in.Balls, Stage: s.stage(in), Stand: len(in.Partnerships) - 1,
		Batter: b.Striker, Partner: b.NonStriker, Bowler: b.Bowler,
		Runs: b.BatRuns, Conceded: next.bowler(b.Bowler).Runs - in.bowler(b.Bowler).Runs, Total: next.Runs - in.Runs,
		Legal: !b.Wide && !b.NoBall, Wide: b.Wide, Boundary: b.Boundary,
		Zone: b.Zone, Length: b.Length, Line: b.Line, SpotX: b.SpotX, SpotY: b.SpotY,
		Faced: in.batter(b.Striker).Balls, Score: in.Runs, Target: in.Target,
		BallsLeft: in.Overs*s.Rules.BallsPerOver - in.Balls, WicketsLeft: s.starters(in.Batting) - 1 - in.Wickets,
	}
	if b.Wicket != nil {
		d.Out, d.OutID, d.Fielder = b.Wicket.Kind, b.Wicket.Batter, b.Wicket.Fielder
	}
	return d, nil
}
