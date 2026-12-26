package progress

import (
	"context"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type Accounts interface {
	Email(ctx context.Context, userID string) (string, error)
}

type Service struct {
	app.Deps
	accounts Accounts
}

func Register(r *web.Router, d app.Deps, accounts Accounts) *Service {
	s := &Service{d, accounts}
	r.Handle("GET /me/goals", web.Ready, s.myGoals)
	r.Academy("GET /people/{person}/goals", web.Player, s.goals)
	r.Academy("POST /people/{person}/goals", web.Coach, s.addGoal)
	r.Academy("PUT /goals/{goal}", web.Coach, s.setGoal)
	r.Academy("DELETE /goals/{goal}", web.Coach, s.removeGoal)

	r.Academy("GET /alerts", web.Coach, s.alerts)
	r.Academy("POST /alerts/{alert}/dismiss", web.Coach, s.dismiss)

	r.Academy("POST /selections/suggest", web.Coach, s.suggest)
	r.Academy("GET /selections", web.Player, s.selections)
	r.Academy("POST /selections", web.Coach, s.addSelection)
	r.Academy("PUT /selections/{selection}", web.Coach, s.saveSelection)
	r.Academy("DELETE /selections/{selection}", web.Coach, s.removeSelection)
	r.Academy("POST /selections/{selection}/publish", web.Coach, s.publishSelection)

	r.Handle("GET /me/reports", web.Ready, s.myReports)
	r.Handle("GET /me/reports/{report}", web.Ready, s.myReport)
	r.Handle("GET /me/reports/{report}/pdf", web.Ready, s.myReportPDF)
	r.Academy("GET /reports", web.Coach, s.reports)
	r.Academy("POST /reports", web.Coach, s.addReports)
	r.Academy("GET /reports/{report}", web.Coach, s.report)
	r.Academy("PUT /reports/{report}", web.Coach, s.saveReport)
	r.Academy("DELETE /reports/{report}", web.Coach, s.removeReport)
	r.Academy("POST /reports/{report}/publish", web.Coach, s.publishReport)
	r.Academy("GET /reports/{report}/pdf", web.Coach, s.reportPDF)

	d.Jobs.On(reportEmailJob, 3, s.emailReport, nil)
	d.Jobs.On(schedule.AttendanceJob, 3, s.afterAttendance, nil)
	d.Jobs.Every("alerts", time.Hour, s.refreshAll)
	return s
}

func (s *Service) Rebuilt(ctx context.Context, q *db.Queries, rebuilt []db.Match) error {
	done := map[string]bool{"": true}
	for _, m := range rebuilt {
		id := matches.AcademyOf(m)
		if done[id] {
			continue
		}
		done[id] = true
		a, err := q.GetAcademy(ctx, id)
		if err != nil {
			return err
		}
		if err := s.refresh(ctx, q, a); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) afterAttendance(ctx context.Context, payload raw.JSON) error {
	var job struct {
		Academy string `json:"academy"`
	}
	if err := payload.Into(&job); err != nil {
		return err
	}
	return s.Store.Tx(ctx, func(q *db.Queries) error {
		a, err := q.GetAcademy(ctx, job.Academy)
		if err != nil {
			return err
		}
		return s.refresh(ctx, q, a)
	})
}

func zone(a db.Academy) *time.Location {
	loc, err := time.LoadLocation(a.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}

func dayStart(day string, a db.Academy) (time.Time, error) {
	return time.ParseInLocation(time.DateOnly, day, zone(a))
}

func stampDay(day string, a db.Academy, plus int) (string, error) {
	at, err := dayStart(day, a)
	return store.Stamp(at.AddDate(0, 0, plus)), err
}
