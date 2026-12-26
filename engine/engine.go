package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

type SportID string

const (
	Cricket    SportID = "cricket"
	Football   SportID = "football"
	Basketball SportID = "basketball"
	Volleyball SportID = "volleyball"
)

func Sports() []SportID {
	return []SportID{Cricket, Football, Basketball, Volleyball}
}

type Event struct {
	ID         string          `json:"id"`
	MatchID    string          `json:"match_id"`
	Seq        int             `json:"seq"`
	Epoch      int             `json:"epoch"`
	Type       string          `json:"type"`
	Version    int             `json:"version"`
	Payload    json.RawMessage `json:"payload" tstype:"unknown"`
	OccurredAt time.Time       `json:"occurred_at" tstype:"string"`
	DeviceID   string          `json:"device_id"`
}

type Config struct {
	Sport    SportID         `json:"sport"`
	Rules    json.RawMessage `json:"rules,omitempty" tstype:"{ [key: string]: unknown }"`
	Knockout bool            `json:"knockout"`
}

type Player struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Role     string `json:"role,omitempty"`
	Starting bool   `json:"starting"`
	Keeper   bool   `json:"keeper,omitempty"`
	Libero   bool   `json:"libero,omitempty"`
}

type Team struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Players []Player `json:"players"`
}

type Lineups [2]Team

type State interface {
	Board() Board
}

type Sport interface {
	Init(cfg Config, lineups Lineups) (State, error)
	Validate(s State, e Event) error
	Apply(s State, e Event) (State, error)
	Result(s State) Result
	Stats(s State) []PlayerLine
	Describe(s State, e Event) string
}

type TeamScore struct {
	TeamID string `json:"team_id"`
	Name   string `json:"name"`
	Score  string `json:"score"`
	Detail string `json:"detail"`
}

type Board struct {
	Teams  [2]TeamScore `json:"teams"`
	Phase  string       `json:"phase"`
	Status string       `json:"status"`
	Next   string       `json:"next"`
}

type Result struct {
	Finished bool                      `json:"finished"`
	Winner   string                    `json:"winner"`
	Drawn    bool                      `json:"drawn"`
	Summary  string                    `json:"summary"`
	Metrics  map[string]map[string]int `json:"metrics"`
}

type PlayerLine struct {
	PlayerID string         `json:"player_id"`
	TeamID   string         `json:"team_id"`
	Values   map[string]int `json:"values"`
	Progress []Point        `json:"progress,omitempty"`
}

type Point struct {
	At    int `json:"at"`
	Value int `json:"value"`
}

type RuleError struct {
	Code    string
	Message string
}

func (e *RuleError) Error() string { return e.Message }

func reject(code, format string, args ...any) error {
	return &RuleError{Code: code, Message: fmt.Sprintf(format, args...)}
}

func For(id SportID) (Sport, error) {
	switch id {
	case Cricket:
		return cricket{}, nil
	case Football:
		return football{}, nil
	case Basketball:
		return basketball{}, nil
	case Volleyball:
		return volleyball{}, nil
	}
	return nil, reject("unknown_sport", "Unknown sport %q.", id)
}

func decode[T any](e Event) (T, error) {
	var out T
	dec := json.NewDecoder(bytes.NewReader(e.Payload))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		return out, reject("bad_payload", "This %s entry can't be read.", e.Type)
	}
	return out, nil
}

func rulesFrom[T any](cfg Config, defaults T) (T, error) {
	if len(cfg.Rules) == 0 || string(cfg.Rules) == "null" {
		return defaults, nil
	}
	if err := json.Unmarshal(cfg.Rules, &defaults); err != nil {
		return defaults, reject("bad_rules", "These match rules can't be read.")
	}
	return defaults, nil
}

func Starters(cfg Config) (int, error) {
	switch cfg.Sport {
	case Cricket:
		r, err := rulesFrom(cfg, CricketDefaults())
		return r.Players, err
	case Football:
		r, err := rulesFrom(cfg, FootballDefaults())
		return r.Players, err
	case Basketball:
		r, err := rulesFrom(cfg, BasketballDefaults())
		return r.OnCourt, err
	case Volleyball:
		r, err := rulesFrom(cfg, VolleyballDefaults())
		return r.OnCourt, err
	}
	return 0, reject("bad_sport", "This sport isn't known.")
}

func (l Lineups) team(id string) int {
	for i := range l {
		if l[i].ID == id {
			return i
		}
	}
	return -1
}

func (l Lineups) check(starters int) error {
	if l[0].ID == "" || l[1].ID == "" || l[0].ID == l[1].ID {
		return reject("bad_lineup", "A match needs two different teams.")
	}
	seen := map[string]bool{}
	for _, t := range l {
		starting := 0
		for _, p := range t.Players {
			if p.ID == "" || seen[p.ID] {
				return reject("bad_lineup", "Each player can be listed once.")
			}
			seen[p.ID] = true
			if p.Starting {
				starting++
			}
		}
		if starting < 2 {
			return reject("bad_lineup", "%s needs at least 2 starting players.", t.Name)
		}
		if starters > 0 && starting > starters {
			return reject("bad_lineup", "%s can start with at most %d players.", t.Name, starters)
		}
	}
	return nil
}

func (l Lineups) player(id string) (Player, int) {
	for i, t := range l {
		for _, p := range t.Players {
			if p.ID == id {
				return p, i
			}
		}
	}
	return Player{}, -1
}

func (l Lineups) name(id string) string {
	if p, side := l.player(id); side >= 0 {
		return p.Name
	}
	return "Unknown"
}

func (l Lineups) member(teamID, playerID string) (int, error) {
	side := l.team(teamID)
	if side < 0 {
		return 0, reject("unknown_team", "That team isn't in this match.")
	}
	if _, at := l.player(playerID); at != side {
		return 0, reject("unknown_player", "That player isn't in %s.", l[side].Name)
	}
	return side, nil
}

func plural(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %ss", n, one)
}
