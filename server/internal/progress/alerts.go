package progress

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/form"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	formDip    = "form_dip"
	absence    = "absence"
	noFeedback = "no_feedback"

	missedInARow   = 3
	feedbackDays   = 21
	registersSince = 120
)

type AlertDetail struct {
	Text    string       `json:"text"`
	Matches []form.Point `json:"matches,omitempty"`
}

type alertKey struct{ person, kind string }

func (s *Service) refreshAll(ctx context.Context) error {
	all, err := s.Store.Q().ActiveAcademies(ctx)
	if err != nil {
		return err
	}
	for _, a := range all {
		if err := s.Store.Tx(ctx, func(q *db.Queries) error { return s.refresh(ctx, q, a) }); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) refresh(ctx context.Context, q *db.Queries, a db.Academy) error {
	due, err := s.due(ctx, q, a)
	if err != nil {
		return err
	}
	open, err := q.OpenAlerts(ctx, a.ID)
	if err != nil {
		return err
	}
	now := store.Stamp(s.Now())
	for _, o := range open {
		key := alertKey{o.PersonID, o.Kind}
		detail, still := due[key]
		delete(due, key)
		if !still {
			err = q.ClearAlert(ctx, db.ClearAlertParams{ClearedAt: now, ID: o.ID})
		} else if body := raw.Of(detail); string(body) != string(o.Detail) {
			err = q.RewordAlert(ctx, db.RewordAlertParams{Detail: body, ID: o.ID})
		}
		if err != nil {
			return err
		}
	}
	for key, detail := range due {
		if err := q.RaiseAlert(ctx, db.RaiseAlertParams{
			ID:        uuid.NewV7().String(),
			AcademyID: a.ID,
			PersonID:  key.person,
			Kind:      key.kind,
			Detail:    raw.Of(detail),
			RaisedAt:  now,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) due(ctx context.Context, q *db.Queries, a db.Academy) (map[alertKey]AlertDetail, error) {
	students, err := q.ListStudents(ctx, db.ListStudentsParams{Sport: a.Sport, AcademyID: a.ID, Status: "active"})
	if err != nil {
		return nil, err
	}
	book, err := form.ForAcademy(ctx, q, a, s.Config.Form, form.Lately)
	if err != nil {
		return nil, err
	}
	registers, err := q.RecentRegisters(ctx, db.RecentRegistersParams{AcademyID: a.ID, StartsAt: store.Stamp(s.Now().AddDate(0, 0, -registersSince))})
	if err != nil {
		return nil, err
	}
	marks := map[string][]db.RecentRegistersRow{}
	for _, r := range registers {
		marks[r.PersonID] = append(marks[r.PersonID], r)
	}
	feedback, err := q.LastFeedback(ctx, a.ID)
	if err != nil {
		return nil, err
	}
	heard := map[string]string{}
	for _, f := range feedback {
		heard[f.PersonID] = f.Last
	}
	since := s.Now().AddDate(0, 0, -feedbackDays)
	out := map[alertKey]AlertDetail{}
	for _, p := range students {
		state, err := book.Of(p.ID, p.Role)
		if err != nil {
			return nil, err
		}
		if state.Dip {
			out[alertKey{p.ID, formDip}] = AlertDetail{
				Text:    fmt.Sprintf("%s: %.1f over the last %d, %.1f before", state.Label, state.Recent, len(state.Matches), state.Before),
				Matches: state.Matches,
			}
		}
		if missed(marks[p.ID]) {
			out[alertKey{p.ID, absence}] = AlertDetail{Text: fmt.Sprintf("Missed the last %d sessions", missedInARow)}
		}
		if s.Config.Voice && p.JoinedAt < store.Stamp(since) && heard[p.ID] < store.Stamp(since) && attended(marks[p.ID], since) {
			out[alertKey{p.ID, noFeedback}] = AlertDetail{Text: fmt.Sprintf("No note in %d days", feedbackDays)}
		}
	}
	return out, nil
}

func missed(newestFirst []db.RecentRegistersRow) bool {
	if len(newestFirst) < missedInARow {
		return false
	}
	for _, r := range newestFirst[:missedInARow] {
		if r.Status != "absent" {
			return false
		}
	}
	return true
}

func attended(marks []db.RecentRegistersRow, since time.Time) bool {
	for _, r := range marks {
		if r.Status != "absent" && r.StartsAt >= store.Stamp(since) {
			return true
		}
	}
	return false
}

func (s *Service) alerts(c *web.Context) (any, error) {
	rows, err := s.Store.Q().ListAlerts(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	out := []db.ListAlertsRow{}
	for _, r := range rows {
		if access.Student(c, s.Store.Q(), r.PersonID) == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

func (s *Service) dismiss(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		a, err := q.GetAlert(c, db.GetAlertParams{ID: c.Path("alert"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		if err := access.Student(c, q, a.PersonID); err != nil {
			return err
		}
		return q.DismissAlert(c, db.DismissAlertParams{DismissedAt: store.Stamp(c.Now), ID: a.ID, AcademyID: a.AcademyID})
	})
}
