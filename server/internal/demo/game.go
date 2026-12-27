package demo

import (
	"encoding/json"
	"math/rand/v2"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
)

type game struct {
	*engine.Match
	rng     *rand.Rand
	at      time.Time
	id      string
	setup   engine.Setup
	talents map[string]float64
}

func (g *game) add(kind string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return g.Append(engine.Event{
		ID:         uuid.NewV7().String(),
		MatchID:    g.id,
		Seq:        g.Seq() + 1,
		Epoch:      1,
		Type:       kind,
		Version:    1,
		Payload:    body,
		OccurredAt: g.at,
		DeviceID:   "demo",
	})
}

func (g *game) talent(player string) float64 {
	if t, ok := g.talents[player]; ok {
		return t
	}
	return 0.45
}

func (g *game) chance(p float64) bool { return g.rng.Float64() < p }

func pick[T any](rng *rand.Rand, from []T, weight func(T) float64) (out T, ok bool) {
	total := 0.0
	for _, v := range from {
		total += weight(v)
	}
	if total <= 0 {
		return out, false
	}
	at := rng.Float64() * total
	for _, v := range from {
		if at -= weight(v); at < 0 {
			return v, true
		}
	}
	return from[len(from)-1], true
}

func starters(t engine.Team) []engine.Player {
	var out []engine.Player
	for _, p := range t.Players {
		if p.Starting {
			out = append(out, p)
		}
	}
	return out
}
