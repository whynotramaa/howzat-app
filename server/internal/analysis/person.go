package analysis

import (
	"context"
	"fmt"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	groupSize  = 10
	adultsFrom = 19
)

type Side struct {
	Pressure engine.Pressure `json:"pressure"`
	Duels    []engine.Duel   `json:"duels"`
	Pitch    engine.PitchMap `json:"pitch"`
	Balls    int             `json:"balls"`
}

type Person struct {
	Sport    string           `json:"sport"`
	Matches  int              `json:"matches"`
	Over     engine.SkillWeb  `json:"over"`
	Group    *engine.SkillWeb `json:"group"`
	Peers    string           `json:"peers"`
	Batting  *Side            `json:"batting"`
	Bowling  *Side            `json:"bowling"`
	Pairs    []engine.Pair    `json:"pairs"`
	Workload *engine.Workload `json:"workload"`
	Nets     []NetsSpell      `json:"nets"`
	People   []Who            `json:"people"`
}

func (s *Service) mine(c *web.Context) (any, error) {
	return s.personView(c, c.Path("sport"), "", c.Viewer.PersonID, c.Query("timezone"))
}

func (s *Service) person(c *web.Context) (any, error) {
	q, person := s.Store.Q(), c.Path("person")
	if err := access.StudentOrSelf(c, q, person); err != nil {
		return nil, err
	}
	out, err := s.personView(c, c.Academy.Sport, c.Academy.ID, person, c.Academy.Timezone)
	if err != nil || access.Student(c, q, person) != nil {
		return out, err
	}
	return out, s.addGroup(c, q, &out, person)
}

func (s *Service) personView(c *web.Context, sport, academy, person, timezone string) (Person, error) {
	q := s.Store.Q()
	out := Person{Sport: sport, Pairs: []engine.Pair{}, Nets: []NetsSpell{}, People: []Who{}}
	rows, err := q.PersonCounts(c, db.PersonCountsParams{Sport: sport, PersonID: &person, AcademyID: academy})
	if err != nil {
		return out, err
	}
	lines := make([]map[string]int, len(rows))
	for i, r := range rows {
		if err := r.Counts.Into(&lines[len(rows)-1-i]); err != nil {
			return out, err
		}
	}
	trained, err := s.trained(c, q, academy, person)
	if err != nil {
		return out, err
	}
	out.Matches = len(lines)
	out.Over = engine.SkillsOverTime(engine.SportID(sport), lines, trained)
	if engine.SportID(sport) != engine.Cricket {
		return out, nil
	}
	return out, s.addCricket(c, q, &out, academy, person, timezone)
}

func (s *Service) trained(ctx context.Context, q *db.Queries, academy, person string) (map[string]int, error) {
	rows, err := q.TrainedMinutes(ctx, db.TrainedMinutesParams{PersonID: person, Since: store.Stamp(s.Now().AddDate(0, 0, -trainDays)), AcademyID: academy})
	out := map[string]int{}
	for _, r := range rows {
		out[r.Skill] = int(r.Minutes)
	}
	return out, err
}

func (s *Service) addCricket(c *web.Context, q *db.Queries, out *Person, academy, person, timezone string) error {
	b, err := ofPerson(c, q, person, academy)
	if err != nil {
		return err
	}
	load, err := s.loads(c, q, academy, timezone, []string{person})
	if err != nil {
		return err
	}
	par := engine.ParOf(b.games)
	for _, side := range []struct {
		into    **Side
		bowling bool
	}{{&out.Batting, false}, {&out.Bowling, true}} {
		view := Side{
			Pressure: engine.PressureOf(b.games, person, side.bowling, par), Duels: engine.Duels(b.games, person, side.bowling, par), Pitch: engine.PitchOf(b.games, person, side.bowling, load.nets[person]),
		}
		if !side.bowling {
			view.Pitch = engine.PitchOf(b.games, person, false, nil)
		}
		for _, d := range view.Duels {
			view.Balls += d.Balls
		}
		if view.Balls+view.Pitch.Nets > 0 {
			*side.into = &view
		}
	}
	out.Pairs = engine.Pairs(b.games, person)
	if work, ok := load.work[person]; ok {
		out.Workload, out.Nets = &work, append(out.Nets, load.spell[person]...)
	}
	named := map[string]bool{}
	for _, side := range []*Side{out.Batting, out.Bowling} {
		if side != nil {
			for _, d := range side.Duels {
				named[d.Rival] = true
			}
		}
	}
	for _, p := range out.Pairs {
		named[p.Partner] = true
	}
	out.People = b.people(named)
	return nil
}

type peer struct {
	id     string
	age    int
	known  bool
	counts map[string]int
}

func (s *Service) addGroup(c *web.Context, q *db.Queries, out *Person, person string) error {
	rows, err := q.SquadCounts(c, db.SquadCountsParams{Sport: c.Academy.Sport, AcademyID: c.Academy.ID})
	if err != nil {
		return err
	}
	var squad []peer
	var me peer
	for _, r := range rows {
		p := peer{id: r.ID}
		p.age, p.known = people.Age(r.BirthDate, s.Now())
		if p.counts, err = countsOf(r.Counts); err != nil {
			return err
		}
		if r.ID == person {
			me = p
		}
		if p.counts["matches"] > 0 {
			squad = append(squad, p)
		}
	}
	group, label := peersOf(me, squad)
	trained, err := s.trained(c, q, c.Academy.ID, person)
	if err != nil {
		return err
	}
	web := engine.SkillsInGroup(engine.SportID(c.Academy.Sport), person, group, trained)
	out.Group, out.Peers = &web, label
	return nil
}

func peersOf(me peer, squad []peer) (map[string]map[string]int, string) {
	within := func(gap int) map[string]map[string]int {
		out := map[string]map[string]int{}
		for _, p := range squad {
			near := p.known && (p.age >= adultsFrom && me.age >= adultsFrom || p.age >= me.age-gap && p.age <= me.age+gap)
			if near || p.id == me.id {
				out[p.id] = p.counts
			}
		}
		return out
	}
	if me.known {
		for gap := 1; gap <= 2; gap++ {
			if group := within(gap); len(group) >= groupSize {
				if me.age >= adultsFrom {
					return group, fmt.Sprintf("%d adult players", len(group))
				}
				return group, fmt.Sprintf("%d players aged %d to %d", len(group), me.age-gap, me.age+gap)
			}
		}
	}
	all := map[string]map[string]int{}
	for _, p := range squad {
		all[p.id] = p.counts
	}
	return all, fmt.Sprintf("All %d players in the academy", len(all))
}
