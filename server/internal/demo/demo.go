package demo

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/notes"
	"github.com/whynotramaa/howzat-app/server/internal/stats"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/tournaments"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type Service struct {
	app.Deps
	stats       *stats.Service
	tournaments *tournaments.Service
}

type Input struct {
	Sport    string `json:"sport"`
	Timezone string `json:"timezone"`
}

type Made struct {
	ID string `json:"id"`
}

func Register(r *web.Router, d app.Deps, figures *stats.Service, cups *tournaments.Service) *Service {
	s := &Service{d, figures, cups}
	r.Strict("POST /demo", web.Ready, s.create)
	r.Academy("POST /demo/reset", web.Head, s.reset)
	r.Academy("DELETE /demo", web.Head, s.remove)
	return s
}

func (s *Service) create(c *web.Context) (any, error) {
	var in Input
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return s.Create(c, c.Viewer.PersonID, in)
}

func (s *Service) Create(ctx context.Context, head string, in Input) (out Made, err error) {
	if _, ok := stories[engine.SportID(in.Sport)]; !ok || !s.Config.SportEnabled(engine.SportID(in.Sport)) {
		return out, web.Invalid("sport_unavailable", "There is no demo for that sport yet.")
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil || in.Timezone == "" || in.Timezone == "Local" {
		return out, web.Invalid("bad_timezone", "Choose a time zone.")
	}
	return out, s.Store.Tx(ctx, func(q *db.Queries) error {
		have, err := q.DemoOf(ctx, db.DemoOfParams{CreatedBy: head, Sport: in.Sport})
		if err == nil {
			out.ID = have
			return nil
		}
		if !store.Missing(err) {
			return err
		}
		out.ID, err = s.grow(ctx, q, head, in)
		return err
	})
}

func (s *Service) reset(c *web.Context) (any, error) {
	var out Made
	err := s.replace(c, func(q *db.Queries) (err error) {
		out.ID, err = s.grow(c, q, c.Academy.CreatedBy, Input{Sport: c.Academy.Sport, Timezone: c.Academy.Timezone})
		return err
	})
	return out, err
}

func (s *Service) remove(c *web.Context) (any, error) {
	return nil, s.replace(c, func(*db.Queries) error { return nil })
}

func (s *Service) replace(c *web.Context, then func(q *db.Queries) error) error {
	if !c.Academy.IsDemo {
		return web.Forbidden()
	}
	if err := s.Store.TxSQL(c, func(tx *sql.Tx, q *db.Queries) error {
		if err := s.erase(c, tx, q, c.Academy.ID); err != nil {
			return err
		}
		return then(q)
	}); err != nil {
		return err
	}
	s.Jobs.Wake()
	if err := os.RemoveAll(filepath.Dir(notes.Path(s.Config.DataDir, c.Academy.ID, "any"))); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(s.Config.DataDir, "logos", c.Academy.ID)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (s *Service) erase(ctx context.Context, tx *sql.Tx, q *db.Queries, academy string) error {
	members, err := q.DemoMembers(ctx, academy)
	if err != nil {
		return err
	}
	if err := store.EraseAcademy(ctx, tx, academy); err != nil {
		return err
	}
	for _, m := range members {
		if m.Invented {
			err = store.ErasePerson(ctx, tx, m.PersonID)
		} else {
			err = s.Jobs.Add(ctx, q, stats.PersonJob, m.PersonID, map[string]string{"person": m.PersonID}, s.Now())
		}
		if err != nil {
			return err
		}
	}
	return nil
}
