package league

import (
	"fmt"
	"slices"
	"time"
)

const step = 15 * time.Minute

type Ground struct {
	ID     string
	Name   string
	Slots  int
	Opens  time.Duration
	Closes time.Duration
}

type Booking struct {
	ID     string
	Ground string
	Slot   int
	From   time.Time
	To     time.Time
	Teams  []string
}

type Calendar struct {
	Grounds []Ground
	First   time.Time
	Last    time.Time
	Length  time.Duration
	Rest    time.Duration
	Busy    []Booking
	People  map[string][]string
}

type Blocked struct {
	Limit   string
	Message string
}

func (b *Blocked) Error() string { return b.Message }

type Game struct {
	ID    string
	Teams []string
	After []string
}

func (c *Calendar) Fit(games []Game) (map[string]Booking, error) {
	placed := map[string]Booking{}
	for _, g := range games {
		b, err := c.place(g, placed)
		if err != nil {
			return nil, err
		}
		placed[g.ID] = b
		c.Busy = append(c.Busy, b)
	}
	return placed, nil
}

func (c *Calendar) place(g Game, placed map[string]Booking) (Booking, error) {
	earliest := c.First
	for _, id := range g.After {
		if ready := placed[id].To.Add(c.Rest); ready.After(earliest) {
			earliest = ready
		}
	}
	openLongEnough, restBlocks := false, false
	for day := c.First; !day.After(c.Last); day = day.AddDate(0, 0, 1) {
		type option struct {
			at     time.Time
			ground Ground
		}
		var options []option
		for _, ground := range c.Grounds {
			opens, closes := clock(day, ground.Opens), clock(day, ground.Closes)
			for at := opens; !at.Add(c.Length).After(closes); at = at.Add(step) {
				openLongEnough = true
				options = append(options, option{at, ground})
			}
		}
		slices.SortStableFunc(options, func(a, b option) int { return a.at.Compare(b.at) })
		for _, o := range options {
			if o.at.Before(earliest) {
				continue
			}
			b := Booking{ID: g.ID, Ground: o.ground.ID, From: o.at, To: o.at.Add(c.Length), Teams: g.Teams}
			if b.Slot = c.freeSlot(b, o.ground); b.Slot == 0 {
				continue
			}
			if c.tooSoon(b) != "" {
				restBlocks = true
				continue
			}
			return b, nil
		}
	}
	switch {
	case !openLongEnough:
		return Booking{}, &Blocked{"hours", fmt.Sprintf("No ground is open long enough for a %d minute match.", int(c.Length.Minutes()))}
	case restBlocks:
		return Booking{}, &Blocked{"rest", "There isn't enough time for every team to rest between matches. Add a day or shorten the rest."}
	}
	return Booking{}, &Blocked{"grounds", "The grounds are full on these dates. Add a ground, a slot or another day."}
}

func (c *Calendar) Check(b Booking) (Booking, error) {
	i := slices.IndexFunc(c.Grounds, func(g Ground) bool { return g.ID == b.Ground })
	if i < 0 {
		return b, &Blocked{"grounds", "Choose a ground."}
	}
	ground := c.Grounds[i]
	b.To = b.From.Add(c.Length)
	day := time.Date(b.From.Year(), b.From.Month(), b.From.Day(), 0, 0, 0, 0, b.From.Location())
	if b.From.Before(clock(day, ground.Opens)) || b.To.After(clock(day, ground.Closes)) {
		return b, &Blocked{"hours", ground.Name + " isn't open for the whole match."}
	}
	c.Busy = slices.DeleteFunc(c.Busy, func(o Booking) bool { return o.ID == b.ID })
	if b.Slot = c.freeSlot(b, ground); b.Slot == 0 {
		return b, &Blocked{"grounds", ground.Name + " is already full at that time."}
	}
	if clash := c.tooSoon(b); clash != "" {
		return b, &Blocked{"rest", clash}
	}
	return b, nil
}

func clock(day time.Time, at time.Duration) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, int(at.Minutes()), 0, 0, day.Location())
}

func (c *Calendar) freeSlot(b Booking, ground Ground) int {
	taken := map[int]bool{}
	unnumbered := 0
	for _, o := range c.Busy {
		if o.Ground != b.Ground || !o.From.Before(b.To) || !b.From.Before(o.To) {
			continue
		}
		if o.Slot == 0 {
			unnumbered++
		}
		taken[o.Slot] = true
	}
	free := 0
	for slot := ground.Slots; slot >= 1; slot-- {
		if taken[slot] {
			continue
		}
		if unnumbered > 0 {
			unnumbered--
			continue
		}
		free = slot
	}
	return free
}

func (c *Calendar) tooSoon(b Booking) string {
	for _, o := range c.Busy {
		overlaps := o.From.Before(b.To) && b.From.Before(o.To)
		near := o.From.Before(b.To.Add(c.Rest)) && b.From.Before(o.To.Add(c.Rest))
		for _, mine := range b.Teams {
			for _, theirs := range o.Teams {
				if mine == theirs && near {
					return "A team would have less than the minimum rest between matches."
				}
				if overlaps && c.share(mine, theirs) {
					return "A player would be in two matches at once."
				}
			}
		}
	}
	return ""
}

func (c *Calendar) share(a, b string) bool {
	return a != b && slices.ContainsFunc(c.People[a], func(p string) bool { return slices.Contains(c.People[b], p) })
}
