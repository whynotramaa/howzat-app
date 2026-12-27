package schedule

import (
	"strings"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type Drill struct {
	Title   string `json:"title"`
	Minutes int    `json:"minutes"`
	Skill   string `json:"skill"`
}

type PlanInput struct {
	Title  string  `json:"title"`
	Drills []Drill `json:"drills"`
}

type PlanView struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	CreatedBy string  `json:"created_by"`
	Minutes   int     `json:"minutes"`
	Drills    []Drill `json:"drills"`
}

func (s *Service) plans(c *web.Context) (any, error) {
	q := s.Store.Q()
	plans, err := q.ListPlans(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	drills, err := q.ListDrills(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	out := make([]PlanView, len(plans))
	for i, p := range plans {
		out[i] = PlanView{ID: p.ID, Title: p.Title, CreatedBy: p.CreatedBy, Drills: []Drill{}}
		for _, d := range drills {
			if d.PlanID == p.ID {
				out[i].Drills = append(out[i].Drills, Drill{Title: d.Title, Minutes: d.Minutes, Skill: d.Skill})
				out[i].Minutes += d.Minutes
			}
		}
	}
	return out, nil
}

func (in *PlanInput) check() error {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || len(in.Title) > 80 {
		return web.Invalid("bad_title", "Enter a title.")
	}
	if len(in.Drills) > 30 {
		return web.Invalid("too_many", "A plan can have up to 30 drills.")
	}
	for _, d := range in.Drills {
		if strings.TrimSpace(d.Title) == "" || d.Minutes < 1 || d.Minutes > 240 {
			return web.Invalid("bad_drill", "Each drill needs a name and its minutes.")
		}
	}
	return nil
}

func (s *Service) addPlan(c *web.Context) (any, error) { return s.writePlan(c, "") }

func (s *Service) savePlan(c *web.Context) (any, error) { return s.writePlan(c, c.Path("plan")) }

func (s *Service) writePlan(c *web.Context, id string) (any, error) {
	var in PlanInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(); err != nil {
		return nil, err
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if id == "" {
			id = uuid.NewV7().String()
			if err := q.InsertPlan(c, db.InsertPlanParams{
				ID:        id,
				AcademyID: c.Academy.ID,
				Title:     in.Title,
				CreatedBy: c.Viewer.PersonID,
				CreatedAt: store.Stamp(c.Now),
			}); err != nil {
				return err
			}
		} else {
			if err := s.ownPlan(c, q, id); err != nil {
				return err
			}
			if _, err := q.RenamePlan(c, db.RenamePlanParams{Title: in.Title, ID: id, AcademyID: c.Academy.ID}); err != nil {
				return err
			}
		}
		if err := q.ClearDrills(c, db.ClearDrillsParams{PlanID: id, AcademyID: c.Academy.ID}); err != nil {
			return err
		}
		for i, d := range in.Drills {
			if err := q.InsertDrill(c, db.InsertDrillParams{
				PlanID:    id,
				Position:  i,
				AcademyID: c.Academy.ID,
				Title:     strings.TrimSpace(d.Title),
				Minutes:   d.Minutes,
				Skill:     d.Skill,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.plans(c)
}

func (s *Service) ownPlan(c *web.Context, q *db.Queries, id string) error {
	plan, err := q.GetPlan(c, db.GetPlanParams{ID: id, AcademyID: c.Academy.ID})
	if err != nil {
		return err
	}
	if !c.Roles.Head && plan.CreatedBy != c.Viewer.PersonID {
		return web.Forbidden()
	}
	return nil
}

func (s *Service) archivePlan(c *web.Context) (any, error) {
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := s.ownPlan(c, q, c.Path("plan")); err != nil {
			return err
		}
		_, err := q.ArchivePlan(c, db.ArchivePlanParams{ArchivedAt: store.Stamp(c.Now), ID: c.Path("plan"), AcademyID: c.Academy.ID})
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.plans(c)
}
