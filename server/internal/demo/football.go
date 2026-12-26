package demo

import (
	"slices"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
)

var threat = map[string]float64{"forward": 6, "midfielder": 3, "defender": 1, "goalkeeper": 0}

func playFootball(g *game) error {
	for {
		var err error
		switch g.Snapshot().Board.Next {
		case "period_start":
			err = g.half()
		case "shootout_kick":
			err = g.kick()
		default:
			return nil
		}
		if err != nil {
			return err
		}
	}
}

func (g *game) half() error {
	s := g.State().(*engine.FootballState)
	length, period := s.Rules.HalfMinutes, s.Clock.Period+1
	if period > s.Rules.Halves {
		length = s.Rules.ExtraHalfMinutes
	}
	g.at = g.at.Add(restFor)
	if err := g.add("football.period_start", engine.PeriodEvent{Period: period}); err != nil {
		return err
	}
	for minute := range length {
		g.at = g.at.Add(time.Minute)
		if period == 2 && minute%7 == 3 {
			if err := g.rotate(minute / 7 % 2); err != nil {
				return err
			}
		}
		if err := g.minute(); err != nil {
			return err
		}
	}
	g.at = g.at.Add(time.Duration(g.rng.IntN(90)) * time.Second)
	return g.add("football.period_end", engine.PeriodEvent{Period: period})
}

func (g *game) field(side int) []engine.Player {
	s := g.State().(*engine.FootballState)
	return slices.DeleteFunc(slices.Clone(s.Lineups[side].Players), func(p engine.Player) bool { _, on := s.Courts[side].On[p.ID]; return !on })
}

func (g *game) strength(side int) float64 {
	total, players := 0.0, g.field(side)
	for _, p := range players {
		total += g.talent(p.ID)
	}
	return total * total
}

func (g *game) attacker(side int) string {
	p, _ := pick(g.rng, g.field(side), func(p engine.Player) float64 { return threat[p.Role] * (0.2 + g.talent(p.ID)) })
	return p.ID
}

func (g *game) minute() error {
	side, _ := pick(g.rng, []int{0, 1}, g.strength)
	team, kind := g.setup.Lineups[side].ID, g.rng.Float64()
	anyone := func() string {
		p, _ := pick(g.rng, g.field(side), func(p engine.Player) float64 { return 1 })
		return p.ID
	}
	switch {
	case kind < 0.26:
		return g.shoot(side)
	case kind < 0.33:
		return g.add("football.corner", engine.PlayEvent{Team: team})
	case kind < 0.43:
		return g.add("football.foul", engine.PlayEvent{Team: team, Player: anyone()})
	case kind < 0.46:
		return g.add("football.offside", engine.PlayEvent{Team: team, Player: g.attacker(side)})
	case kind < 0.475:
		who := anyone()
		if g.State().(*engine.FootballState).Stats[who]["yellow_cards"] > 0 {
			return nil
		}
		return g.add("football.card", engine.FootballCard{Team: team, Player: who, Color: "yellow"})
	}
	return nil
}

func (g *game) shoot(side int) error {
	team, shooter := g.setup.Lineups[side].ID, g.attacker(side)
	keep := g.field(1 - side)
	at := slices.IndexFunc(keep, func(p engine.Player) bool { return p.Role == "goalkeeper" })
	saving := 0.4
	if at >= 0 {
		saving = g.talent(keep[at].ID)
	}
	switch luck := g.rng.Float64(); {
	case luck < 0.08+0.22*g.talent(shooter)-0.08*saving:
		goal := engine.FootballGoal{Team: team, Scorer: shooter, Kind: "open_play"}
		if helper := g.attacker(side); helper != shooter && g.chance(0.75) {
			goal.Assist = helper
		}
		return g.add("football.goal", goal)
	case luck < 0.5 && at >= 0:
		if err := g.add("football.shot", engine.FootballShot{Team: team, Player: shooter, OnTarget: true}); err != nil {
			return err
		}
		g.at = g.at.Add(time.Second)
		return g.add("football.save", engine.PlayEvent{Team: g.setup.Lineups[1-side].ID, Player: keep[at].ID})
	}
	return g.add("football.shot", engine.FootballShot{Team: team, Player: shooter})
}

func (g *game) rotate(side int) error {
	s := g.State().(*engine.FootballState)
	if !s.Rules.Rolling && s.Subs[side] >= s.Rules.MaxSubs {
		return nil
	}
	off, _ := pick(g.rng, g.field(side), func(p engine.Player) float64 { return min(threat[p.Role], 1) })
	on, ok := pick(g.rng, s.Lineups[side].Players, func(p engine.Player) float64 {
		if s.Courts[side].Played[p.ID] || p.Role == "goalkeeper" {
			return 0
		}
		return 1
	})
	if !ok {
		return nil
	}
	return g.add("football.substitution", engine.SwapEvent{Team: s.Lineups[side].ID, Off: off.ID, On: on.ID})
}

func (g *game) kick() error {
	s := g.State().(*engine.FootballState)
	side := len(s.Kicks) % 2
	taken := map[string]int{}
	for _, k := range s.Kicks {
		taken[k.Player]++
	}
	players := g.field(side)
	slices.SortStableFunc(players, func(a, b engine.Player) int { return taken[a.ID] - taken[b.ID] })
	g.at = g.at.Add(time.Minute)
	return g.add("football.shootout_kick", engine.Kick{Team: s.Lineups[side].ID, Player: players[0].ID, Scored: g.chance(0.75)})
}
