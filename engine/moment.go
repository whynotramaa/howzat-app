package engine

import (
	"fmt"
	"strings"
)

func momentOf(e Event) (kind, stamp string) {
	sport, what, _ := strings.Cut(e.Type, ".")
	if sport == string(Cricket) {
		return cricketMoment(e)
	}
	switch what {
	case "goal":
		return "goal", "GOAL"
	case "card":
		if p, err := decode[FootballCard](e); err == nil {
			return p.Color, "CARD"
		}
	case "penalty_kick":
		if p, err := decode[FootballPenalty](e); err == nil && p.Outcome == "scored" {
			return "goal", "GOAL"
		}
	case "shot":
		if p, err := decode[BasketballShot](e); err == nil && sport == string(Basketball) && p.Made && p.Points == 3 {
			return "six", "3"
		}
	case "rally":
		if p, err := decode[VolleyballRally](e); err == nil && p.How == "ace" {
			return "four", "ACE"
		}
	case "set_end":
		return "end", "SET"
	case "period_end":
		return "end", "END"
	case "substitution":
		return "swap", "SUB"
	}
	return "", ""
}

func (m *Match) retell(v *voice, e Event) (head, text string) {
	s, ok := m.state.(*CricketState)
	if !ok {
		return "", m.Describe(e)
	}
	switch e.Type {
	case "cricket.ball":
		if b, err := decode[CricketBall](e); err == nil {
			return s.Lineups.name(b.Bowler) + " to " + s.Lineups.name(b.Striker), v.ball(e.ID, b, s)
		}
	case Void, Amend, "cricket.innings_start", "cricket.innings_end", "cricket.super_over_start":
		return "", m.Describe(e)
	}
	return "", sentence(v.event(s, e))
}

func (m *Match) numbered() map[string]string {
	s, ok := m.state.(*CricketState)
	if !ok {
		return nil
	}
	resolved, _, err := resolve(m.log)
	if err != nil {
		return nil
	}
	out, bowled := map[string]string{}, 0
	for _, e := range resolved {
		switch e.Type {
		case "cricket.innings_start", "cricket.super_over_start":
			bowled = 0
		case "cricket.ball":
			b, err := decode[CricketBall](e)
			if err != nil {
				continue
			}
			out[e.ID] = ballNumber(bowled, s.Rules.BallsPerOver)
			if !b.Wide && !b.NoBall {
				bowled++
			}
		}
	}
	return out
}

func ballNumber(bowled, perOver int) string {
	return fmt.Sprintf("%d.%d", bowled/perOver, bowled%perOver+1)
}
