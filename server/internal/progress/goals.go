package progress

import (
	"context"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type GoalInput struct {
	Title   string  `json:"title"`
	StatKey string  `json:"stat_key"`
	Target  float64 `json:"target"`
	DueOn   string  `json:"due_on"`
}

type GoalState struct {
	Done bool `json:"done"`
}

type Goal struct {
	db.Goal     `tstype:",extends"`
	StatLabel   string   `json:"stat_label"`
	LowerBetter bool     `json:"lower_better"`
	Current     *float64 `json:"current"`
	CurrentText string   `json:"current_text"`
	Percent     *int     `json:"percent"`
}

func (s *Service) myGoals(c *web.Context) (any, error) {
	return goalsOf(c, s.Store.Q(), c.Viewer.PersonID, "")
}

func (s *Service) goals(c *web.Context) (any, error) {
	if err := access.StudentOrSelf(c, s.Store.Q(), c.Path("person")); err != nil {
		return nil, err
	}
	return goalsOf(c, s.Store.Q(), c.Path("person"), c.Academy.ID)
}

func goalsOf(ctx context.Context, q *db.Queries, person, academy string) ([]Goal, error) {
	rows, err := q.ListGoals(ctx, db.ListGoalsParams{PersonID: person, AcademyID: academy})
	if err != nil {
		return nil, err
	}
	played := map[string][]countedMatch{}
	out := []Goal{}
	for _, g := range rows {
		if _, ok := played[g.Sport]; !ok && g.StatKey != "" {
			if played[g.Sport], err = countedMatches(ctx, q, person, academy, g.Sport); err != nil {
				return nil, err
			}
		}
		out = append(out, measure(g, played[g.Sport]))
	}
	return out, nil
}

type countedMatch struct {
	playedAt string
	counts   map[string]int
}

func countedMatches(ctx context.Context, q *db.Queries, person, academy, sport string) ([]countedMatch, error) {
	rows, err := q.PersonCounts(ctx, db.PersonCountsParams{Sport: sport, PersonID: &person, AcademyID: academy})
	if err != nil {
		return nil, err
	}
	out := make([]countedMatch, len(rows))
	for i, r := range rows {
		out[i].playedAt = r.PlayedAt
		if err := r.Counts.Into(&out[i].counts); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func totalBetween(rows []countedMatch, from, until string) map[string]int {
	total := map[string]int{}
	for _, r := range rows {
		if r.playedAt >= from && (until == "" || r.playedAt < until) {
			engine.Merge(total, r.counts)
		}
	}
	return total
}

func measure(g db.Goal, played []countedMatch) Goal {
	out := Goal{Goal: g}
	if g.StatKey == "" {
		return out
	}
	stats := engine.Derive(engine.SportID(g.Sport), totalBetween(played, g.CreatedAt, ""))
	i := slices.IndexFunc(stats, func(s engine.Stat) bool { return s.Key == g.StatKey })
	if i < 0 {
		return out
	}
	out.StatLabel, out.LowerBetter, out.Current, out.CurrentText = stats[i].Label, stats[i].LowerBetter, stats[i].Value, stats[i].Text
	pct := 0
	switch {
	case out.Current == nil || g.Target <= 0:
	case out.LowerBetter && *out.Current > 0:
		pct = int(100 * g.Target / *out.Current)
	case out.LowerBetter:
		pct = 100
	default:
		pct = int(100 * *out.Current / g.Target)
	}
	pct = max(0, min(pct, 100))
	out.Percent = &pct
	return out
}

func (s *Service) addGoal(c *web.Context) (any, error) {
	var in GoalInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if in.Title = strings.TrimSpace(in.Title); in.Title == "" || len(in.Title) > 120 {
		return nil, web.Invalid("bad_title", "Give the goal a short title.")
	}
	if in.DueOn != "" {
		if _, err := time.Parse(time.DateOnly, in.DueOn); err != nil {
			return nil, web.Invalid("bad_date", "Choose a date.")
		}
	}
	if in.StatKey != "" {
		known := slices.ContainsFunc(engine.Derive(engine.SportID(c.Academy.Sport), nil), func(s engine.Stat) bool { return s.Key == in.StatKey })
		if !known || in.Target <= 0 {
			return nil, web.Invalid("bad_target", "Choose a stat and a target above 0.")
		}
	}
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := access.Student(c, q, c.Path("person")); err != nil {
			return err
		}
		return q.InsertGoal(c, db.InsertGoalParams{
			ID: uuid.NewV7().String(), AcademyID: c.Academy.ID, PersonID: c.Path("person"), Title: in.Title, Sport: c.Academy.Sport,
			StatKey: in.StatKey, Target: in.Target, DueOn: in.DueOn, CreatedBy: c.Viewer.PersonID, CreatedAt: store.Stamp(c.Now),
		})
	}); err != nil {
		return nil, err
	}
	return s.goals(c)
}

func (s *Service) setGoal(c *web.Context) (any, error) {
	var in GoalState
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	done := ""
	if in.Done {
		done = store.Stamp(c.Now)
	}
	return s.changeGoal(c, done, "")
}

func (s *Service) removeGoal(c *web.Context) (any, error) {
	return s.changeGoal(c, "", store.Stamp(c.Now))
}

func (s *Service) changeGoal(c *web.Context, done, removed string) (any, error) {
	var g db.Goal
	if err := s.Store.Tx(c, func(q *db.Queries) (err error) {
		if g, err = q.GetGoal(c, db.GetGoalParams{ID: c.Path("goal"), AcademyID: c.Academy.ID}); err != nil {
			return err
		}
		if err := access.Student(c, q, g.PersonID); err != nil {
			return err
		}
		return q.SetGoal(c, db.SetGoalParams{DoneAt: done, RemovedAt: removed, ID: g.ID, AcademyID: g.AcademyID})
	}); err != nil {
		return nil, err
	}
	return goalsOf(c, s.Store.Q(), g.PersonID, c.Academy.ID)
}
