package engine

import (
	"errors"
	"slices"
)

const (
	Void  = "core.void"
	Amend = "core.amend"
)

type Setup struct {
	Config  Config  `json:"config"`
	Lineups Lineups `json:"lineups"`
}

type voidPayload struct {
	Target string `json:"target"`
}

type amendPayload struct {
	Target  string   `json:"target"`
	Type    string   `json:"type"`
	Payload rawValue `json:"payload"`
}

type rawValue []byte

func (r *rawValue) UnmarshalJSON(b []byte) error {
	*r = slices.Clone(b)
	return nil
}

type BrokenError struct {
	EventID string
	Seq     int
	Cause   error `tstype:"string"`
}

func (e *BrokenError) Error() string { return e.Cause.Error() }
func (e *BrokenError) Unwrap() error { return e.Cause }

type Match struct {
	setup  Setup
	sport  Sport
	log    []Event
	active []Event
	state  State
}

type Snapshot struct {
	Seq    int     `json:"seq"`
	Sport  SportID `json:"sport"`
	Board  Board   `json:"board"`
	State  State   `json:"state" tstype:"CricketState | FootballState | BasketballState | VolleyballState"`
	Result Result  `json:"result"`
	Undo   string  `json:"undo"`
	UndoID string  `json:"undo_id"`
}

type HistoryItem struct {
	Event   Event  `json:"event"`
	Kind    string `json:"kind"`
	Stamp   string `json:"stamp"`
	Ball    string `json:"ball"`
	Head    string `json:"head"`
	Line    string `json:"line"`
	Text    string `json:"text"`
	Voided  bool   `json:"voided"`
	Amended bool   `json:"amended"`
}

func NewMatch(setup Setup) (*Match, error) {
	sport, err := For(setup.Config.Sport)
	if err != nil {
		return nil, err
	}
	state, err := sport.Init(setup.Config, setup.Lineups)
	if err != nil {
		return nil, err
	}
	return &Match{setup: setup, sport: sport, state: state}, nil
}

func Replay(setup Setup, log []Event) (*Match, error) {
	m, err := NewMatch(setup)
	if err != nil {
		return nil, err
	}
	m.log = slices.Clone(log)
	if err := m.rebuild(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Match) Seq() int            { return len(m.log) }
func (m *Match) Log() []Event        { return m.log }
func (m *Match) State() State        { return m.state }
func (m *Match) Result() Result      { return m.sport.Result(m.state) }
func (m *Match) Stats() []PlayerLine { return m.sport.Stats(m.state) }
func (m *Match) Contains(id string) bool {
	return slices.ContainsFunc(m.log, func(e Event) bool { return e.ID == id })
}

func (m *Match) Append(e Event) error {
	if e.ID == "" || m.Contains(e.ID) {
		return reject("bad_event", "This entry needs its own ID.")
	}
	if e.Seq != m.Seq()+1 {
		return reject("seq_conflict", "This entry is out of order.")
	}
	if e.Type != Void && e.Type != Amend {
		next, err := m.sport.Apply(m.state, e)
		if err != nil {
			return err
		}
		m.state = next
		m.log = append(m.log, e)
		m.active = append(m.active, e)
		return nil
	}
	previous := *m
	m.log = append(slices.Clone(m.log), e)
	if err := m.rebuild(); err != nil {
		*m = previous
		return err
	}
	return nil
}

func (m *Match) Check(e Event) error { return m.sport.Validate(m.state, e) }

func (m *Match) rebuild() error {
	resolved, active, err := resolve(m.log)
	if err != nil {
		return err
	}
	state, err := m.sport.Init(m.setup.Config, m.setup.Lineups)
	if err != nil {
		return err
	}
	for _, e := range resolved {
		if state, err = m.sport.Apply(state, e); err != nil {
			return &BrokenError{EventID: e.ID, Seq: e.Seq, Cause: err}
		}
	}
	m.state, m.active = state, active
	return nil
}

func resolve(log []Event) (resolved, active []Event, err error) {
	for _, e := range log {
		switch e.Type {
		case Void:
			p, err := decode[voidPayload](e)
			if err != nil {
				return nil, nil, err
			}
			if len(active) == 0 || active[len(active)-1].ID != p.Target {
				return nil, nil, reject("bad_undo", "Only the latest entry can be undone.")
			}
			active = active[:len(active)-1]
		case Amend:
			p, err := decode[amendPayload](e)
			if err != nil {
				return nil, nil, err
			}
			if !slices.ContainsFunc(active, func(a Event) bool { return a.ID == p.Target && a.Type != Amend }) {
				return nil, nil, reject("bad_correction", "The entry to correct isn't in this match.")
			}
			active = append(active, e)
		default:
			active = append(active, e)
		}
	}
	for _, e := range active {
		if e.Type != Amend {
			resolved = append(resolved, e)
			continue
		}
		p, _ := decode[amendPayload](e)
		i := slices.IndexFunc(resolved, func(r Event) bool { return r.ID == p.Target })
		if p.Type != "" {
			resolved[i].Type = p.Type
		}
		resolved[i].Payload = []byte(p.Payload)
	}
	return resolved, active, nil
}

func (m *Match) Describe(e Event) string {
	switch e.Type {
	case Void:
		return "Undo"
	case Amend:
		if p, err := decode[amendPayload](e); err == nil {
			fixed := e
			fixed.Type, fixed.Payload = p.Type, []byte(p.Payload)
			return "Corrected to " + m.sport.Describe(m.state, fixed)
		}
	}
	return m.sport.Describe(m.state, e)
}

func (m *Match) Snapshot() Snapshot {
	s := Snapshot{Seq: m.Seq(), Sport: m.setup.Config.Sport, Board: m.state.Board(), State: m.state, Result: m.Result()}
	if n := len(m.active); n > 0 {
		s.UndoID = m.active[n-1].ID
		s.Undo = m.Describe(m.active[n-1])
	}
	return s
}

func (m *Match) History() []HistoryItem {
	live, amended := map[string]bool{}, map[string]bool{}
	for _, e := range m.active {
		live[e.ID] = true
		if e.Type == Amend {
			if p, err := decode[amendPayload](e); err == nil {
				amended[p.Target] = true
			}
		}
	}
	items := make([]HistoryItem, 0, len(m.log))
	var talk voice
	balls := m.numbered()
	for _, e := range m.log {
		kind, stamp := momentOf(e)
		head, line := m.retell(&talk, e)
		items = append(items, HistoryItem{
			Event: e, Kind: kind, Stamp: stamp, Ball: balls[e.ID], Head: head, Line: line, Text: m.Describe(e),
			Voided: e.Type != Void && !live[e.ID], Amended: amended[e.ID],
		})
	}
	return items
}

func ErrorCode(err error) string {
	var broken *BrokenError
	if errors.As(err, &broken) {
		return "breaks_later_event"
	}
	var rule *RuleError
	if errors.As(err, &rule) {
		return rule.Code
	}
	return "invalid"
}
