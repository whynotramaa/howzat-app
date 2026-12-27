package privacy

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/lineup"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/notes"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/sheet"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	thinkAgain = 14 * 24 * time.Hour
	eraseJob   = "account.erase"
	former     = "Former player"
)

type Remover interface {
	Delete(ctx context.Context, userID string) error
}

type Service struct {
	app.Deps
	users Remover
}

type Leaving struct {
	DeleteAfter string `json:"delete_after"`
}

type erasure struct {
	User string `json:"user"`
}

func Register(r *web.Router, d app.Deps, users Remover) {
	s := &Service{d, users}
	r.Handle("POST /me/export", web.SignedIn, s.export)
	r.Handle("DELETE /me", web.SignedIn, s.leave)
	r.Handle("POST /me/keep", web.SignedIn, s.stay)
	d.Jobs.On(eraseJob, 10, s.erase, nil)
	d.Jobs.Every("account deletion", time.Hour, s.due)
}

func (s *Service) export(c *web.Context) (any, error) {
	if c.Viewer.PersonID == "" {
		return nil, web.NotFound()
	}
	tables := make([]sheet.Table, 0, len(sections))
	for _, section := range sections {
		head, rows, err := s.Store.Table(c, section.query, c.Viewer.PersonID)
		if err != nil {
			return nil, err
		}
		tables = append(tables, sheet.Table{Name: section.name, Head: head, Rows: rows})
	}
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		return audit.Log(c, q, audit.Entry{Actor: c.Viewer.PersonID, Action: "person.exported", Subject: c.Viewer.PersonID, At: c.Now})
	}); err != nil {
		return nil, err
	}
	if c.Query("format") == "xlsx" {
		return sheet.File("howzat-data.xlsx", tables...)
	}
	out := map[string][]map[string]any{}
	for _, t := range tables {
		list := []map[string]any{}
		for _, row := range t.Rows {
			entry := map[string]any{}
			for i, name := range t.Head {
				entry[name] = row[i]
			}
			list = append(list, entry)
		}
		out[t.Name] = list
	}
	body, err := json.MarshalIndent(out, "", "  ")
	return web.File{Name: "howzat-data.json", Type: "application/json", Body: body}, err
}

func (s *Service) leave(c *web.Context) (any, error) {
	return s.setDeletion(c, store.Stamp(c.Now.Add(thinkAgain)), "account.deletion_asked")
}

func (s *Service) stay(c *web.Context) (any, error) {
	return s.setDeletion(c, "", "account.deletion_cancelled")
}

func (s *Service) setDeletion(c *web.Context, after, action string) (any, error) {
	if c.Viewer.PersonID == "" {
		return nil, web.NotFound()
	}
	return Leaving{after}, s.Store.Tx(c, func(q *db.Queries) error {
		if err := q.SetDeleteAfter(c, db.SetDeleteAfterParams{DeleteAfter: after, UserID: c.Viewer.UserID}); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{Actor: c.Viewer.PersonID, Action: action, Subject: c.Viewer.PersonID, At: c.Now})
	})
}

func (s *Service) due(ctx context.Context) error {
	links, err := s.Store.Q().ListLinksToDelete(ctx, store.Stamp(s.Now()))
	if err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *db.Queries) error {
		for _, l := range links {
			if err := s.Jobs.Add(ctx, q, eraseJob, l.UserID, erasure{l.UserID}, s.Now()); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) erase(ctx context.Context, payload raw.JSON) error {
	var job erasure
	if err := payload.Into(&job); err != nil {
		return err
	}
	link, err := s.Store.Q().GetUserLink(ctx, job.User)
	if store.Missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if link.DeleteAfter == "" || link.DeleteAfter > store.Stamp(s.Now()) {
		return nil
	}
	if err := s.users.Delete(ctx, job.User); err != nil {
		return err
	}
	alone, err := s.Store.Q().SoloNotesAbout(ctx, link.PersonID)
	if err != nil {
		return err
	}
	spoken, err := s.Store.Q().NotesBy(ctx, link.PersonID)
	if err != nil {
		return err
	}
	for _, n := range alone {
		spoken = append(spoken, db.NotesByRow(n))
	}
	for _, n := range spoken {
		if err := os.Remove(notes.Path(s.Config.DataDir, n.AcademyID, n.ID)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return s.Store.TxSQL(ctx, func(tx *sql.Tx, q *db.Queries) error {
		if err := store.Forget(ctx, tx, link.PersonID); err != nil {
			return err
		}
		return s.forget(ctx, q, link, alone)
	})
}

func (s *Service) forget(ctx context.Context, q *db.Queries, link db.UserLink, alone []db.SoloNotesAboutRow) error {
	now, person := store.Stamp(s.Now()), link.PersonID
	for _, n := range alone {
		if err := q.EraseNote(ctx, db.EraseNoteParams{DeletedAt: now, ID: n.ID}); err != nil {
			return err
		}
	}
	for _, step := range []func() error{
		func() error { return q.LeaveBatches(ctx, db.LeaveBatchesParams{LeftAt: now, PersonID: person}) },
		func() error { return q.LeaveEverything(ctx, db.LeaveEverythingParams{EndedAt: now, PersonID: person}) },
		func() error { return q.DropAudioBy(ctx, person) },
		func() error { return q.ForgetReplies(ctx, link.UserID) },
		func() error { return q.ForgetMail(ctx, link.Email) },
		func() error { return q.AnonymisePerson(ctx, db.AnonymisePersonParams{DeletedAt: now, ID: person}) },
		func() error { return q.AnonymiseMatchPlayers(ctx, &person) },
		func() error { return q.AnonymiseSquads(ctx, &person) },
		func() error { return s.renamePicks(ctx, q, person) },
		func() error { return s.redraw(ctx, q, person) },
		func() error { return q.DeleteUserLink(ctx, link.UserID) },
	} {
		if err := step(); err != nil {
			return err
		}
	}
	return audit.Log(ctx, q, audit.Entry{Actor: person, Action: "account.deleted", Subject: person, At: s.Now()})
}

func (s *Service) renamePicks(ctx context.Context, q *db.Queries, person string) error {
	rows, err := q.SelectionsWith(ctx, person)
	if err != nil {
		return err
	}
	for _, r := range rows {
		var picks []lineup.Pick
		if err := r.Picks.Into(&picks); err != nil {
			return err
		}
		for i := range picks {
			if picks[i].PersonID == person {
				picks[i].Name = former
			}
		}
		if err := q.UpdateSelection(ctx, db.UpdateSelectionParams{
			Title:     r.Title,
			MatchID:   r.MatchID,
			BatchIds:  r.BatchIds,
			Picks:     raw.Of(picks),
			ID:        r.ID,
			AcademyID: r.AcademyID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) redraw(ctx context.Context, q *db.Queries, person string) error {
	ids, err := q.MatchesOf(ctx, &person)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := s.Jobs.Add(ctx, q, matches.StatsJob, id, map[string]string{"match": id}, s.Now()); err != nil {
			return err
		}
	}
	return nil
}
