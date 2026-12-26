package engine

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

type BasketballRules struct {
	Quarters        int `json:"quarters"`
	QuarterMinutes  int `json:"quarter_minutes"`
	OnCourt         int `json:"on_court"`
	FoulLimit       int `json:"foul_limit"`
	BonusFrom       int `json:"bonus_from"`
	OvertimeMinutes int `json:"overtime_minutes"`
}

func BasketballDefaults() BasketballRules {
	return BasketballRules{Quarters: 4, QuarterMinutes: 10, OnCourt: 5, FoulLimit: 5, BonusFrom: 5, OvertimeMinutes: 5}
}

type MadeShot struct {
	Team     string `json:"team"`
	Player   string `json:"player"`
	Assisted bool   `json:"assisted"`
}

type BasketballState struct {
	Rules     BasketballRules     `json:"rules"`
	Lineups   Lineups             `json:"lineups"`
	Clock     Clock               `json:"clock"`
	Points    [2]int              `json:"points"`
	Fouls     [2]int              `json:"fouls"`
	Timeouts  [2]int              `json:"timeouts"`
	Bonus     [2]bool             `json:"bonus"`
	Courts    [2]Court            `json:"courts" tstype:"Court[]"`
	Stats     counts              `json:"stats" tstype:"{ [key: string]: { [key: string]: number } }"`
	Made      map[string]MadeShot `json:"made"`
	Progress  map[string][]Point  `json:"progress"`
	FouledOut string              `json:"fouled_out"`
	Moments   []Moment            `json:"moments"`
}

type BasketballShot struct {
	Team   string `json:"team"`
	Player string `json:"player"`
	Points int    `json:"points"`
	Made   bool   `json:"made"`
}

type BasketballFreeThrow struct {
	Team   string `json:"team"`
	Player string `json:"player"`
	Made   bool   `json:"made"`
}

type BasketballRebound struct {
	Team   string `json:"team"`
	Player string `json:"player"`
	Kind   string `json:"kind"`
}

type BasketballAssist struct {
	Team   string `json:"team"`
	Player string `json:"player"`
	Shot   string `json:"shot"`
}

type basketball struct{}

func (basketball) Init(cfg Config, lineups Lineups) (State, error) {
	rules, err := rulesFrom(cfg, BasketballDefaults())
	if err != nil {
		return nil, err
	}
	if rules.Quarters < 1 || rules.QuarterMinutes < 1 || rules.OnCourt < 2 || rules.FoulLimit < 1 || rules.OvertimeMinutes < 1 {
		return nil, reject("bad_rules", "Quarters, minutes and fouls must be above 0.")
	}
	if err := lineups.check(rules.OnCourt); err != nil {
		return nil, err
	}
	return &BasketballState{
		Moments: []Moment{},
		Rules:   rules, Lineups: lineups, Stats: counts{}, Made: map[string]MadeShot{}, Progress: map[string][]Point{},
		Courts: [2]Court{newCourt(lineups[0]), newCourt(lineups[1])},
	}, nil
}

func (b basketball) Validate(s State, e Event) error {
	_, err := b.Apply(s, e)
	return err
}

func (basketball) Apply(st State, e Event) (State, error) {
	prev := st.(*BasketballState)
	s := *prev
	s.Courts = [2]Court{prev.Courts[0].clone(), prev.Courts[1].clone()}
	s.Stats = prev.Stats.clone()
	s.Made = maps.Clone(prev.Made)
	s.Progress = maps.Clone(prev.Progress)
	s.Moments = slices.Clip(prev.Moments)
	s.Clock.tick(e.OccurredAt)
	if err := s.apply(e); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *BasketballState) apply(e Event) error {
	switch e.Type {
	case "basketball.substitution":
		return s.substitute(e)
	case "basketball.period_start":
		if s.Clock.Open || s.over() {
			return reject("quarter_open", "A new quarter can't start now.")
		}
		length := s.Rules.QuarterMinutes
		if s.Clock.Period >= s.Rules.Quarters {
			length = s.Rules.OvertimeMinutes
		}
		s.Clock.start(e.OccurredAt, 0, length)
		if s.Clock.Period <= s.Rules.Quarters {
			s.Fouls, s.Bonus = [2]int{}, [2]bool{}
		}
		return nil
	}
	if !s.Clock.Open {
		return reject("not_playing", "Start the quarter first.")
	}
	if s.FouledOut != "" {
		return reject("must_replace", "Replace %s first. They have fouled out.", s.Lineups.name(s.FouledOut))
	}
	switch e.Type {
	case "basketball.period_end":
		s.Clock.end()
		return nil
	case "basketball.clock_pause":
		if !s.Clock.Running {
			return reject("clock", "The clock is already paused.")
		}
		s.Clock.pause()
		return nil
	case "basketball.clock_resume":
		if s.Clock.Running {
			return reject("clock", "The clock is already running.")
		}
		s.Clock.resume(e.OccurredAt)
		return nil
	case "basketball.shot":
		return s.shot(e)
	case "basketball.free_throw":
		return s.freeThrow(e)
	case "basketball.assist":
		return s.assist(e)
	case "basketball.rebound":
		p, err := decode[BasketballRebound](e)
		if err != nil {
			return err
		}
		if p.Kind != "offensive" && p.Kind != "defensive" {
			return reject("bad_rebound", "Choose offensive or defensive.")
		}
		return s.count(p.Team, p.Player, "rebounds", p.Kind+"_rebounds")
	case "basketball.steal", "basketball.block", "basketball.turnover":
		p, err := decode[PlayEvent](e)
		if err != nil {
			return err
		}
		return s.count(p.Team, p.Player, strings.TrimPrefix(e.Type, "basketball.")+"s")
	case "basketball.foul":
		return s.foul(e)
	case "basketball.timeout":
		p, err := decode[PlayEvent](e)
		if err != nil {
			return err
		}
		side := s.Lineups.team(p.Team)
		if side < 0 {
			return reject("unknown_team", "Choose a team.")
		}
		s.Timeouts[side]++
		return nil
	}
	return reject("unknown_event", "Basketball has no %q entry.", e.Type)
}

func (s *BasketballState) onCourt(team, player string) (int, error) {
	side, err := s.Lineups.member(team, player)
	if err != nil {
		return 0, err
	}
	if !s.Courts[side].has(player) {
		return 0, reject("not_on_court", "%s isn't on court.", s.Lineups.name(player))
	}
	return side, nil
}

func (s *BasketballState) count(team, player string, keys ...string) error {
	if _, err := s.onCourt(team, player); err != nil {
		return err
	}
	for _, key := range keys {
		s.Stats.add(player, key, 1)
	}
	return nil
}

func (s *BasketballState) score(side int, player string, points int) {
	s.Points[side] += points
	s.Stats.add(player, "points", points)
	s.Progress[player] = append(slices.Clip(s.Progress[player]), Point{At: s.Clock.ElapsedMs/60000 + 1, Value: s.Stats[player]["points"]})
}

func (s *BasketballState) shot(e Event) error {
	p, err := decode[BasketballShot](e)
	if err != nil {
		return err
	}
	if p.Points != 2 && p.Points != 3 {
		return reject("bad_shot", "A shot is worth 2 or 3.")
	}
	side, err := s.onCourt(p.Team, p.Player)
	if err != nil {
		return err
	}
	keys := []string{"fg_attempts"}
	if p.Points == 3 {
		keys = append(keys, "three_attempts")
	}
	if p.Made {
		keys = append(keys, "fg_made")
		if p.Points == 3 {
			keys = append(keys, "three_made")
		}
		s.Made[e.ID] = MadeShot{Team: p.Team, Player: p.Player}
		s.score(side, p.Player, p.Points)
		s.note(e.ID, p.Team, p.Player, fmt.Sprintf("%d_points", p.Points))
	}
	return s.count(p.Team, p.Player, keys...)
}

func (s *BasketballState) freeThrow(e Event) error {
	p, err := decode[BasketballFreeThrow](e)
	if err != nil {
		return err
	}
	side, err := s.onCourt(p.Team, p.Player)
	if err != nil {
		return err
	}
	s.Stats.add(p.Player, "ft_attempts", 1)
	if p.Made {
		s.Stats.add(p.Player, "ft_made", 1)
		s.score(side, p.Player, 1)
	}
	return nil
}

func (s *BasketballState) assist(e Event) error {
	p, err := decode[BasketballAssist](e)
	if err != nil {
		return err
	}
	shot, ok := s.Made[p.Shot]
	if !ok || shot.Assisted || shot.Team != p.Team || shot.Player == p.Player {
		return reject("bad_assist", "An assist needs a teammate's made shot.")
	}
	shot.Assisted = true
	s.Made[p.Shot] = shot
	return s.count(p.Team, p.Player, "assists")
}

func (s *BasketballState) foul(e Event) error {
	p, err := decode[PlayEvent](e)
	if err != nil {
		return err
	}
	side, err := s.onCourt(p.Team, p.Player)
	if err != nil {
		return err
	}
	s.Stats.add(p.Player, "fouls", 1)
	s.Fouls[side]++
	s.Bonus[1-side] = s.Fouls[side] >= s.Rules.BonusFrom
	if s.Stats[p.Player]["fouls"] < s.Rules.FoulLimit {
		return nil
	}
	s.Courts[side].Barred[p.Player] = true
	s.note(e.ID, p.Team, p.Player, "fouled_out")
	if s.benchLeft(side) {
		s.FouledOut = p.Player
		return nil
	}
	s.Courts[side].leave(p.Player, s.Clock.ElapsedMs)
	return nil
}

func (s *BasketballState) benchLeft(side int) bool {
	c := s.Courts[side]
	return slices.ContainsFunc(s.Lineups[side].Players, func(p Player) bool { return !c.has(p.ID) && !c.Barred[p.ID] })
}

func (s *BasketballState) substitute(e Event) error {
	p, err := decode[SwapEvent](e)
	if err != nil {
		return err
	}
	if s.over() {
		return reject("match_over", "This match is over.")
	}
	side, err := s.onCourt(p.Team, p.Off)
	if err != nil {
		return err
	}
	if _, err := s.Lineups.member(p.Team, p.On); err != nil {
		return err
	}
	c := s.Courts[side]
	switch {
	case s.FouledOut != "" && p.Off != s.FouledOut:
		return reject("must_replace", "Replace %s first. They have fouled out.", s.Lineups.name(s.FouledOut))
	case c.has(p.On):
		return reject("already_on", "%s is already on court.", s.Lineups.name(p.On))
	case c.Barred[p.On]:
		return reject("fouled_out", "%s has fouled out.", s.Lineups.name(p.On))
	}
	c.leave(p.Off, s.Clock.ElapsedMs)
	c.enter(p.On, s.Clock.ElapsedMs)
	s.FouledOut = ""
	return nil
}

func (s *BasketballState) note(id, team, player, kind string) {
	remaining := max(s.Clock.LengthMin*60-s.Clock.PeriodMs/1000, 0)
	s.Moments = append(s.Moments, Moment{
		EventID: id, TeamID: team, Player: player, Kind: kind,
		Detail: fmt.Sprintf("%d-%d", s.Points[0], s.Points[1]),
		Clock:  fmt.Sprintf("P%d %d:%02d", s.Clock.Period, remaining/60, remaining%60),
	})
}

func (s *BasketballState) over() bool {
	return !s.Clock.Open && s.Clock.Period >= s.Rules.Quarters && s.Points[0] != s.Points[1]
}

func (basketball) Result(st State) Result {
	s := st.(*BasketballState)
	r := Result{Metrics: map[string]map[string]int{
		s.Lineups[0].ID: {"for": s.Points[0], "against": s.Points[1]},
		s.Lineups[1].ID: {"for": s.Points[1], "against": s.Points[0]},
	}}
	if !s.over() {
		return r
	}
	winner := 0
	if s.Points[1] > s.Points[0] {
		winner = 1
	}
	r.Finished, r.Winner = true, s.Lineups[winner].ID
	r.Summary = fmt.Sprintf("%s won by %s", s.Lineups[winner].Name, plural(s.Points[winner]-s.Points[1-winner], "point"))
	return r
}

func (basketball) Stats(st State) []PlayerLine {
	s := st.(*BasketballState)
	return linesFor(s.Lineups, s.Courts, s.Stats, s.Clock.ElapsedMs, s.Progress)
}

func (s *BasketballState) Board() Board {
	b := Board{Phase: "ready", Next: "period_start", Status: "Waiting for tip-off"}
	for i, t := range s.Lineups {
		b.Teams[i] = TeamScore{TeamID: t.ID, Name: t.Name, Score: fmt.Sprint(s.Points[i]), Detail: plural(s.Fouls[i], "foul")}
	}
	name := periodName(s.Clock.Period, s.Rules.Quarters, "quarter")
	switch {
	case s.Clock.Open:
		b.Phase, b.Next, b.Status = "live", "play", name
		if s.FouledOut != "" {
			b.Next = "substitution"
		}
	case s.over():
		b.Phase, b.Next, b.Status = "finished", "", basketball{}.Result(s).Summary
	case s.Clock.Period > 0:
		b.Phase, b.Status = "break", "End of "+strings.ToLower(name)
	}
	return b
}

func (basketball) Describe(st State, e Event) string {
	name := st.(*BasketballState).Lineups.name
	outcome := func(made bool) string {
		if made {
			return "made"
		}
		return "missed"
	}
	switch e.Type {
	case "basketball.shot":
		if p, err := decode[BasketballShot](e); err == nil {
			return fmt.Sprintf("%d points %s, %s", p.Points, outcome(p.Made), name(p.Player))
		}
	case "basketball.free_throw":
		if p, err := decode[BasketballFreeThrow](e); err == nil {
			return fmt.Sprintf("Free throw %s, %s", outcome(p.Made), name(p.Player))
		}
	case "basketball.rebound":
		if p, err := decode[BasketballRebound](e); err == nil {
			return "Rebound, " + name(p.Player)
		}
	case "basketball.assist":
		if p, err := decode[BasketballAssist](e); err == nil {
			return "Assist, " + name(p.Player)
		}
	}
	return describePlay(e, name)
}
