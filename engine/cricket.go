package engine

import (
	"slices"
)

type cricket struct{}

func (cricket) Init(cfg Config, lineups Lineups) (State, error) {
	rules, err := rulesFrom(cfg, CricketDefaults())
	if err != nil {
		return nil, err
	}
	if rules.Overs < 1 || rules.BallsPerOver < 1 || rules.Players < 2 || rules.WideRuns < 0 || rules.NoBallRuns < 0 || rules.MaxSubs < 0 {
		return nil, reject("bad_rules", "Overs, balls and players must be above 0.")
	}
	if rules.MaxOversPerBowler == 0 {
		rules.MaxOversPerBowler = (rules.Overs + 4) / 5
	}
	if err := lineups.check(rules.Players); err != nil {
		return nil, err
	}
	return &CricketState{Rules: rules, Knockout: cfg.Knockout, Lineups: lineups, Innings: []CricketInnings{}, Subs: []CricketSub{}}, nil
}

func (c cricket) Validate(s State, e Event) error {
	_, err := c.Apply(s, e)
	return err
}

func (cricket) Apply(s State, e Event) (State, error) {
	next := s.(*CricketState).clone()
	if err := next.apply(e); err != nil {
		return nil, err
	}
	return next, nil
}

func (s *CricketState) clone() *CricketState {
	out := *s
	out.Innings = slices.Clone(s.Innings)
	if n := len(out.Innings); n > 0 {
		for i := max(0, n-2); i < n; i++ {
			in := &out.Innings[i]
			in.Batters = slices.Clone(in.Batters)
			in.Bowlers = slices.Clone(in.Bowlers)
			in.Fielders = slices.Clone(in.Fielders)
			in.ThisOver = slices.Clone(in.ThisOver)
			in.Falls = slices.Clone(in.Falls)
			in.Partnerships = slices.Clone(in.Partnerships)
			in.Shots = slices.Clone(in.Shots)
			in.Pitches = slices.Clone(in.Pitches)
		}
	}
	return &out
}

func (s *CricketState) current() *CricketInnings {
	if n := len(s.Innings); n > 0 && !s.Innings[n-1].Closed {
		return &s.Innings[n-1]
	}
	return nil
}

func (s *CricketState) apply(e Event) error {
	switch e.Type {
	case "cricket.toss":
		return s.toss(e)
	case "cricket.innings_start":
		return s.open(e, false)
	case "cricket.super_over_start":
		return s.open(e, true)
	case "cricket.penalty_runs":
		return s.penalty(e)
	case "cricket.substitution":
		return s.substitute(e)
	}
	in := s.current()
	if in == nil {
		return reject("no_innings", "Start an innings first.")
	}
	switch e.Type {
	case "cricket.ball":
		return s.ball(in, e)
	case "cricket.bowler_change":
		return s.changeBowler(in, e)
	case "cricket.miss":
		return s.miss(in, e)
	case "cricket.retire":
		return s.retire(in, e)
	case "cricket.batter_in":
		return s.batterIn(in, e)
	case "cricket.revised_target":
		return s.revise(in, e)
	case "cricket.innings_end":
		return s.end(in, e)
	}
	return reject("unknown_event", "Cricket has no %q entry.", e.Type)
}

func (s *CricketState) toss(e Event) error {
	p, err := decode[CricketToss](e)
	if err != nil {
		return err
	}
	if len(s.Innings) > 0 || s.Toss != nil {
		return reject("toss_done", "The toss is already recorded.")
	}
	if s.Lineups.team(p.Winner) < 0 || (p.Decision != "bat" && p.Decision != "bowl") {
		return reject("bad_toss", "Choose who won the toss and what they do.")
	}
	s.Toss = &p
	return nil
}

func (s *CricketState) mainInnings() []CricketInnings {
	return s.Innings[:min(len(s.Innings), 2)]
}

func (s *CricketState) nextBatting(super bool) (int, error) {
	n := len(s.Innings)
	switch {
	case s.current() != nil:
		return 0, reject("innings_open", "This innings is still going.")
	case !super && n == 0:
		if s.Toss == nil {
			return -1, nil
		}
		side := s.Lineups.team(s.Toss.Winner)
		if s.Toss.Decision == "bowl" {
			side = 1 - side
		}
		return side, nil
	case !super && n == 1:
		return 1 - s.Innings[0].Batting, nil
	case super && n >= 2 && s.Knockout && !s.decided():
		if n%2 == 0 {
			return s.Innings[n-1].Batting, nil
		}
		return 1 - s.Innings[n-1].Batting, nil
	}
	return 0, reject("innings_done", "There are no more innings to start.")
}

func (s *CricketState) open(e Event, super bool) error {
	p, err := decode[CricketOpen](e)
	if err != nil {
		return err
	}
	side, err := s.nextBatting(super)
	if err != nil {
		return err
	}
	batting := s.Lineups.team(p.Batting)
	if batting < 0 || (side >= 0 && side != batting) {
		return reject("wrong_side", "The other team bats now.")
	}
	in := CricketInnings{
		Batting: batting, SuperOver: super, Overs: s.Rules.Overs,
		Fielders: []CricketFielder{}, ThisOver: []CricketMark{}, Falls: []CricketFall{}, Shots: []CricketShot{}, Pitches: []CricketPitch{},
	}
	if super {
		in.Overs = 1
	}
	if len(s.Innings)%2 == 1 {
		in.Target = s.Innings[len(s.Innings)-1].Runs + 1
	}
	if p.Striker == p.NonStriker {
		return reject("same_batter", "Choose two different batters.")
	}
	for _, id := range []string{p.Striker, p.NonStriker} {
		if err := s.checkStarter(id, batting); err != nil {
			return err
		}
		in.Batters = append(in.Batters, CricketBatter{ID: id})
	}
	if err := s.checkStarter(p.Bowler, 1-batting); err != nil {
		return err
	}
	in.Striker, in.NonStriker, in.Bowler = p.Striker, p.NonStriker, p.Bowler
	in.Bowlers = []CricketBowler{{ID: p.Bowler}}
	in.Partnerships = []CricketPartnership{{Batters: [2]string{p.Striker, p.NonStriker}}}
	if !super {
		in.Runs, in.Extras.Penalty = s.Carry[batting], s.Carry[batting]
		s.Carry[batting] = 0
	}
	s.Innings = append(s.Innings, in)
	return nil
}

func (s *CricketState) checkStarter(id string, side int) error {
	p, at := s.Lineups.player(id)
	if at != side || !p.Starting {
		return reject("unknown_player", "Choose a player from the %s lineup.", s.Lineups[side].Name)
	}
	return nil
}

func (in *CricketInnings) close(reason string) {
	in.Closed, in.Reason, in.FreeHit = true, reason, false
}

func (s *CricketState) changeBowler(in *CricketInnings, e Event) error {
	p, err := decode[CricketBowlerChange](e)
	if err != nil {
		return err
	}
	if err := s.checkStarter(p.Bowler, 1-in.Batting); err != nil {
		return err
	}
	midOver := in.Bowler != ""
	limit := s.Rules.MaxOversPerBowler * s.Rules.BallsPerOver
	line := in.bowler(p.Bowler)
	switch {
	case midOver && in.Balls%s.Rules.BallsPerOver != 0 && !p.Injury:
		return reject("mid_over", "A bowler can only be replaced mid-over for an injury.")
	case p.Bowler == in.Bowler || p.Bowler == in.PrevBowler:
		return reject("consecutive_overs", "%s can't bowl two overs in a row.", s.Lineups.name(p.Bowler))
	case s.ballsUsed(in, p.Bowler) >= limit:
		if line == nil || line.Balls < limit {
			return reject("bowler_limit", "%s takes on the overs of the injured player, and all %d are used.", s.Lineups.name(p.Bowler), s.Rules.MaxOversPerBowler)
		}
		return reject("bowler_limit", "%s has bowled the full %d overs.", s.Lineups.name(p.Bowler), s.Rules.MaxOversPerBowler)
	}
	in.OverSplit = midOver && in.Balls%s.Rules.BallsPerOver != 0
	if line == nil {
		in.Bowlers = append(in.Bowlers, CricketBowler{ID: p.Bowler})
	}
	if !midOver {
		in.ThisOver = []CricketMark{}
	}
	in.Bowler = p.Bowler
	return nil
}

func (s *CricketState) retire(in *CricketInnings, e Event) error {
	p, err := decode[CricketRetire](e)
	if err != nil {
		return err
	}
	if p.Batter == "" || (p.Batter != in.Striker && p.Batter != in.NonStriker) {
		return reject("not_batting", "Only a batter at the crease can retire.")
	}
	b := in.batter(p.Batter)
	if p.Hurt {
		b.Hurt, b.HowOut = true, "retired_hurt"
		in.vacate(p.Batter)
		if len(s.waiting(in)) == 1 && s.waiting(in)[0] == p.Batter {
			in.close("all_out")
		}
		return nil
	}
	b.Out, b.HowOut = true, "retired_out"
	s.fall(in, p.Batter)
	s.closeIfDone(in)
	return nil
}

func (s *CricketState) batterIn(in *CricketInnings, e Event) error {
	p, err := decode[CricketBatterIn](e)
	if err != nil {
		return err
	}
	if in.Striker != "" && in.NonStriker != "" {
		return reject("crease_full", "Both batters are already in.")
	}
	if !slices.Contains(s.waiting(in), p.Batter) {
		return reject("unknown_player", "Choose a batter who is still to come.")
	}
	if b := in.batter(p.Batter); b != nil {
		b.Hurt, b.HowOut = false, ""
	} else {
		in.Batters = append(in.Batters, CricketBatter{ID: p.Batter})
	}
	if p.TimedOut {
		b := in.batter(p.Batter)
		b.Out, b.HowOut = true, "timed_out"
		s.fall(in, p.Batter)
		s.closeIfDone(in)
		return nil
	}
	if in.Striker == "" {
		in.Striker = p.Batter
	} else {
		in.NonStriker = p.Batter
	}
	in.Partnerships = append(in.Partnerships, CricketPartnership{Batters: [2]string{in.Striker, in.NonStriker}})
	return nil
}

func (s *CricketState) penalty(e Event) error {
	p, err := decode[CricketPenalty](e)
	if err != nil {
		return err
	}
	side := s.Lineups.team(p.Team)
	if side < 0 || p.Runs < 1 || p.Runs > 10 {
		return reject("bad_penalty", "Choose a team and 1 to 10 runs.")
	}
	if s.Result().Finished {
		return reject("match_over", "This match is over.")
	}
	for i := len(s.Innings) - 1; i >= 0; i-- {
		in := &s.Innings[i]
		if in.Batting != side {
			continue
		}
		in.Runs += p.Runs
		in.Extras.Penalty += p.Runs
		if open := s.current(); open != nil && open != in {
			open.Target += p.Runs
		} else if open == in {
			s.closeIfDone(in)
		}
		return nil
	}
	s.Carry[side] += p.Runs
	return nil
}

func (s *CricketState) revise(in *CricketInnings, e Event) error {
	p, err := decode[CricketTarget](e)
	if err != nil {
		return err
	}
	switch {
	case in.SuperOver:
		return reject("bad_target", "A super over can't be shortened.")
	case p.Overs < 1 || p.Overs > s.Rules.Overs || p.Overs*s.Rules.BallsPerOver < in.Balls:
		return reject("bad_target", "Overs must cover the balls already bowled.")
	case in.Target == 0 && p.Target != 0:
		return reject("bad_target", "A target can only be set in the second innings.")
	case in.Target > 0 && p.Target < 1:
		return reject("bad_target", "Enter the new target.")
	}
	in.Overs = p.Overs
	if in.Target > 0 {
		in.Target = p.Target
	}
	s.closeIfDone(in)
	return nil
}

func (s *CricketState) end(in *CricketInnings, e Event) error {
	p, err := decode[CricketInningsEnd](e)
	if err != nil {
		return err
	}
	switch p.Reason {
	case "declared":
		if !s.Rules.Declarations {
			return reject("no_declaration", "This format doesn't allow declarations.")
		}
	case "all_out":
		for _, id := range s.waiting(in) {
			if in.batter(id) == nil {
				return reject("not_all_out", "%s can still bat.", s.Lineups.name(id))
			}
		}
	default:
		return reject("bad_reason", "Say why the innings ended.")
	}
	in.close(p.Reason)
	return nil
}
