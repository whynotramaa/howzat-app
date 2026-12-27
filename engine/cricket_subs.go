package engine

import "slices"

func (s *CricketState) substitute(e Event) error {
	p, err := decode[CricketSwap](e)
	if err != nil {
		return err
	}
	side, err := s.checkSwap(p)
	if err != nil {
		return err
	}
	swap := CricketSub{Team: side, Off: p.Off, On: p.On, Injury: p.Injury, Innings: len(s.Innings)}
	if in := s.current(); in != nil {
		swap.Over = s.overs(in.Balls)
	}
	s.Subs = append(slices.Clip(s.Subs), swap)
	players := slices.Clone(s.Lineups[side].Players)
	off := slices.IndexFunc(players, func(pl Player) bool { return pl.ID == p.Off })
	on := slices.IndexFunc(players, func(pl Player) bool { return pl.ID == p.On })
	players[on].Starting, players[on].Keeper = true, players[off].Keeper
	players[off].Starting, players[off].Keeper = false, false
	s.Lineups[side].Players = players
	return nil
}

func (s *CricketState) checkSwap(p CricketSwap) (int, error) {
	side, err := s.Lineups.member(p.Team, p.Off)
	if err != nil {
		return 0, err
	}
	if _, err := s.Lineups.member(p.Team, p.On); err != nil {
		return 0, err
	}
	off, _ := s.Lineups.player(p.Off)
	on, _ := s.Lineups.player(p.On)
	name := s.Lineups.name
	switch {
	case s.Toss == nil:
		return 0, reject("before_toss", "Change the line-up instead. Substitutes start after the toss.")
	case s.Result().Finished:
		return 0, reject("match_over", "This match is over.")
	case !off.Starting:
		return 0, reject("not_playing", "%s isn't in the team now.", name(p.Off))
	case on.Starting:
		return 0, reject("already_on", "%s is already in the team.", name(p.On))
	case s.replaced(p.On):
		return 0, reject("no_reentry", "%s has already been taken off.", name(p.On))
	}
	if in := s.current(); in != nil {
		switch {
		case p.Off == in.Striker || p.Off == in.NonStriker:
			return 0, reject("at_crease", "%s is batting. Retire them first.", name(p.Off))
		case p.Off == in.Bowler:
			return 0, reject("bowling_now", "%s is bowling. Replace the bowler first.", name(p.Off))
		case !p.Injury && !in.paused():
			return 0, reject("mid_over", "Do this at the end of an over, at a wicket or between innings.")
		}
	}
	if !p.Injury && s.planned(side) >= s.Rules.MaxSubs {
		if s.Rules.MaxSubs == 0 {
			return 0, reject("no_subs", "These rules only allow a change for an injury.")
		}
		return 0, reject("no_subs", "%s have used all %d substitutions.", s.Lineups[side].Name, s.Rules.MaxSubs)
	}
	return side, nil
}

func (in *CricketInnings) paused() bool {
	return in.Bowler == "" || in.Striker == "" || in.NonStriker == "" || len(in.ThisOver) == 0
}

func (s *CricketState) replaced(id string) bool {
	return slices.ContainsFunc(s.Subs, func(x CricketSub) bool { return x.Off == id })
}

func (s *CricketState) planned(side int) int {
	n := 0
	for _, x := range s.Subs {
		if x.Team == side && !x.Injury {
			n++
		}
	}
	return n
}

func (s *CricketState) injuredBefore(id string) (string, bool) {
	at := slices.IndexFunc(s.Subs, func(x CricketSub) bool { return x.On == id && x.Injury })
	if at < 0 {
		return "", false
	}
	return s.Subs[at].Off, true
}

func (s *CricketState) ballsUsed(in *CricketInnings, id string) int {
	n := 0
	for found := true; found; id, found = s.injuredBefore(id) {
		if line := in.bowler(id); line != nil {
			n += line.Balls
		}
	}
	return n
}

func (s *CricketState) canStillBat(in *CricketInnings, id string) bool {
	if b := in.batter(id); b != nil {
		return b.Hurt && !b.Out
	}
	if off, injured := s.injuredBefore(id); injured {
		if b := in.batter(off); b != nil {
			return !b.Out
		}
	}
	used := len(in.Batters)
	for _, b := range in.Batters {
		if off, injured := s.injuredBefore(b.ID); injured && in.batter(off) != nil {
			used--
		}
	}
	return used < s.starters(in.Batting)
}
