package analysis

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const shelfLife = time.Minute

type kept[T any] struct {
	what T
	till time.Time
}

type shelf[T any] struct {
	sync.Mutex
	most int
	now  func() time.Time
	kept map[string]kept[T]
}

func newShelf[T any](most int, now func() time.Time) *shelf[T] {
	return &shelf[T]{most: most, now: now, kept: map[string]kept[T]{}}
}

func (s *shelf[T]) get(key string) (T, bool) {
	s.Lock()
	defer s.Unlock()
	out, ok := s.kept[key]
	return out.what, ok && s.now().Before(out.till)
}

func (s *shelf[T]) put(key string, what T) {
	s.Lock()
	defer s.Unlock()
	if len(s.kept) >= s.most {
		clear(s.kept)
	}
	s.kept[key] = kept[T]{what, s.now().Add(shelfLife)}
}

func (s *Service) commentary(c *web.Context) (any, error) {
	m, _, err := s.matches.See(c)
	if err != nil {
		return nil, err
	}
	return s.call(c, m, false)
}

func (s *Service) publicCommentary(c *web.Context) (any, error) {
	m, err := s.matches.SeePublic(c)
	if err != nil {
		return nil, err
	}
	return s.call(c, m, true)
}

func (s *Service) call(ctx context.Context, m db.Match, public bool) ([]engine.Call, error) {
	if engine.SportID(m.Sport) != engine.Cricket || m.Seq == 0 {
		return []engine.Call{}, nil
	}
	key := fmt.Sprintf("%s/%d/%d/%t", m.ID, m.Epoch, m.Seq, public)
	if out, ok := s.calls.get(key); ok {
		return out, nil
	}
	game, err := s.matches.Watch(ctx, s.Store.Q(), m, public)
	if err != nil {
		return nil, err
	}
	out, err := game.Commentary()
	if err == nil {
		s.calls.put(key, out)
	}
	return out, err
}

func (s *Service) story(c *web.Context) (any, error) {
	m, _, err := s.matches.See(c)
	if err != nil {
		return nil, err
	}
	return s.tell(c, m, false)
}

func (s *Service) publicStory(c *web.Context) (any, error) {
	m, err := s.matches.SeePublic(c)
	if err != nil {
		return nil, err
	}
	return s.tell(c, m, true)
}

func (s *Service) tell(ctx context.Context, m db.Match, public bool) (engine.Story, error) {
	empty := engine.Story{Points: []engine.StoryPoint{}, Turns: []engine.StoryTurn{}, Movers: []engine.StoryMover{}}
	if engine.SportID(m.Sport) != engine.Cricket || m.Seq == 0 {
		return empty, nil
	}
	key := fmt.Sprintf("%s/%d/%s/%t/%s", m.ID, m.Seq, m.Status, public, m.StartsAt)
	if out, ok := s.stories.get(key); ok {
		return out, nil
	}
	q := s.Store.Q()
	game, err := s.matches.Watch(ctx, q, m, public)
	if err != nil {
		return empty, err
	}
	var before book
	if m.AcademyID != nil {
		if before, err = ofAcademy(ctx, q, *m.AcademyID, m.BatchID, m.StartsAt, parGames); err != nil {
			return empty, err
		}
	}
	out, err := game.Story(engine.ParOf(before.games))
	if err != nil {
		return empty, err
	}
	s.stories.put(key, out)
	return out, nil
}

type MatchPlan struct {
	engine.Plan `tstype:",extends"`
	Matches     int    `json:"matches"`
	People      []Who  `json:"people"`
	Team        string `json:"team"`
}

func (s *Service) plan(c *web.Context) (any, error) {
	m, _, err := s.matches.See(c)
	if err != nil {
		return nil, err
	}
	if m.AcademyID == nil || !c.Roles.Staff() || engine.SportID(m.Sport) != engine.Cricket {
		return nil, web.Forbidden()
	}
	q := s.Store.Q()
	setup, err := matches.SetupOf(c, q, m, func(p db.ListMatchPlayersRow) string { return p.Name })
	if err != nil {
		return nil, err
	}
	players, err := q.ListMatchPlayers(c, m.ID)
	if err != nil {
		return nil, err
	}
	person := map[string]string{}
	mine := [2]int{}
	for _, p := range players {
		if p.PersonID == nil {
			continue
		}
		person[p.ID] = *p.PersonID
		if access.Student(c, q, *p.PersonID) == nil {
			for side, team := range setup.Lineups {
				if team.ID == p.TeamID {
					mine[side]++
				}
			}
		}
	}
	side := 0
	if mine[1] > mine[0] {
		side = 1
	}
	if mine[side] == 0 {
		return nil, web.Forbidden()
	}
	return s.planFor(c, q, m, setup.Lineups, side, person)
}

func (s *Service) planFor(c *web.Context, q *db.Queries, m db.Match, sides engine.Lineups, side int, person map[string]string) (MatchPlan, error) {
	b, err := ofAcademy(c, q, c.Academy.ID, "", m.StartsAt, gamesRead)
	if err != nil {
		return MatchPlan{}, err
	}
	named := func(t engine.Team) []engine.Player {
		var out []engine.Player
		for _, p := range t.Players {
			if id := person[p.ID]; id != "" {
				p.ID = id
			}
			if p.Starting {
				out = append(out, p)
			}
		}
		return out
	}
	planner := engine.Planner{Own: named(sides[side]), Rivals: named(sides[1-side]), Games: b.games, Counts: map[string]map[string]int{}, Par: engine.ParOf(b.games)}
	var ids []string
	out := MatchPlan{Matches: len(b.games), People: []Who{}, Team: sides[side].Name}
	for _, p := range append(planner.Own, planner.Rivals...) {
		who := Who{ID: p.ID, Name: p.Name}
		if b.who[p.ID].PersonID != "" {
			who.PersonID = p.ID
			ids = append(ids, p.ID)
		}
		out.People = append(out.People, who)
	}
	rows, err := q.SquadCounts(c, db.SquadCountsParams{Sport: m.Sport, AcademyID: c.Academy.ID})
	if err != nil {
		return out, err
	}
	for _, r := range rows {
		if planner.Counts[r.ID], err = countsOf(r.Counts); err != nil {
			return out, err
		}
	}
	load, err := s.loads(c, q, c.Academy.ID, c.Academy.Timezone, ids)
	if err != nil {
		return out, err
	}
	planner.Loads = load.work
	out.Plan = planner.Plan()
	return out, nil
}
