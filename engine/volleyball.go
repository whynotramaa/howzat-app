package engine

import (
	"fmt"
	"maps"
	"slices"
)

type VolleyballRules struct {
	Sets           int  `json:"sets"`
	Points         int  `json:"points"`
	DecidingPoints int  `json:"deciding_points"`
	WinBy          int  `json:"win_by"`
	MaxSubs        int  `json:"max_subs"`
	PairedSubs     bool `json:"paired_subs"`
	OnCourt        int  `json:"on_court"`
}

func VolleyballDefaults() VolleyballRules {
	return VolleyballRules{Sets: 5, Points: 25, DecidingPoints: 15, WinBy: 2, MaxSubs: 6, OnCourt: 6}
}

type VolleyballSet struct {
	Points   [2]int           `json:"points"`
	Serving  int              `json:"serving"`
	Court    [2][]string      `json:"court"`
	Libero   [2]string        `json:"libero"`
	Replaced [2]string        `json:"replaced"`
	Subs     [2]int           `json:"subs"`
	Pairs    []VolleyballPair `json:"pairs"`
	Timeouts [2]int           `json:"timeouts"`
	Switched bool             `json:"switched"`
	Won      int              `json:"won"`
	Closed   bool             `json:"closed"`
}

type VolleyballPair struct {
	Starter string `json:"starter"`
	Sub     string `json:"sub"`
	Back    bool   `json:"back"`
}

type VolleyballState struct {
	Rules    VolleyballRules    `json:"rules"`
	Lineups  Lineups            `json:"lineups"`
	Sets     []VolleyballSet    `json:"sets"`
	SetsWon  [2]int             `json:"sets_won"`
	Played   map[string]bool    `json:"played"`
	Started  map[string]bool    `json:"started"`
	Stats    counts             `json:"stats" tstype:"{ [key: string]: { [key: string]: number } }"`
	Progress map[string][]Point `json:"progress"`
	Moments  []Moment           `json:"moments"`
}

type VolleyballSetStart struct {
	Serving string              `json:"serving"`
	Order   map[string][]string `json:"order,omitempty"`
}

type VolleyballTouch struct {
	Player string `json:"player"`
	Kind   string `json:"kind"`
}

type VolleyballRally struct {
	Winner  string            `json:"winner"`
	How     string            `json:"how,omitempty"`
	Player  string            `json:"player,omitempty"`
	Error   *VolleyballTouch  `json:"error,omitempty"`
	Touches []VolleyballTouch `json:"touches,omitempty"`
}

type VolleyballLibero struct {
	Team   string `json:"team"`
	Libero string `json:"libero"`
	Player string `json:"player"`
}

type volleyball struct{}

func (volleyball) Init(cfg Config, lineups Lineups) (State, error) {
	rules, err := rulesFrom(cfg, VolleyballDefaults())
	if err != nil {
		return nil, err
	}
	if rules.Sets < 1 || rules.Sets%2 == 0 || rules.Points < 1 || rules.DecidingPoints < 1 || rules.WinBy < 1 || rules.OnCourt < 2 {
		return nil, reject("bad_rules", "Use an odd number of sets and points above 0.")
	}
	if err := lineups.check(rules.OnCourt); err != nil {
		return nil, err
	}
	for _, t := range lineups {
		for _, p := range t.Players {
			if p.Libero && p.Starting {
				return nil, reject("bad_lineup", "The libero starts on the bench and swaps in.")
			}
		}
	}
	return &VolleyballState{
		Rules:    rules,
		Lineups:  lineups,
		Sets:     []VolleyballSet{},
		Moments:  []Moment{},
		Played:   map[string]bool{},
		Started:  map[string]bool{},
		Stats:    counts{},
		Progress: map[string][]Point{},
	}, nil
}

func (v volleyball) Validate(s State, e Event) error {
	_, err := v.Apply(s, e)
	return err
}

func (volleyball) Apply(st State, e Event) (State, error) {
	prev := st.(*VolleyballState)
	s := *prev
	s.Sets = slices.Clone(prev.Sets)
	if n := len(s.Sets); n > 0 {
		set := &s.Sets[n-1]
		set.Court = [2][]string{slices.Clone(set.Court[0]), slices.Clone(set.Court[1])}
		set.Pairs = slices.Clone(set.Pairs)
	}
	s.Played, s.Started = maps.Clone(prev.Played), maps.Clone(prev.Started)
	s.Stats = prev.Stats.clone()
	s.Progress = maps.Clone(prev.Progress)
	s.Moments = slices.Clip(prev.Moments)
	if err := s.apply(e); err != nil {
		return nil, err
	}
	return &s, nil
}

func (s *VolleyballState) set() *VolleyballSet {
	if n := len(s.Sets); n > 0 {
		return &s.Sets[n-1]
	}
	return nil
}

func (s *VolleyballState) playing() bool {
	set := s.set()
	return set != nil && set.Won < 0
}

func (s *VolleyballState) over() bool {
	return max(s.SetsWon[0], s.SetsWon[1]) > s.Rules.Sets/2
}

func (s *VolleyballState) apply(e Event) error {
	switch e.Type {
	case "volleyball.set_start":
		return s.startSet(e)
	case "volleyball.set_end":
		if set := s.set(); set == nil || set.Won < 0 || set.Closed {
			return reject("set_open", "This set isn't finished.")
		}
		s.set().Closed = true
		return nil
	}
	if !s.playing() {
		return reject("not_playing", "Start the set first.")
	}
	set := s.set()
	switch e.Type {
	case "volleyball.rally":
		return s.rally(set, e)
	case "volleyball.substitution":
		return s.substitute(set, e)
	case "volleyball.libero_swap":
		return s.swapLibero(set, e)
	case "volleyball.timeout":
		p, err := decode[PlayEvent](e)
		if err != nil {
			return err
		}
		side := s.Lineups.team(p.Team)
		if side < 0 {
			return reject("unknown_team", "Choose a team.")
		}
		set.Timeouts[side]++
		return nil
	}
	return reject("unknown_event", "Volleyball has no %q entry.", e.Type)
}

func (s *VolleyballState) startSet(e Event) error {
	p, err := decode[VolleyballSetStart](e)
	if err != nil {
		return err
	}
	if s.playing() || s.over() {
		return reject("set_open", "A new set can't start now.")
	}
	serving := s.Lineups.team(p.Serving)
	if serving < 0 {
		return reject("unknown_team", "Choose who serves first.")
	}
	set := VolleyballSet{Serving: serving, Won: -1, Pairs: []VolleyballPair{}}
	for side, t := range s.Lineups {
		order := slices.Clone(p.Order[t.ID])
		if order == nil {
			for _, pl := range t.Players {
				if pl.Starting {
					order = append(order, pl.ID)
				}
			}
		}
		if len(order) > s.Rules.OnCourt {
			return reject("bad_order", "%s have too many players on court.", t.Name)
		}
		for i, id := range order {
			pl, at := s.Lineups.player(id)
			if at != side || pl.Libero || slices.Contains(order[:i], id) {
				return reject("bad_order", "Check the serving order for %s.", t.Name)
			}
			s.Played[id] = true
			if len(s.Sets) == 0 {
				s.Started[id] = true
			}
		}
		if len(order) < 2 {
			return reject("bad_order", "%s need more players on court.", t.Name)
		}
		set.Court[side] = order
	}
	s.Sets = append(s.Sets, set)
	return nil
}

func (s *VolleyballState) rally(set *VolleyballSet, e Event) error {
	p, err := decode[VolleyballRally](e)
	if err != nil {
		return err
	}
	side := s.Lineups.team(p.Winner)
	if side < 0 {
		return reject("unknown_team", "Choose who won the rally.")
	}
	if err := s.recordRally(set, side, p); err != nil {
		return err
	}
	set.Points[side]++
	if set.Serving != side {
		set.Serving = side
		s.rotate(set, side)
	}
	s.note(e.ID, p, set)
	deciding := len(s.Sets) == s.Rules.Sets
	target := s.Rules.Points
	if deciding {
		target = s.Rules.DecidingPoints
		if max(set.Points[0], set.Points[1]) >= 8 {
			set.Switched = true
		}
	}
	if set.Points[side] >= target && set.Points[side]-set.Points[1-side] >= s.Rules.WinBy {
		set.Won = side
		s.SetsWon[side]++
	}
	return nil
}

func (s *VolleyballState) recordRally(set *VolleyballSet, side int, p VolleyballRally) error {
	keys := map[string]string{"ace": "aces", "kill": "kills", "block": "blocks"}
	switch key := keys[p.How]; {
	case key != "":
		if p.Player == "" {
			break
		}
		if !slices.Contains(set.Court[side], p.Player) {
			return reject("not_on_court", "%s isn't on court.", s.Lineups.name(p.Player))
		}
		if p.How == "block" && set.Libero[side] == p.Player {
			return reject("libero_block", "The libero can't block.")
		}
		if p.How == "ace" && (set.Serving != side || set.Court[side][0] != p.Player) {
			return reject("bad_ace", "Only the player serving can have an ace.")
		}
		s.Stats.add(p.Player, key, 1)
		s.Stats.add(p.Player, "points", 1)
		if p.How == "kill" {
			s.Stats.add(p.Player, "attempts", 1)
		}
		n := len(s.Sets)
		progress := slices.Clone(s.Progress[p.Player])
		if len(progress) > 0 && progress[len(progress)-1].At == n {
			progress[len(progress)-1].Value++
		} else {
			progress = append(progress, Point{At: n, Value: s.Stats[p.Player]["points"]})
		}
		s.Progress[p.Player] = progress
	case p.How == "" || p.How == "opponent_error":
		if p.Player != "" {
			return reject("bad_rally", "Choose an ace, kill or block for that player.")
		}
	default:
		return reject("bad_rally", "Choose how the rally ended.")
	}
	if p.Error != nil {
		if !slices.Contains(set.Court[1-side], p.Error.Player) {
			return reject("not_on_court", "%s isn't on court.", s.Lineups.name(p.Error.Player))
		}
		switch p.Error.Kind {
		case "attack":
			s.Stats.add(p.Error.Player, "attack_errors", 1)
			s.Stats.add(p.Error.Player, "attempts", 1)
		case "serve":
			if set.Serving == side || set.Court[1-side][0] != p.Error.Player {
				return reject("bad_error", "Only the player serving can make a serve error.")
			}
			s.Stats.add(p.Error.Player, "serve_errors", 1)
		default:
			return reject("bad_error", "Choose an attack or serve error.")
		}
	}
	for _, t := range p.Touches {
		if !slices.Contains(set.Court[0], t.Player) && !slices.Contains(set.Court[1], t.Player) {
			return reject("not_on_court", "%s isn't on court.", s.Lineups.name(t.Player))
		}
		switch t.Kind {
		case "attempt":
			s.Stats.add(t.Player, "attempts", 1)
		case "dig":
			s.Stats.add(t.Player, "digs", 1)
		default:
			return reject("bad_touch", "Choose an attempt or a dig.")
		}
	}
	return nil
}

func (s *VolleyballState) rotate(set *VolleyballSet, side int) {
	c := set.Court[side]
	set.Court[side] = append(c[1:], c[0])
	if set.Libero[side] != "" {
		if at := slices.Index(set.Court[side], set.Libero[side]); !backRow(at) {
			s.liberoOut(set, side, at)
		}
	}
}

func backRow(at int) bool { return at == 0 || at >= 4 }

func (s *VolleyballState) liberoOut(set *VolleyballSet, side, at int) {
	set.Court[side][at] = set.Replaced[side]
	set.Libero[side], set.Replaced[side] = "", ""
}

func (s *VolleyballState) substitute(set *VolleyballSet, e Event) error {
	p, err := decode[SwapEvent](e)
	if err != nil {
		return err
	}
	side, err := s.Lineups.member(p.Team, p.On)
	if err != nil {
		return err
	}
	at := slices.Index(set.Court[side], p.Off)
	on, _ := s.Lineups.player(p.On)
	switch {
	case at < 0:
		return reject("not_on_court", "%s isn't on court.", s.Lineups.name(p.Off))
	case slices.Contains(set.Court[side], p.On) || set.Replaced[side] == p.On:
		return reject("already_on", "%s is already playing.", s.Lineups.name(p.On))
	case on.Libero || set.Libero[side] == p.Off:
		return reject("libero_sub", "Use a libero swap instead.")
	case set.Subs[side] >= s.Rules.MaxSubs:
		return reject("no_subs", "%s have used all %d substitutions in this set.", s.Lineups[side].Name, s.Rules.MaxSubs)
	}
	if err := s.pair(set, p); err != nil {
		return err
	}
	set.Court[side][at] = p.On
	set.Subs[side]++
	s.Played[p.On] = true
	return nil
}

func (s *VolleyballState) pair(set *VolleyballSet, p SwapEvent) error {
	name := s.Lineups.name
	for i := range set.Pairs {
		pair := &set.Pairs[i]
		switch {
		case p.Off == pair.Sub && p.On == pair.Starter && !pair.Back:
			pair.Back = true
			return nil
		case !s.Rules.PairedSubs:
		case p.Off == pair.Sub && !pair.Back:
			return reject("paired_sub", "Only %s can come back for %s in this set.", name(pair.Starter), name(pair.Sub))
		case p.On == pair.Starter && !pair.Back:
			return reject("paired_sub", "%s can only come back for %s in this set.", name(pair.Starter), name(pair.Sub))
		case p.Off == pair.Starter || p.Off == pair.Sub || p.On == pair.Starter || p.On == pair.Sub:
			return reject("paired_sub", "%s and %s have already swapped both ways in this set.", name(pair.Starter), name(pair.Sub))
		}
	}
	set.Pairs = append(set.Pairs, VolleyballPair{Starter: p.Off, Sub: p.On})
	return nil
}

func (s *VolleyballState) swapLibero(set *VolleyballSet, e Event) error {
	p, err := decode[VolleyballLibero](e)
	if err != nil {
		return err
	}
	side, err := s.Lineups.member(p.Team, p.Libero)
	if err != nil {
		return err
	}
	pl, _ := s.Lineups.player(p.Libero)
	if !pl.Libero {
		return reject("not_libero", "%s isn't the libero.", pl.Name)
	}
	if set.Libero[side] == p.Libero {
		if p.Player != set.Replaced[side] {
			return reject("bad_swap", "%s comes back for the libero.", s.Lineups.name(set.Replaced[side]))
		}
		s.liberoOut(set, side, slices.Index(set.Court[side], p.Libero))
		return nil
	}
	at := slices.Index(set.Court[side], p.Player)
	if at < 0 || !backRow(at) || set.Libero[side] != "" {
		return reject("bad_swap", "The libero can only replace a back-row player.")
	}
	set.Court[side][at] = p.Libero
	set.Libero[side], set.Replaced[side] = p.Libero, p.Player
	s.Played[p.Libero] = true
	return nil
}

func (s *VolleyballState) note(id string, p VolleyballRally, set *VolleyballSet) {
	s.Moments = append(s.Moments, Moment{
		EventID: id, TeamID: p.Winner, Player: p.Player, Kind: p.How,
		Detail: fmt.Sprintf("%d-%d", set.Points[0], set.Points[1]), Clock: fmt.Sprintf("Set %d", len(s.Sets)),
	})
}

func (volleyball) Result(st State) Result {
	s := st.(*VolleyballState)
	var points [2]int
	for _, set := range s.Sets {
		points[0] += set.Points[0]
		points[1] += set.Points[1]
	}
	r := Result{Metrics: map[string]map[string]int{}}
	for side, t := range s.Lineups {
		r.Metrics[t.ID] = map[string]int{
			"sets_for": s.SetsWon[side], "sets_against": s.SetsWon[1-side],
			"for": points[side], "against": points[1-side],
		}
	}
	if !s.over() {
		return r
	}
	winner := 0
	if s.SetsWon[1] > s.SetsWon[0] {
		winner = 1
	}
	r.Finished, r.Winner = true, s.Lineups[winner].ID
	r.Summary = fmt.Sprintf("%s won %d-%d", s.Lineups[winner].Name, s.SetsWon[winner], s.SetsWon[1-winner])
	return r
}

func (volleyball) Stats(st State) []PlayerLine {
	s := st.(*VolleyballState)
	var lines []PlayerLine
	for _, t := range s.Lineups {
		for _, p := range t.Players {
			if !s.Played[p.ID] {
				continue
			}
			v := maps.Clone(s.Stats[p.ID])
			if v == nil {
				v = map[string]int{}
			}
			v["matches"] = 1
			if s.Started[p.ID] {
				v["starts"] = 1
			}
			lines = append(lines, PlayerLine{PlayerID: p.ID, TeamID: t.ID, Values: v, Progress: s.Progress[p.ID]})
		}
	}
	return lines
}

func (s *VolleyballState) Board() Board {
	b := Board{Phase: "ready", Next: "set_start", Status: "Waiting for the first serve"}
	set := s.set()
	for i, t := range s.Lineups {
		b.Teams[i] = TeamScore{TeamID: t.ID, Name: t.Name, Score: "0", Detail: plural(s.SetsWon[i], "set")}
		if set != nil {
			b.Teams[i].Score = fmt.Sprint(set.Points[i])
		}
		if s.over() {
			b.Teams[i].Score, b.Teams[i].Detail = fmt.Sprint(s.SetsWon[i]), ""
		}
	}
	switch {
	case s.over():
		b.Phase, b.Next, b.Status = "finished", "", volleyball{}.Result(s).Summary
	case s.playing():
		b.Phase, b.Next, b.Status = "live", "rally", fmt.Sprintf("Set %d", len(s.Sets))
	case set != nil:
		b.Phase, b.Status = "break", fmt.Sprintf("End of set %d", len(s.Sets))
	}
	return b
}

func (volleyball) Describe(st State, e Event) string {
	s := st.(*VolleyballState)
	switch e.Type {
	case "volleyball.rally":
		p, err := decode[VolleyballRally](e)
		if err != nil {
			break
		}
		if p.Player != "" {
			return fmt.Sprintf("Point, %s by %s", p.How, s.Lineups.name(p.Player))
		}
		if side := s.Lineups.team(p.Winner); side >= 0 {
			return "Point, " + s.Lineups[side].Name
		}
	case "volleyball.set_start":
		return "Start of set"
	case "volleyball.set_end":
		return "End of set"
	case "volleyball.libero_swap":
		return "Libero swap"
	}
	return describePlay(e, s.Lineups.name)
}
