package engine

import (
	"fmt"
	"maps"
	"slices"
	"time"
)

type Clock struct {
	Period    int        `json:"period"`
	Running   bool       `json:"running"`
	Open      bool       `json:"open"`
	Since     *time.Time `json:"since" tstype:"string | null"`
	PeriodMs  int        `json:"period_ms"`
	ElapsedMs int        `json:"elapsed_ms"`
	FromMin   int        `json:"from_min"`
	LengthMin int        `json:"length_min"`
}

func (c *Clock) tick(at time.Time) {
	if c.Running && at.After(*c.Since) {
		ms := int(at.Sub(*c.Since).Milliseconds())
		c.PeriodMs += ms
		c.ElapsedMs += ms
		c.Since = &at
	}
}

func (c *Clock) start(at time.Time, from, length int) {
	c.Period, c.Open, c.Running, c.Since, c.PeriodMs = c.Period+1, true, true, &at, 0
	c.FromMin, c.LengthMin = from, length
}

func (c *Clock) pause() { c.Running, c.Since = false, nil }

func (c *Clock) resume(at time.Time) { c.Running, c.Since = true, &at }

func (c *Clock) end() {
	c.pause()
	c.Open = false
}

type Court struct {
	On      map[string]int  `json:"on"`
	Ms      map[string]int  `json:"ms"`
	Started map[string]bool `json:"started"`
	Played  map[string]bool `json:"played"`
	Barred  map[string]bool `json:"barred"`
}

func newCourt(t Team) Court {
	c := Court{On: map[string]int{}, Ms: map[string]int{}, Started: map[string]bool{}, Played: map[string]bool{}, Barred: map[string]bool{}}
	for _, p := range t.Players {
		if p.Starting {
			c.On[p.ID], c.Started[p.ID], c.Played[p.ID] = 0, true, true
		}
	}
	return c
}

func (c Court) clone() Court {
	return Court{On: maps.Clone(c.On), Ms: maps.Clone(c.Ms), Started: maps.Clone(c.Started), Played: maps.Clone(c.Played), Barred: maps.Clone(c.Barred)}
}

func (c Court) has(id string) bool {
	_, ok := c.On[id]
	return ok
}

func (c Court) enter(id string, now int) {
	c.On[id], c.Played[id] = now, true
}

func (c Court) leave(id string, now int) {
	c.Ms[id] += now - c.On[id]
	delete(c.On, id)
}

func (c Court) minutes(id string, now int) int {
	ms := c.Ms[id]
	if since, ok := c.On[id]; ok {
		ms += now - since
	}
	return ms / 60000
}

type counts map[string]map[string]int

func (c counts) add(id, key string, n int) {
	if c[id] == nil {
		c[id] = map[string]int{}
	}
	c[id][key] += n
}

func (c counts) clone() counts {
	out := make(counts, len(c))
	for id, v := range c {
		out[id] = maps.Clone(v)
	}
	return out
}

type Moment struct {
	EventID string `json:"event_id"`
	TeamID  string `json:"team_id"`
	Player  string `json:"player"`
	Kind    string `json:"kind"`
	Detail  string `json:"detail"`
	Clock   string `json:"clock"`
}

type PeriodEvent struct {
	Period int `json:"period,omitempty"`
}

type SwapEvent struct {
	Team string `json:"team"`
	Off  string `json:"off"`
	On   string `json:"on"`
}

type PlayEvent struct {
	Team   string `json:"team"`
	Player string `json:"player,omitempty"`
}

func periodName(n, regular int, one string) string {
	if n > regular {
		if one == "half" {
			return fmt.Sprintf("Extra time %d", n-regular)
		}
		if n == regular+1 {
			return "Overtime"
		}
		return fmt.Sprintf("Overtime %d", n-regular)
	}
	ordinal := []string{"First", "Second", "Third", "Fourth"}
	if n >= 1 && n <= len(ordinal) {
		return ordinal[n-1] + " " + one
	}
	return fmt.Sprintf("Period %d", n)
}

func linesFor(lineups Lineups, courts [2]Court, stats counts, now int, progress map[string][]Point) []PlayerLine {
	var lines []PlayerLine
	for side, t := range lineups {
		for _, p := range t.Players {
			if !courts[side].Played[p.ID] {
				continue
			}
			v := maps.Clone(stats[p.ID])
			if v == nil {
				v = map[string]int{}
			}
			v["matches"] = 1
			v["minutes"] = courts[side].minutes(p.ID, now)
			if courts[side].Started[p.ID] {
				v["starts"] = 1
			}
			lines = append(lines, PlayerLine{PlayerID: p.ID, TeamID: t.ID, Values: v, Progress: slices.Clone(progress[p.ID])})
		}
	}
	return lines
}
