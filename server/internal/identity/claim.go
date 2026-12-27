package identity

import (
	"context"
	"database/sql"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const undoMergeFor = 30 * 24 * time.Hour

type ClaimRequest struct {
	Code string `json:"code"`
}

type ClaimResult struct {
	Status string `json:"status"`
	Name   string `json:"name"`
}

func (s *Service) claim(c *web.Context) (any, error) {
	var in ClaimRequest
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	badCode := web.Invalid("bad_code", "That code isn't valid. Ask your academy for a new one.")
	var out ClaimResult
	err := s.Store.Tx(c, func(q *db.Queries) error {
		code, err := q.GetClaimCode(c, secret.Hash(secret.Clean(in.Code)))
		if store.Missing(err) {
			return badCode
		}
		if err != nil {
			return err
		}
		if _, err := q.GetLinkByPerson(c, code.PersonID); err == nil {
			return web.Conflict("already_claimed", "This profile is already linked to an account.")
		} else if !store.Missing(err) {
			return err
		}
		used, err := q.UseClaimCode(c, db.UseClaimCodeParams{Now: store.Stamp(c.Now), ID: code.ID})
		if err != nil {
			return err
		}
		if used == 0 {
			return badCode
		}
		student, err := q.GetPerson(c, code.PersonID)
		if err != nil {
			return err
		}
		out = ClaimResult{Status: "claimed", Name: student.Name}
		if c.Viewer.PersonID == "" {
			email, err := s.users.Email(c, c.Viewer.UserID)
			if err != nil {
				s.Log.Warn("email lookup failed", "error", err)
			}
			return q.InsertUserLink(c, db.InsertUserLinkParams{UserID: c.Viewer.UserID, PersonID: student.ID, Email: email, CreatedAt: store.Stamp(c.Now)})
		}
		return s.linkOrMerge(c, q, code, &out)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) linkOrMerge(c *web.Context, q *db.Queries, code db.ClaimCode, out *ClaimResult) error {
	matches, err := q.CountPersonMatches(c, &c.Viewer.PersonID)
	if err != nil {
		return err
	}
	memberships, err := q.MembershipsOf(c, c.Viewer.PersonID)
	if err != nil {
		return err
	}
	if matches == 0 && len(memberships) == 0 {
		if err := q.RelinkUser(c, db.RelinkUserParams{PersonID: code.PersonID, UserID: c.Viewer.UserID}); err != nil {
			return err
		}
		return q.MarkMerged(c, db.MarkMergedParams{MergedInto: code.PersonID, ID: c.Viewer.PersonID})
	}
	out.Status = "merge_requested"
	if err := q.InsertMerge(c, db.InsertMergeParams{
		ID:         uuid.NewV7().String(),
		AcademyID:  code.AcademyID,
		FromPerson: c.Viewer.PersonID,
		IntoPerson: code.PersonID,
		CreatedAt:  store.Stamp(c.Now),
	}); err != nil {
		return err
	}
	academy, err := q.GetAcademy(c, code.AcademyID)
	if err != nil {
		return err
	}
	heads, err := q.PeopleWithRole(c, db.PeopleWithRoleParams{AcademyID: academy.ID, Role: "head"})
	if err != nil {
		return err
	}
	return s.Notify.Send(c, q, notify.Message{
		Academy: academy, People: heads, Kind: notify.Join, Title: "Confirm a profile merge",
		Body: out.Name + " already has a solo profile.", Link: "/academy/requests", Dedupe: "merge/" + code.ID,
	})
}

func (s *Service) merges(c *web.Context) (any, error) { return s.Store.Q().ListMerges(c, c.Academy.ID) }

func (s *Service) decideMerge(c *web.Context) (any, error) {
	action := c.Path("action")
	err := s.Store.TxSQL(c, func(tx *sql.Tx, q *db.Queries) error {
		m, err := q.GetMerge(c, db.GetMergeParams{ID: c.Path("merge"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		status, moved := "", m.Moved
		switch {
		case action == "confirm" && m.Status == "requested":
			status = "confirmed"
			if moved, err = s.move(c, tx, q, m); err != nil {
				return err
			}
		case action == "decline" && m.Status == "requested":
			status = "declined"
		case action == "undo" && m.Status == "confirmed":
			status = "undone"
			decided, err := store.ParseStamp(m.DecidedAt)
			if err != nil {
				return err
			}
			if c.Now.Sub(decided) > undoMergeFor {
				return web.Conflict("too_late", "A merge can be undone for 30 days.")
			}
			if err := s.moveBack(c, tx, q, m); err != nil {
				return err
			}
		default:
			return web.Conflict("already_decided", "This merge has already been decided.")
		}
		if err := q.DecideMerge(c, db.DecideMergeParams{Status: status, Moved: moved, DecidedAt: store.Stamp(c.Now), ID: m.ID}); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{
			Academy: c.Academy.ID,
			Actor:   c.Viewer.PersonID,
			Action:  "merge." + status,
			Subject: m.IntoPerson,
			Detail:  map[string]any{"from": m.FromPerson},
			At:      c.Now,
		})
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.Store.Q().ListMerges(c, c.Academy.ID)
}

func (s *Service) move(ctx context.Context, tx *sql.Tx, q *db.Queries, m db.PersonMerge) (raw.JSON, error) {
	link, err := q.GetLinkByPerson(ctx, m.FromPerson)
	if err != nil {
		return nil, err
	}
	rows, err := store.MovePerson(ctx, tx, m.FromPerson, m.IntoPerson)
	if err != nil {
		return nil, err
	}
	if err := q.RelinkUser(ctx, db.RelinkUserParams{PersonID: m.IntoPerson, UserID: link.UserID}); err != nil {
		return nil, err
	}
	if err := q.MarkMerged(ctx, db.MarkMergedParams{MergedInto: m.IntoPerson, ID: m.FromPerson}); err != nil {
		return nil, err
	}
	return raw.Of(rows), s.rebuild(ctx, q, m)
}

func (s *Service) moveBack(ctx context.Context, tx *sql.Tx, q *db.Queries, m db.PersonMerge) error {
	var rows store.MovedRows
	if err := m.Moved.Into(&rows); err != nil {
		return err
	}
	link, err := q.GetLinkByPerson(ctx, m.IntoPerson)
	if err != nil {
		return err
	}
	if err := store.ReturnRows(ctx, tx, rows, m.IntoPerson, m.FromPerson); err != nil {
		return err
	}
	if err := q.RelinkUser(ctx, db.RelinkUserParams{PersonID: m.FromPerson, UserID: link.UserID}); err != nil {
		return err
	}
	if err := q.MarkMerged(ctx, db.MarkMergedParams{MergedInto: "", ID: m.FromPerson}); err != nil {
		return err
	}
	return s.rebuild(ctx, q, m)
}

func (s *Service) rebuild(ctx context.Context, q *db.Queries, m db.PersonMerge) error {
	for _, person := range []string{m.FromPerson, m.IntoPerson} {
		if err := s.Jobs.Add(ctx, q, "stats.person", person, map[string]string{"person": person}, s.Now()); err != nil {
			return err
		}
	}
	return nil
}
