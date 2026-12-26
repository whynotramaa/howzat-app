package engine

import (
	"fmt"
	"slices"
	"strings"
)

type CricketRules struct {
	Overs             int  `json:"overs"`
	BallsPerOver      int  `json:"balls_per_over"`
	Players           int  `json:"players"`
	MaxOversPerBowler int  `json:"max_overs_per_bowler"`
	WideRuns          int  `json:"wide_runs"`
	NoBallRuns        int  `json:"no_ball_runs"`
	FreeHit           bool `json:"free_hit"`
	Declarations      bool `json:"declarations"`
}

func CricketDefaults() CricketRules {
	return CricketRules{Overs: 20, BallsPerOver: 6, Players: 11, WideRuns: 1, NoBallRuns: 1, FreeHit: true}
}

type CricketState struct {
	Rules    CricketRules     `json:"rules"`
	Knockout bool             `json:"knockout"`
	Lineups  Lineups          `json:"lineups"`
	Toss     *CricketToss     `json:"toss"`
	Innings  []CricketInnings `json:"innings"`
	Carry    [2]int           `json:"carry"`
}

type CricketToss struct {
	Winner   string `json:"winner"`
	Decision string `json:"decision"`
}

type CricketExtras struct {
	Wides   int `json:"wides"`
	NoBalls int `json:"no_balls"`
	Byes    int `json:"byes"`
	LegByes int `json:"leg_byes"`
	Penalty int `json:"penalty"`
}

type CricketBatter struct {
	ID       string  `json:"id"`
	Runs     int     `json:"runs"`
	Balls    int     `json:"balls"`
	Dots     int     `json:"dots"`
	Fours    int     `json:"fours"`
	Sixes    int     `json:"sixes"`
	Out      bool    `json:"out"`
	Hurt     bool    `json:"hurt"`
	HowOut   string  `json:"how_out"`
	Bowler   string  `json:"bowler"`
	Fielder  string  `json:"fielder"`
	Progress []Point `json:"progress"`
}

type CricketBowler struct {
	ID      string `json:"id"`
	Balls   int    `json:"balls"`
	Runs    int    `json:"runs"`
	Wickets int    `json:"wickets"`
	Maidens int    `json:"maidens"`
	Dots    int    `json:"dots"`
	Wides   int    `json:"wides"`
	NoBalls int    `json:"no_balls"`
}

type CricketFielder struct {
	ID        string `json:"id"`
	Catches   int    `json:"catches"`
	RunOuts   int    `json:"run_outs"`
	Stumpings int    `json:"stumpings"`
}

type CricketMark struct {
	EventID string `json:"event_id"`
	Text    string `json:"text"`
	Kind    string `json:"kind"`
	Legal   bool   `json:"legal"`
}

type CricketFall struct {
	Batter string `json:"batter"`
	Wicket int    `json:"wicket"`
	Runs   int    `json:"runs"`
	Over   string `json:"over"`
}

type CricketPartnership struct {
	Batters [2]string `json:"batters"`
	Runs    int       `json:"runs"`
	Balls   int       `json:"balls"`
}

type CricketShot struct {
	Batter string `json:"batter"`
	Zone   int    `json:"zone"`
	Runs   int    `json:"runs"`
}

type CricketInnings struct {
	Batting      int                  `json:"batting"`
	SuperOver    bool                 `json:"super_over"`
	Overs        int                  `json:"overs"`
	Target       int                  `json:"target"`
	Runs         int                  `json:"runs"`
	Wickets      int                  `json:"wickets"`
	Balls        int                  `json:"balls"`
	Extras       CricketExtras        `json:"extras"`
	Striker      string               `json:"striker"`
	NonStriker   string               `json:"non_striker"`
	Bowler       string               `json:"bowler"`
	PrevBowler   string               `json:"prev_bowler"`
	FreeHit      bool                 `json:"free_hit"`
	Batters      []CricketBatter      `json:"batters"`
	Bowlers      []CricketBowler      `json:"bowlers"`
	Fielders     []CricketFielder     `json:"fielders"`
	ThisOver     []CricketMark        `json:"this_over"`
	OverRuns     int                  `json:"over_runs"`
	OverSplit    bool                 `json:"over_split"`
	Falls        []CricketFall        `json:"falls"`
	Partnerships []CricketPartnership `json:"partnerships"`
	Shots        []CricketShot        `json:"shots"`
	Closed       bool                 `json:"closed"`
	Reason       string               `json:"reason"`
}

type CricketWicket struct {
	Kind    string `json:"kind"`
	Batter  string `json:"batter"`
	Fielder string `json:"fielder,omitempty"`
}

type CricketBall struct {
	Striker    string         `json:"striker"`
	NonStriker string         `json:"non_striker"`
	Bowler     string         `json:"bowler"`
	BatRuns    int            `json:"bat_runs"`
	Wide       bool           `json:"wide,omitempty"`
	NoBall     bool           `json:"no_ball,omitempty"`
	Byes       int            `json:"byes,omitempty"`
	LegByes    int            `json:"leg_byes,omitempty"`
	Boundary   bool           `json:"boundary,omitempty"`
	Wicket     *CricketWicket `json:"wicket,omitempty"`
	Zone       int            `json:"zone,omitempty"`
	SwapStrike *bool          `json:"swap_strike,omitempty"`
}

type CricketOpen struct {
	Batting    string `json:"batting"`
	Striker    string `json:"striker"`
	NonStriker string `json:"non_striker"`
	Bowler     string `json:"bowler"`
}

type CricketBowlerChange struct {
	Bowler string `json:"bowler"`
	Injury bool   `json:"injury,omitempty"`
}

type CricketRetire struct {
	Batter string `json:"batter"`
	Hurt   bool   `json:"hurt"`
}

type CricketBatterIn struct {
	Batter   string `json:"batter"`
	TimedOut bool   `json:"timed_out,omitempty"`
}

type CricketPenalty struct {
	Team string `json:"team"`
	Runs int    `json:"runs"`
}

type CricketTarget struct {
	Target int `json:"target"`
	Overs  int `json:"overs"`
}

type CricketInningsEnd struct {
	Reason string `json:"reason"`
}

var bowlerWickets = []string{"bowled", "caught", "lbw", "stumped", "hit_wicket"}

var dismissals = append([]string{"run_out", "hit_twice", "obstructing", "timed_out"}, bowlerWickets...)

type cricket struct{}

func (cricket) Init(cfg Config, lineups Lineups) (State, error) {
	rules, err := rulesFrom(cfg, CricketDefaults())
	if err != nil {
		return nil, err
	}
	if rules.Overs < 1 || rules.BallsPerOver < 1 || rules.Players < 2 || rules.WideRuns < 0 || rules.NoBallRuns < 0 {
		return nil, reject("bad_rules", "Overs, balls and players must be above 0.")
	}
	if rules.MaxOversPerBowler == 0 {
		rules.MaxOversPerBowler = (rules.Overs + 4) / 5
	}
	if err := lineups.check(rules.Players); err != nil {
		return nil, err
	}
	return &CricketState{Rules: rules, Knockout: cfg.Knockout, Lineups: lineups, Innings: []CricketInnings{}}, nil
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
		Fielders: []CricketFielder{}, ThisOver: []CricketMark{}, Falls: []CricketFall{}, Shots: []CricketShot{},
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

func (s *CricketState) ball(in *CricketInnings, e Event) error {
	b, err := decode[CricketBall](e)
	if err != nil {
		return err
	}
	if err := s.checkBall(in, b); err != nil {
		return err
	}
	batter, bowler := in.batter(in.Striker), in.bowler(in.Bowler)
	legal := !b.Wide && !b.NoBall
	ran := b.BatRuns + b.Byes + b.LegByes
	conceded := b.BatRuns

	switch {
	case b.Wide:
		in.Extras.Wides += s.Rules.WideRuns + ran
		conceded = s.Rules.WideRuns + ran
		bowler.Wides++
	default:
		if b.NoBall {
			in.Extras.NoBalls += s.Rules.NoBallRuns
			conceded += s.Rules.NoBallRuns
			bowler.NoBalls++
		}
		in.Extras.Byes += b.Byes
		in.Extras.LegByes += b.LegByes
		batter.face(b)
	}
	total := ran
	if b.Wide {
		total += s.Rules.WideRuns
	}
	if b.NoBall {
		total += s.Rules.NoBallRuns
	}
	in.Runs += total
	in.OverRuns += conceded
	bowler.Runs += conceded
	if legal {
		in.Balls++
		bowler.Balls++
		if conceded == 0 {
			bowler.Dots++
		}
	}
	pair := &in.Partnerships[len(in.Partnerships)-1]
	pair.Runs += total
	if !b.Wide {
		pair.Balls++
	}
	if b.Zone > 0 && !b.Wide {
		in.Shots = append(in.Shots, CricketShot{Batter: b.Striker, Zone: b.Zone, Runs: b.BatRuns})
	}
	in.ThisOver = append(in.ThisOver, markFor(e.ID, b, total, ran, legal))
	in.FreeHit = s.Rules.FreeHit && (b.NoBall || (in.FreeHit && b.Wide))

	if ran%2 == 1 && !b.Boundary {
		in.swap()
	}
	if b.Wicket != nil {
		s.dismiss(in, b)
	}
	if legal && in.Balls%s.Rules.BallsPerOver == 0 {
		s.finishOver(in, bowler)
	}
	if b.SwapStrike != nil && *b.SwapStrike {
		in.swap()
	}
	s.closeIfDone(in)
	return nil
}

func (s *CricketState) checkBall(in *CricketInnings, b CricketBall) error {
	switch {
	case in.Striker == "" || in.NonStriker == "":
		return reject("need_batter", "Choose the next batter first.")
	case in.Bowler == "":
		return reject("need_bowler", "Choose the next bowler first.")
	case b.Striker != in.Striker || b.NonStriker != in.NonStriker:
		return reject("wrong_batter", "%s is on strike.", s.Lineups.name(in.Striker))
	case b.Bowler != in.Bowler:
		return reject("wrong_bowler", "%s is bowling.", s.Lineups.name(in.Bowler))
	case b.BatRuns < 0 || b.Byes < 0 || b.LegByes < 0 || b.BatRuns+b.Byes+b.LegByes > 12 || b.Zone < 0 || b.Zone > 12:
		return reject("bad_runs", "Check the runs for this ball.")
	case b.Wide && b.NoBall:
		return reject("bad_extra", "A ball is a wide or a no-ball, not both.")
	case b.Wide && (b.BatRuns > 0 || b.LegByes > 0):
		return reject("bad_extra", "Runs on a wide are all wides.")
	case (b.BatRuns > 0 && b.Byes+b.LegByes > 0) || (b.Byes > 0 && b.LegByes > 0):
		return reject("bad_extra", "Runs come off the bat, as byes or as leg byes, not a mix.")
	case b.Boundary && b.BatRuns+b.Byes+b.LegByes != 4 && b.BatRuns != 6:
		return reject("bad_runs", "A boundary is worth 4 or 6.")
	}
	if b.Wicket != nil {
		return s.checkWicket(in, b)
	}
	return nil
}

func (s *CricketState) checkWicket(in *CricketInnings, b CricketBall) error {
	w := b.Wicket
	if !slices.Contains(dismissals, w.Kind) || w.Kind == "timed_out" {
		return reject("bad_wicket", "That dismissal can't happen on a ball.")
	}
	eitherEnd := w.Kind == "run_out" || w.Kind == "obstructing"
	if w.Batter != in.Striker && (!eitherEnd || w.Batter != in.NonStriker) {
		return reject("bad_wicket", "Only the batter on strike can be out this way.")
	}
	if (b.NoBall || in.FreeHit) && !slices.Contains([]string{"run_out", "hit_twice", "obstructing"}, w.Kind) {
		if b.NoBall {
			return reject("bad_wicket", "A batter can't be out this way on a no-ball.")
		}
		return reject("bad_wicket", "A batter can't be out this way on a free hit.")
	}
	if b.Wide && !slices.Contains([]string{"run_out", "stumped", "hit_wicket", "obstructing"}, w.Kind) {
		return reject("bad_wicket", "A batter can't be out this way on a wide.")
	}
	if !eitherEnd && b.BatRuns+b.Byes+b.LegByes > 0 {
		return reject("bad_wicket", "No runs count with this dismissal.")
	}
	if w.Fielder != "" {
		if _, side := s.Lineups.player(w.Fielder); side != 1-in.Batting {
			return reject("unknown_player", "The fielder must be in the bowling team.")
		}
	}
	return nil
}

func (s *CricketState) dismiss(in *CricketInnings, b CricketBall) {
	w := b.Wicket
	out := in.batter(w.Batter)
	out.Out, out.HowOut, out.Fielder = true, w.Kind, w.Fielder
	if slices.Contains(bowlerWickets, w.Kind) {
		out.Bowler = b.Bowler
		in.bowler(b.Bowler).Wickets++
	}
	if w.Fielder != "" {
		f := in.fielder(w.Fielder)
		switch w.Kind {
		case "caught":
			f.Catches++
		case "run_out":
			f.RunOuts++
		case "stumped":
			f.Stumpings++
		}
	}
	s.fall(in, w.Batter)
}

func (s *CricketState) fall(in *CricketInnings, batter string) {
	in.Wickets++
	in.Falls = append(in.Falls, CricketFall{Batter: batter, Wicket: in.Wickets, Runs: in.Runs, Over: s.overs(in.Balls)})
	in.vacate(batter)
}

func (s *CricketState) finishOver(in *CricketInnings, bowler *CricketBowler) {
	if in.OverRuns == 0 && !in.OverSplit {
		bowler.Maidens++
	}
	in.swap()
	in.PrevBowler, in.Bowler = in.Bowler, ""
	in.OverRuns, in.OverSplit = 0, false
}

func (s *CricketState) closeIfDone(in *CricketInnings) {
	switch {
	case in.Target > 0 && in.Runs >= in.Target:
		in.close("target_reached")
	case s.allOut(in):
		in.close("all_out")
	case in.Balls >= in.Overs*s.Rules.BallsPerOver:
		in.close("overs_complete")
	}
}

func (in *CricketInnings) close(reason string) {
	in.Closed, in.Reason, in.FreeHit = true, reason, false
}

func (s *CricketState) allOut(in *CricketInnings) bool {
	if in.SuperOver && in.Wickets >= 2 {
		return true
	}
	return (in.Striker == "" || in.NonStriker == "") && len(s.waiting(in)) == 0
}

func (s *CricketState) waiting(in *CricketInnings) []string {
	var ids []string
	for _, p := range s.Lineups[in.Batting].Players {
		if !p.Starting || p.ID == in.Striker || p.ID == in.NonStriker {
			continue
		}
		if b := in.batter(p.ID); b == nil || (!b.Out && b.Hurt) {
			ids = append(ids, p.ID)
		}
	}
	return ids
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
	case line != nil && line.Balls >= limit:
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

func (b *CricketBatter) face(ball CricketBall) {
	b.Balls++
	b.Runs += ball.BatRuns
	switch {
	case ball.BatRuns == 0:
		b.Dots++
	case ball.Boundary && ball.BatRuns == 4:
		b.Fours++
	case ball.Boundary && ball.BatRuns == 6:
		b.Sixes++
	}
	b.Progress = append(slices.Clip(b.Progress), Point{At: b.Balls, Value: b.Runs})
}

func (in *CricketInnings) batter(id string) *CricketBatter {
	for i := range in.Batters {
		if in.Batters[i].ID == id {
			return &in.Batters[i]
		}
	}
	return nil
}

func (in *CricketInnings) bowler(id string) *CricketBowler {
	for i := range in.Bowlers {
		if in.Bowlers[i].ID == id {
			return &in.Bowlers[i]
		}
	}
	return nil
}

func (in *CricketInnings) fielder(id string) *CricketFielder {
	for i := range in.Fielders {
		if in.Fielders[i].ID == id {
			return &in.Fielders[i]
		}
	}
	in.Fielders = append(in.Fielders, CricketFielder{ID: id})
	return &in.Fielders[len(in.Fielders)-1]
}

func (in *CricketInnings) swap() { in.Striker, in.NonStriker = in.NonStriker, in.Striker }

func (in *CricketInnings) vacate(id string) {
	if in.Striker == id {
		in.Striker = ""
	} else {
		in.NonStriker = ""
	}
}

func markFor(id string, b CricketBall, total, ran int, legal bool) CricketMark {
	m := CricketMark{EventID: id, Legal: legal, Kind: "run", Text: fmt.Sprint(total)}
	suffix := func(kind, label string) {
		m.Kind, m.Text = kind, label
		if ran > 0 {
			m.Text = fmt.Sprintf("%d%s", ran, label)
		}
	}
	switch {
	case b.Wicket != nil:
		suffix("wicket", "W")
	case b.Wide:
		suffix("extra", "wd")
	case b.NoBall:
		suffix("extra", "nb")
	case b.Byes > 0:
		suffix("extra", "b")
	case b.LegByes > 0:
		suffix("extra", "lb")
	case b.BatRuns == 0:
		m.Kind = "dot"
	case b.Boundary && b.BatRuns == 4:
		m.Kind = "four"
	case b.Boundary && b.BatRuns == 6:
		m.Kind = "six"
	}
	return m
}

func (s *CricketState) overs(balls int) string {
	return fmt.Sprintf("%d.%d", balls/s.Rules.BallsPerOver, balls%s.Rules.BallsPerOver)
}

func (s *CricketState) decided() bool {
	n := len(s.Innings)
	return n >= 2 && n%2 == 0 && s.Innings[n-1].Closed && s.lead() != 0
}

func (s *CricketState) lead() int {
	n := len(s.Innings)
	last := s.Innings[n-1]
	return last.Runs - (last.Target - 1)
}

func (cricket) Result(s State) Result { return s.(*CricketState).Result() }

func (s *CricketState) Result() Result {
	n := len(s.Innings)
	r := Result{Metrics: s.metrics()}
	if n < 2 || n%2 == 1 || !s.Innings[n-1].Closed {
		return r
	}
	last := s.Innings[n-1]
	lead := s.lead()
	if lead == 0 {
		r.Summary = "Match tied"
		if s.Knockout {
			r.Summary = "Tied. Super over next"
			return r
		}
		r.Finished, r.Drawn = true, true
		return r
	}
	r.Finished = true
	side := last.Batting
	if lead < 0 {
		side = 1 - side
	}
	team := s.Lineups[side]
	r.Winner = team.ID
	switch {
	case last.SuperOver:
		r.Summary = team.Name + " won the super over"
	case lead > 0:
		left := s.starters(side) - 1 - last.Wickets
		r.Summary = fmt.Sprintf("%s won by %s", team.Name, plural(max(left, 1), "wicket"))
	default:
		r.Summary = fmt.Sprintf("%s won by %s", team.Name, plural(-lead, "run"))
	}
	return r
}

func (s *CricketState) starters(side int) int {
	n := 0
	for _, p := range s.Lineups[side].Players {
		if p.Starting {
			n++
		}
	}
	return n
}

func (s *CricketState) metrics() map[string]map[string]int {
	out := map[string]map[string]int{s.Lineups[0].ID: {}, s.Lineups[1].ID: {}}
	for _, in := range s.mainInnings() {
		balls := in.Balls
		if in.Reason == "all_out" {
			balls = in.Overs * s.Rules.BallsPerOver
		}
		bat, bowl := out[s.Lineups[in.Batting].ID], out[s.Lineups[1-in.Batting].ID]
		bat["for"], bat["balls_faced"] = in.Runs, balls
		bowl["against"], bowl["balls_bowled"] = in.Runs, balls
		bat["balls_per_over"], bowl["balls_per_over"] = s.Rules.BallsPerOver, s.Rules.BallsPerOver
	}
	return out
}

func (cricket) Stats(st State) []PlayerLine {
	s := st.(*CricketState)
	var lines []PlayerLine
	index := map[string]int{}
	for _, t := range s.Lineups {
		for _, p := range t.Players {
			if p.Starting {
				index[p.ID] = len(lines)
				lines = append(lines, PlayerLine{PlayerID: p.ID, TeamID: t.ID, Values: map[string]int{"matches": 1}})
			}
		}
	}
	line := func(id string) map[string]int {
		if i, ok := index[id]; ok {
			return lines[i].Values
		}
		return map[string]int{}
	}
	for _, in := range s.mainInnings() {
		for _, b := range in.Batters {
			v := line(b.ID)
			v["innings"]++
			v["runs"] += b.Runs
			v["balls"] += b.Balls
			v["dots_faced"] += b.Dots
			v["fours"] += b.Fours
			v["sixes"] += b.Sixes
			if b.Out {
				v["dismissals"]++
				v["out_"+b.HowOut]++
			} else {
				v["not_outs"]++
			}
			if i, ok := index[b.ID]; ok {
				lines[i].Progress = b.Progress
			}
		}
		for _, b := range in.Bowlers {
			if b.Balls+b.Wides+b.NoBalls == 0 {
				continue
			}
			v := line(b.ID)
			v["bowled"]++
			v["balls_bowled"] += b.Balls
			v["conceded"] += b.Runs
			v["wickets"] += b.Wickets
			v["maidens"] += b.Maidens
			v["dots_bowled"] += b.Dots
			v["wides"] += b.Wides
			v["no_balls"] += b.NoBalls
		}
		for _, f := range in.Fielders {
			v := line(f.ID)
			v["catches"] += f.Catches
			v["run_outs"] += f.RunOuts
			v["stumpings"] += f.Stumpings
		}
	}
	return lines
}

func (s *CricketState) Board() Board {
	b := Board{Phase: "ready", Next: "toss", Status: "Waiting for the toss"}
	for i, t := range s.Lineups {
		b.Teams[i] = TeamScore{TeamID: t.ID, Name: t.Name, Score: "-", Detail: "Yet to bat"}
	}
	for _, in := range s.mainInnings() {
		b.Teams[in.Batting].Score = fmt.Sprintf("%d/%d", in.Runs, in.Wickets)
		b.Teams[in.Batting].Detail = fmt.Sprintf("%s ov", s.overs(in.Balls))
	}
	if n := len(s.Innings); n > 2 {
		for _, in := range s.Innings[(n-1)/2*2:] {
			b.Teams[in.Batting].Detail = fmt.Sprintf("Super over %d/%d", in.Runs, in.Wickets)
		}
	}
	if s.Toss != nil {
		verb := "bat"
		if s.Toss.Decision == "bowl" {
			verb = "bowl"
		}
		b.Status = fmt.Sprintf("%s won the toss and will %s", s.Lineups[s.Lineups.team(s.Toss.Winner)].Name, verb)
		b.Next = "innings_start"
	}
	if r := s.Result(); r.Finished {
		b.Phase, b.Next, b.Status = "finished", "", r.Summary
		return b
	}
	in := s.current()
	if in == nil {
		if n := len(s.Innings); n > 0 {
			b.Phase, b.Next = "break", "innings_start"
			if n >= 2 {
				b.Next = "super_over_start"
				b.Status = "Tied. Super over next"
			}
			if n%2 == 1 {
				b.Status = fmt.Sprintf("Target %d", s.Innings[n-1].Runs+1)
			}
		}
		return b
	}
	b.Phase, b.Next = "live", "ball"
	switch {
	case in.Striker == "" || in.NonStriker == "":
		b.Next = "batter_in"
	case in.Bowler == "":
		b.Next = "bowler_change"
	}
	b.Status = s.chase(in)
	return b
}

func (s *CricketState) chase(in *CricketInnings) string {
	left := in.Overs*s.Rules.BallsPerOver - in.Balls
	if in.Target > 0 {
		return fmt.Sprintf("need %d from %d", in.Target-in.Runs, left)
	}
	if in.Balls == 0 {
		return "First innings"
	}
	return fmt.Sprintf("Run rate %.1f", float64(in.Runs*s.Rules.BallsPerOver)/float64(in.Balls))
}

func (cricket) Describe(st State, e Event) string {
	s := st.(*CricketState)
	name := s.Lineups.name
	switch e.Type {
	case "cricket.toss":
		return "Toss"
	case "cricket.innings_start":
		return "Start of innings"
	case "cricket.super_over_start":
		return "Start of super over"
	case "cricket.ball":
		b, err := decode[CricketBall](e)
		if err != nil {
			break
		}
		return describeBall(b, name)
	case "cricket.bowler_change":
		if p, err := decode[CricketBowlerChange](e); err == nil {
			return name(p.Bowler) + " to bowl"
		}
	case "cricket.batter_in":
		if p, err := decode[CricketBatterIn](e); err == nil {
			if p.TimedOut {
				return name(p.Batter) + " timed out"
			}
			return name(p.Batter) + " in"
		}
	case "cricket.retire":
		if p, err := decode[CricketRetire](e); err == nil {
			return name(p.Batter) + " retired"
		}
	case "cricket.penalty_runs":
		if p, err := decode[CricketPenalty](e); err == nil {
			return plural(p.Runs, "penalty run")
		}
	case "cricket.revised_target":
		return "New target"
	case "cricket.innings_end":
		return "End of innings"
	}
	return e.Type
}

func describeBall(b CricketBall, name func(string) string) string {
	var text string
	switch {
	case b.Wide:
		text = "Wide"
		if b.Byes > 0 {
			text += fmt.Sprintf(" and %d", b.Byes)
		}
	case b.NoBall:
		text = "No-ball"
		if n := b.BatRuns + b.Byes + b.LegByes; n > 0 {
			text += fmt.Sprintf(" and %d", n)
		}
	case b.Byes > 0:
		text = plural(b.Byes, "bye")
	case b.LegByes > 0:
		text = plural(b.LegByes, "leg bye")
	case b.BatRuns == 0:
		text = "Dot ball"
	default:
		text = plural(b.BatRuns, "run")
	}
	if b.Wicket != nil {
		how := strings.ReplaceAll(b.Wicket.Kind, "_", " ")
		if b.Wide || b.NoBall || b.BatRuns+b.Byes+b.LegByes > 0 {
			return fmt.Sprintf("%s, %s %s", text, name(b.Wicket.Batter), how)
		}
		return fmt.Sprintf("%s %s", name(b.Wicket.Batter), how)
	}
	return fmt.Sprintf("%s, %s", text, name(b.Striker))
}
