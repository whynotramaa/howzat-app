package schedule

import (
	"context"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	aheadDays   = 56
	longestSpan = 100 * 24 * time.Hour
	remindAhead = 24 * time.Hour
)

type Service struct {
	app.Deps
}

type SessionView struct {
	db.SessionsBetweenRow `tstype:",extends"`
	Answer                string `json:"answer"`
}

type SessionInput struct {
	BatchID  string `json:"batch_id"`
	GroundID string `json:"ground_id"`
	PlanID   string `json:"plan_id"`
	Title    string `json:"title"`
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
}

type CancelInput struct {
	Reason string `json:"reason"`
}

func Register(r *web.Router, d app.Deps) *Service {
	s := &Service{Deps: d}
	r.Academy("GET /sessions", web.Player, s.list)
	r.Academy("POST /sessions", web.Coach, s.add)
	r.Academy("PATCH /sessions/{session}", web.Coach, s.change)
	r.Academy("POST /sessions/{session}/cancel", web.Coach, s.cancel)
	r.Academy("GET /sessions/{session}/attendance", web.Coach, s.register)
	r.Academy("PUT /sessions/{session}/attendance", web.Coach, s.saveRegister)
	r.Academy("PUT /sessions/{session}/availability", web.Player, s.answer)
	r.Academy("GET /people/{person}/attendance", web.Player, s.personAttendance)
	r.Handle("GET /me/attendance", web.Ready, s.myAttendance)

	r.Academy("GET /series", web.Coach, s.series)
	r.Academy("POST /series", web.Head, s.addSeries)
	r.Academy("DELETE /series/{series}", web.Head, s.endSeries)
	r.Academy("GET /holidays", web.Player, s.holidays)
	r.Academy("POST /holidays", web.Head, s.addHoliday)
	r.Academy("DELETE /holidays/{holiday}", web.Head, s.deleteHoliday)

	r.Academy("GET /plans", web.Coach, s.plans)
	r.Academy("POST /plans", web.Coach, s.addPlan)
	r.Academy("PUT /plans/{plan}", web.Coach, s.savePlan)
	r.Academy("DELETE /plans/{plan}", web.Coach, s.archivePlan)

	d.Jobs.Every("sessions", 12*time.Hour, s.extendAll)
	d.Jobs.Every("reminders", time.Minute, s.remind)
	return s
}

func (s *Service) list(c *web.Context) (any, error) {
	since, err1 := store.ParseStamp(c.Query("from"))
	until, err2 := store.ParseStamp(c.Query("to"))
	if err1 != nil || err2 != nil || until.Before(since) || until.Sub(since) > longestSpan {
		return nil, web.Invalid("bad_range", "Choose a shorter range of dates.")
	}
	q := s.Store.Q()
	mine, err := access.Batches(c, q)
	if err != nil {
		return nil, err
	}
	batches := make([]string, 0, len(mine))
	for id := range mine {
		if batch := c.Query("batch"); batch == "" || batch == id {
			batches = append(batches, id)
		}
	}
	rows, err := q.SessionsBetween(c, db.SessionsBetweenParams{AcademyID: c.Academy.ID, Since: store.Stamp(since), Until: store.Stamp(until), Batches: batches})
	if err != nil {
		return nil, err
	}
	out := make([]SessionView, len(rows))
	ids := make([]string, len(rows))
	for i, r := range rows {
		out[i].SessionsBetweenRow, ids[i] = r, r.ID
	}
	answers, err := q.MyAvailability(c, db.MyAvailabilityParams{PersonID: c.Viewer.PersonID, Subjects: ids})
	if err != nil {
		return nil, err
	}
	given := map[string]string{}
	for _, a := range answers {
		given[a.SubjectID] = a.Answer
	}
	for i := range out {
		out[i].Answer = given[out[i].ID]
	}
	return out, nil
}

func (in *SessionInput) check() error {
	starts, err1 := store.ParseStamp(in.StartsAt)
	ends, err2 := store.ParseStamp(in.EndsAt)
	if err1 != nil || err2 != nil || !starts.Before(ends) || ends.Sub(starts) > 24*time.Hour {
		return web.Invalid("bad_times", "The end must be after the start.")
	}
	in.StartsAt, in.EndsAt = store.Stamp(starts), store.Stamp(ends)
	if in.Title == "" {
		in.Title = "Training"
	}
	if len(in.Title) > 80 {
		return web.Invalid("bad_title", "Use a shorter title.")
	}
	return nil
}

func (s *Service) add(c *web.Context) (any, error) {
	var in SessionInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(); err != nil {
		return nil, err
	}
	id := uuid.NewV7().String()
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := access.Batch(c, q, in.BatchID); err != nil {
			return err
		}
		if err := s.checkPlace(c, q, in); err != nil {
			return err
		}
		return q.InsertSession(c, db.InsertSessionParams{
			ID:        id,
			AcademyID: c.Academy.ID,
			BatchID:   in.BatchID,
			GroundID:  in.GroundID,
			PlanID:    in.PlanID,
			Title:     in.Title,
			StartsAt:  in.StartsAt,
			EndsAt:    in.EndsAt,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.Store.Q().GetSession(c, db.GetSessionParams{ID: id, AcademyID: c.Academy.ID})
}

func (s *Service) checkPlace(c *web.Context, q *db.Queries, in SessionInput) error {
	if in.PlanID != "" {
		n, err := q.OwnsPlan(c, db.OwnsPlanParams{ID: in.PlanID, AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		if n == 0 {
			return web.NotFound()
		}
	}
	return access.Ground(c, q, c.Academy.ID, in.GroundID)
}

func (s *Service) mySession(c *web.Context, q *db.Queries) (db.Session, error) {
	session, err := q.GetSession(c, db.GetSessionParams{ID: c.Path("session"), AcademyID: c.Academy.ID})
	if err != nil {
		return session, err
	}
	return session, access.Batch(c, q, session.BatchID)
}

func (s *Service) change(c *web.Context) (any, error) {
	var in SessionInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(); err != nil {
		return nil, err
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		old, err := s.mySession(c, q)
		if err != nil {
			return err
		}
		if old.Status == "cancelled" {
			return web.Conflict("cancelled", "This session was cancelled.")
		}
		if err := s.checkPlace(c, q, in); err != nil {
			return err
		}
		if err := q.UpdateSession(c, db.UpdateSessionParams{
			Title:     in.Title,
			StartsAt:  in.StartsAt,
			EndsAt:    in.EndsAt,
			GroundID:  in.GroundID,
			PlanID:    in.PlanID,
			ID:        old.ID,
			AcademyID: c.Academy.ID,
		}); err != nil {
			return err
		}
		if old.StartsAt == in.StartsAt && old.GroundID == in.GroundID {
			return nil
		}
		return s.tell(c, q, c.Academy, old.BatchID, notify.Message{
			Kind:   notify.Change,
			Title:  in.Title + " has moved",
			Body:   When(in.StartsAt, c.Academy.Timezone),
			Dedupe: "moved/" + old.ID + "/" + store.Stamp(c.Now),
		})
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.Store.Q().GetSession(c, db.GetSessionParams{ID: c.Path("session"), AcademyID: c.Academy.ID})
}

func (s *Service) cancel(c *web.Context) (any, error) {
	var in CancelInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		session, err := s.mySession(c, q)
		if err != nil {
			return err
		}
		return s.cancelOne(c, q, c.Academy, session, in.Reason)
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.Store.Q().GetSession(c, db.GetSessionParams{ID: c.Path("session"), AcademyID: c.Academy.ID})
}

func (s *Service) cancelOne(ctx context.Context, q *db.Queries, a db.Academy, session db.Session, reason string) error {
	n, err := q.CancelSession(ctx, db.CancelSessionParams{CancelReason: reason, ID: session.ID, AcademyID: a.ID})
	if err != nil || n == 0 || session.StartsAt <= store.Stamp(s.Now()) {
		return err
	}
	body := When(session.StartsAt, a.Timezone)
	if reason != "" {
		body += ". " + reason
	}
	return s.tell(ctx, q, a, session.BatchID, notify.Message{
		Kind:   notify.Change,
		Urgent: true,
		Title:  session.Title + " is cancelled",
		Body:   body,
		Dedupe: "cancelled/" + session.ID,
	})
}

func (s *Service) tell(ctx context.Context, q *db.Queries, a db.Academy, batch string, m notify.Message) error {
	to, err := q.SessionPeople(ctx, db.SessionPeopleParams{AcademyID: a.ID, BatchID: batch})
	if err != nil {
		return err
	}
	m.Academy, m.People, m.Link = a, to, "/schedule"
	return s.Notify.Send(ctx, q, m)
}

func When(stamp, zone string) string {
	at, err := store.ParseStamp(stamp)
	if err != nil {
		return stamp
	}
	if loc, err := time.LoadLocation(zone); err == nil {
		at = at.In(loc)
	}
	return at.Format("Mon 2 Jan, 15:04")
}

func (s *Service) remind(ctx context.Context) error {
	now := s.Now()
	due, err := s.Store.Q().SessionsToRemind(ctx, store.Stamp(now.Add(remindAhead)))
	if err != nil {
		return err
	}
	for _, session := range due {
		a, err := s.Store.Q().GetAcademy(ctx, session.AcademyID)
		if err != nil {
			return err
		}
		starts, err := store.ParseStamp(session.StartsAt)
		if err != nil {
			return err
		}
		if notify.ReminderAt(starts, a.Timezone).After(now) {
			continue
		}
		if err := s.Store.Tx(ctx, func(q *db.Queries) error {
			if err := q.MarkSessionReminded(ctx, db.MarkSessionRemindedParams{RemindedAt: store.Stamp(now), ID: session.ID, AcademyID: a.ID}); err != nil {
				return err
			}
			if !starts.After(now) {
				s.Log.Info("late reminder dropped", "session", session.ID)
				return nil
			}
			return s.tell(ctx, q, a, session.BatchID, notify.Message{
				Kind:   notify.Reminder,
				Title:  session.Title,
				Body:   When(session.StartsAt, a.Timezone),
				Dedupe: "reminder/" + session.ID + "/" + session.StartsAt,
			})
		}); err != nil {
			return err
		}
	}
	return nil
}
