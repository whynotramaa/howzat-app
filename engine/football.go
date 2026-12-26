package engine

import (
	"fmt"
	"slices"
	"strings"
)

type FootballRules struct {
	Players          int  `json:"players"`
	Halves           int  `json:"halves"`
	HalfMinutes      int  `json:"half_minutes"`
	MaxSubs          int  `json:"max_subs"`
	Rolling          bool `json:"rolling"`
	ExtraHalfMinutes int  `json:"extra_half_minutes"`
	ShootoutKicks    int  `json:"shootout_kicks"`
}

func FootballDefaults() FootballRules {
	return FootballRules{Players: 11, Halves: 2, HalfMinutes: 45, MaxSubs: 5, ExtraHalfMinutes: 15, ShootoutKicks: 5}
}

func FootballPreset(players int) FootballRules {
	r := FootballDefaults()
	switch players {
	case 5:
		r.HalfMinutes = 20
	case 7:
		r.HalfMinutes = 25
	case 9:
		r.HalfMinutes = 30
	default:
		return r
	}
	r.Players, r.Rolling, r.MaxSubs, r.ExtraHalfMinutes = players, true, 0, 5
	return r
}

type FootballState struct {
	Rules    FootballRules `json:"rules"`
	Knockout bool          `json:"knockout"`
	Lineups  Lineups       `json:"lineups"`
	Clock    Clock         `json:"clock"`
	Goals    [2]int        `json:"goals"`
	Corners  [2]int        `json:"corners"`
	Subs     [2]int        `json:"subs"`
	Courts   [2]court      `json:"courts" tstype:"[Court, Court]"`
	Stats    counts        `json:"stats" tstype:"Record<string, Record<string, number>>"`
	Moments  []Moment      `json:"moments"`
	Kicks    []Kick        `json:"kicks"`
}

type Kick struct {
	Team   string `json:"team"`
	Player string `json:"player"`
	Scored bool   `json:"scored"`
}

type FootballGoal struct {
	Team   string `json:"team"`
	Scorer string `json:"scorer"`
	Assist string `json:"assist,omitempty"`
	Kind   string `json:"kind"`
}

type FootballShot struct {
	Team     string `json:"team"`
	Player   string `json:"player"`
	OnTarget bool   `json:"on_target"`
}

type FootballCard struct {
	Team   string `json:"team"`
	Player string `json:"player"`
	Color  string `json:"color"`
}

type FootballPenalty struct {
	Team    string `json:"team"`
	Player  string `json:"player"`
	Outcome string `json:"outcome"`
	Keeper  string `json:"keeper,omitempty"`
}

type football struct{}

func (football) Init(cfg Config, lineups Lineups) (State, error) {
	rules, err := rulesFrom(cfg, FootballDefaults())
	if err != nil {
		return nil, err
	}
	if rules.Players < 2 || rules.Halves < 1 || rules.HalfMinutes < 1 || rules.MaxSubs < 0 || rules.ShootoutKicks < 1 {
		return nil, reject("bad_rules", "Players, halves and minutes must be above 0.")
	}
	if err := lineups.check(rules.Players); err != nil {
		return nil, err
	}
	return &FootballState{
		Rules: rules, Knockout: cfg.Knockout, Lineups: lineups, Stats: counts{},
		Courts: [2]court{newCourt(lineups[0]), newCourt(lineups[1])},
	}, nil
}

func (f football) Validate(s State, e Event) error {
	_, err := f.Apply(s, e)
	return err
}

func (football) Apply(st State, e Event) (State, error) {
	prev := st.(*FootballState)
	s := *prev
	s.Courts = [2]court{prev.Courts[0].clone(), prev.Courts[1].clone()}
	s.Stats = prev.Stats.clone()
	s.Moments = slices.Clip(prev.Moments)
	s.Kicks = slices.Clip(prev.Kicks)
	s.Clock.tick(e.OccurredAt)
	if err := s.apply(e); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *FootballState) apply(e Event) error {
	switch e.Type {
	case "football.period_start":
		return s.startPeriod(e)
	case "football.shootout_kick":
		return s.kick(e)
	case "football.card":
		return s.card(e)
	case "football.substitution":
		return s.substitute(e)
	}
	if !s.Clock.Open {
		return reject("not_playing", "Start the half first.")
	}
	switch e.Type {
	case "football.period_end":
		s.Clock.end()
		return nil
	case "football.clock_pause":
		if !s.Clock.Running {
			return reject("clock", "The clock is already paused.")
		}
		s.Clock.pause()
		return nil
	case "football.clock_resume":
		if s.Clock.Running {
			return reject("clock", "The clock is already running.")
		}
		s.Clock.resume(e.OccurredAt)
		return nil
	case "football.goal":
		return s.goal(e)
	case "football.penalty_kick":
		return s.penaltyKick(e)
	case "football.shot":
		p, err := decode[FootballShot](e)
		if err != nil {
			return err
		}
		if err := s.onField(p.Team, p.Player); err != nil {
			return err
		}
		s.shot(p.Player, p.OnTarget)
		return nil
	case "football.save":
		return s.simple(e, "saves")
	case "football.foul":
		return s.simple(e, "fouls")
	case "football.offside":
		return s.simple(e, "offsides")
	case "football.corner":
		p, err := decode[PlayEvent](e)
		if err != nil {
			return err
		}
		side := s.Lineups.team(p.Team)
		if side < 0 {
			return reject("unknown_team", "Choose a team.")
		}
		s.Corners[side]++
		return nil
	}
	return reject("unknown_event", "Football has no %q entry.", e.Type)
}

func (s *FootballState) onField(team, player string) error {
	side, err := s.Lineups.member(team, player)
	if err != nil {
		return err
	}
	if !s.Courts[side].has(player) {
		return reject("not_on_field", "%s isn't on the field.", s.Lineups.name(player))
	}
	return nil
}

func (s *FootballState) simple(e Event, key string) error {
	p, err := decode[PlayEvent](e)
	if err != nil {
		return err
	}
	if err := s.onField(p.Team, p.Player); err != nil {
		return err
	}
	s.Stats.add(p.Player, key, 1)
	return nil
}

func (s *FootballState) shot(player string, onTarget bool) {
	s.Stats.add(player, "shots", 1)
	if onTarget {
		s.Stats.add(player, "shots_on_target", 1)
	}
}

func (s *FootballState) startPeriod(e Event) error {
	if _, err := decode[PeriodEvent](e); err != nil {
		return err
	}
	if s.Clock.Open {
		return reject("half_open", "This half is still going.")
	}
	if s.next() != "period_start" {
		return reject("match_over", "There are no more halves to play.")
	}
	s.Clock.start(s.Clock.Period+1, e.OccurredAt)
	return nil
}

func (s *FootballState) next() string {
	switch {
	case s.Clock.Open:
		return "play"
	case s.Clock.Period < s.Rules.Halves:
		return "period_start"
	case !s.Knockout || s.Goals[0] != s.Goals[1] && s.extraDone():
		return ""
	case s.Rules.ExtraHalfMinutes > 0 && s.Clock.Period < s.Rules.Halves+2:
		return "period_start"
	case s.shootoutWinner() < 0:
		return "shootout_kick"
	}
	return ""
}

func (s *FootballState) extraDone() bool {
	return s.Clock.Period != s.Rules.Halves+1
}

func (s *FootballState) goal(e Event) error {
	p, err := decode[FootballGoal](e)
	if err != nil {
		return err
	}
	side := s.Lineups.team(p.Team)
	if side < 0 {
		return reject("unknown_team", "Choose the team that scored.")
	}
	if !slices.Contains([]string{"open_play", "penalty", "free_kick", "own_goal"}, p.Kind) {
		return reject("bad_goal", "Choose how the goal was scored.")
	}
	scorerTeam := p.Team
	if p.Kind == "own_goal" {
		scorerTeam = s.Lineups[1-side].ID
	}
	if err := s.onField(scorerTeam, p.Scorer); err != nil {
		return err
	}
	if p.Assist != "" {
		if p.Assist == p.Scorer || p.Kind == "own_goal" || p.Kind == "penalty" {
			return reject("bad_assist", "This goal can't have that assist.")
		}
		if err := s.onField(p.Team, p.Assist); err != nil {
			return err
		}
		s.Stats.add(p.Assist, "assists", 1)
	}
	if p.Kind == "own_goal" {
		s.Stats.add(p.Scorer, "own_goals", 1)
	} else {
		s.Stats.add(p.Scorer, "goals", 1)
		s.shot(p.Scorer, true)
	}
	s.concede(1 - side)
	s.note(e.ID, p.Team, p.Scorer, "goal", p.Kind)
	return nil
}

func (s *FootballState) concede(side int) {
	s.Goals[1-side]++
	for id := range s.Courts[side].On {
		s.Stats.add(id, "conceded", 1)
	}
}

func (s *FootballState) penaltyKick(e Event) error {
	p, err := decode[FootballPenalty](e)
	if err != nil {
		return err
	}
	if err := s.onField(p.Team, p.Player); err != nil {
		return err
	}
	side := s.Lineups.team(p.Team)
	switch p.Outcome {
	case "scored":
		s.Stats.add(p.Player, "goals", 1)
		s.shot(p.Player, true)
		s.concede(1 - side)
		s.note(e.ID, p.Team, p.Player, "goal", "penalty")
	case "saved":
		s.shot(p.Player, true)
		if p.Keeper != "" {
			if err := s.onField(s.Lineups[1-side].ID, p.Keeper); err != nil {
				return err
			}
			s.Stats.add(p.Keeper, "saves", 1)
		}
		s.note(e.ID, p.Team, p.Player, "penalty_missed", "saved")
	case "missed":
		s.shot(p.Player, false)
		s.note(e.ID, p.Team, p.Player, "penalty_missed", "missed")
	default:
		return reject("bad_penalty", "Say if the penalty was scored, saved or missed.")
	}
	return nil
}

func (s *FootballState) card(e Event) error {
	p, err := decode[FootballCard](e)
	if err != nil {
		return err
	}
	side, err := s.Lineups.member(p.Team, p.Player)
	if err != nil {
		return err
	}
	if s.Clock.Period == 0 || s.Courts[side].Barred[p.Player] {
		return reject("bad_card", "%s can't be booked now.", s.Lineups.name(p.Player))
	}
	kind := p.Color
	switch p.Color {
	case "yellow":
		s.Stats.add(p.Player, "yellow_cards", 1)
		if s.Stats[p.Player]["yellow_cards"] == 2 {
			kind = "second_yellow"
		}
	case "red":
	default:
		return reject("bad_card", "Choose yellow or red.")
	}
	if kind != "yellow" {
		s.Stats.add(p.Player, "red_cards", 1)
		s.Courts[side].Barred[p.Player] = true
		if s.Courts[side].has(p.Player) {
			s.Courts[side].leave(p.Player, s.Clock.ElapsedMs)
		}
	}
	s.note(e.ID, p.Team, p.Player, "card", kind)
	return nil
}

func (s *FootballState) substitute(e Event) error {
	p, err := decode[SwapEvent](e)
	if err != nil {
		return err
	}
	if s.next() == "" || s.Clock.Period == 0 {
		return reject("not_playing", "Substitutions happen during the match.")
	}
	if err := s.onField(p.Team, p.Off); err != nil {
		return err
	}
	side, err := s.Lineups.member(p.Team, p.On)
	if err != nil {
		return err
	}
	c := s.Courts[side]
	switch {
	case c.has(p.On):
		return reject("already_on", "%s is already on the field.", s.Lineups.name(p.On))
	case c.Barred[p.On]:
		return reject("sent_off", "%s was sent off.", s.Lineups.name(p.On))
	case !s.Rules.Rolling && c.Played[p.On]:
		return reject("no_reentry", "%s has already been taken off.", s.Lineups.name(p.On))
	case !s.Rules.Rolling && s.Subs[side] >= s.Rules.MaxSubs:
		return reject("no_subs", "%s have used all %d substitutions.", s.Lineups[side].Name, s.Rules.MaxSubs)
	}
	c.leave(p.Off, s.Clock.ElapsedMs)
	c.enter(p.On, s.Clock.ElapsedMs)
	s.Subs[side]++
	s.note(e.ID, p.Team, p.On, "substitution", p.Off)
	return nil
}

func (s *FootballState) kick(e Event) error {
	p, err := decode[Kick](e)
	if err != nil {
		return err
	}
	if s.next() != "shootout_kick" {
		return reject("no_shootout", "There is no shootout now.")
	}
	if err := s.onField(p.Team, p.Player); err != nil {
		return err
	}
	if n := len(s.Kicks); n%2 == 1 && s.Kicks[n-1].Team == p.Team || n > 0 && n%2 == 0 && s.Kicks[0].Team != p.Team {
		return reject("wrong_team", "The other team kicks now.")
	}
	taken := 0
	for _, k := range s.Kicks {
		if k.Player == p.Player {
			taken++
		}
	}
	side := s.Lineups.team(p.Team)
	if taken > (len(s.Kicks)/2)/max(len(s.Courts[side].On), 1) {
		return reject("already_kicked", "%s has already taken a kick.", s.Lineups.name(p.Player))
	}
	s.Kicks = append(s.Kicks, p)
	return nil
}

func (s *FootballState) shootout() (scored, taken [2]int) {
	for _, k := range s.Kicks {
		side := s.Lineups.team(k.Team)
		taken[side]++
		if k.Scored {
			scored[side]++
		}
	}
	return scored, taken
}

func (s *FootballState) shootoutWinner() int {
	scored, taken := s.shootout()
	for side := range 2 {
		other := 1 - side
		left := max(s.Rules.ShootoutKicks-taken[other], 0)
		if taken[other] >= s.Rules.ShootoutKicks && taken[side] > taken[other] {
			left = 1
		}
		if scored[side] > scored[other]+left {
			return side
		}
	}
	return -1
}

func (s *FootballState) note(id, team, player, kind, detail string) {
	s.Moments = append(s.Moments, Moment{EventID: id, TeamID: team, Player: player, Kind: kind, Detail: detail, Clock: s.minute()})
}

func (s *FootballState) minute() string {
	length, before := s.Rules.HalfMinutes, (s.Clock.Period-1)*s.Rules.HalfMinutes
	if s.Clock.Period > s.Rules.Halves {
		length = s.Rules.ExtraHalfMinutes
		before = s.Rules.Halves*s.Rules.HalfMinutes + (s.Clock.Period-s.Rules.Halves-1)*length
	}
	played := s.Clock.PeriodMs/60000 + 1
	if played > length {
		return fmt.Sprintf("%d+%d", before+length, played-length)
	}
	return fmt.Sprint(before + played)
}

func (football) Result(st State) Result {
	s := st.(*FootballState)
	r := Result{Metrics: map[string]map[string]int{
		s.Lineups[0].ID: {"for": s.Goals[0], "against": s.Goals[1]},
		s.Lineups[1].ID: {"for": s.Goals[1], "against": s.Goals[0]},
	}}
	if s.Clock.Period == 0 || s.next() != "" {
		return r
	}
	r.Finished = true
	winner := -1
	if s.Goals[0] != s.Goals[1] {
		winner = 0
		if s.Goals[1] > s.Goals[0] {
			winner = 1
		}
	} else if s.Knockout {
		winner = s.shootoutWinner()
	}
	if winner < 0 {
		r.Drawn, r.Summary = true, "Match drawn"
		return r
	}
	r.Winner = s.Lineups[winner].ID
	r.Summary = s.Lineups[winner].Name + " won"
	if s.Goals[0] == s.Goals[1] {
		scored, _ := s.shootout()
		r.Summary += fmt.Sprintf(" %d-%d on penalties", scored[winner], scored[1-winner])
	}
	return r
}

func (football) Stats(st State) []PlayerLine {
	s := st.(*FootballState)
	lines := linesFor(s.Lineups, s.Courts, s.Stats, s.Clock.ElapsedMs, nil)
	needed := min(60, s.Rules.Halves*s.Rules.HalfMinutes*2/3)
	for _, l := range lines {
		if l.Values["minutes"] >= needed && l.Values["conceded"] == 0 {
			l.Values["clean_sheets"] = 1
		}
		l.Values["contributions"] = l.Values["goals"] + l.Values["assists"]
	}
	return lines
}

func (s *FootballState) Board() Board {
	b := Board{Phase: "ready", Next: s.next(), Status: "Waiting for kick-off"}
	scored, _ := s.shootout()
	for i, t := range s.Lineups {
		b.Teams[i] = TeamScore{TeamID: t.ID, Name: t.Name, Score: fmt.Sprint(s.Goals[i])}
		if len(s.Kicks) > 0 {
			b.Teams[i].Detail = fmt.Sprintf("Pens %d", scored[i])
		}
	}
	name := periodName(s.Clock.Period, s.Rules.Halves, "half")
	switch {
	case s.Clock.Open && s.Clock.Running:
		b.Phase, b.Status = "live", name
	case s.Clock.Open:
		b.Phase, b.Status = "live", name+", clock paused"
	case s.Clock.Period > 0 && b.Next == "":
		b.Phase, b.Status = "finished", football{}.Result(s).Summary
	case b.Next == "shootout_kick":
		b.Phase, b.Status = "live", "Penalty shootout"
	case s.Clock.Period > 0:
		b.Phase, b.Status = "break", "End of "+strings.ToLower(name)
	}
	return b
}

func (football) Describe(st State, e Event) string {
	name := st.(*FootballState).Lineups.name
	switch e.Type {
	case "football.goal":
		if p, err := decode[FootballGoal](e); err == nil {
			if p.Kind == "own_goal" {
				return "Own goal, " + name(p.Scorer)
			}
			return "Goal, " + name(p.Scorer)
		}
	case "football.card":
		if p, err := decode[FootballCard](e); err == nil {
			return strings.ToUpper(p.Color[:min(1, len(p.Color))]) + p.Color[min(1, len(p.Color)):] + " card, " + name(p.Player)
		}
	case "football.penalty_kick":
		if p, err := decode[FootballPenalty](e); err == nil {
			return "Penalty " + p.Outcome + ", " + name(p.Player)
		}
	case "football.shootout_kick":
		if p, err := decode[Kick](e); err == nil {
			if p.Scored {
				return "Shootout kick scored, " + name(p.Player)
			}
			return "Shootout kick missed, " + name(p.Player)
		}
	case "football.shot":
		if p, err := decode[FootballShot](e); err == nil {
			return "Shot, " + name(p.Player)
		}
	}
	return describePlay(e, name)
}

func describePlay(e Event, name func(string) string) string {
	_, kind, _ := strings.Cut(e.Type, ".")
	switch kind {
	case "period_start":
		return "Start of play"
	case "period_end":
		return "End of play"
	case "clock_pause":
		return "Clock paused"
	case "clock_resume":
		return "Clock resumed"
	case "substitution":
		if p, err := decode[SwapEvent](e); err == nil {
			return name(p.On) + " on for " + name(p.Off)
		}
	}
	label := strings.ReplaceAll(kind, "_", " ")
	if label != "" {
		label = strings.ToUpper(label[:1]) + label[1:]
	}
	if p, err := decode[PlayEvent](e); err == nil && p.Player != "" {
		return label + ", " + name(p.Player)
	}
	return label
}
