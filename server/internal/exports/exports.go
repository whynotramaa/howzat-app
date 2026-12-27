package exports

import (
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/fees"
	"github.com/whynotramaa/howzat-app/server/internal/lineup"
	"github.com/whynotramaa/howzat-app/server/internal/money"
	"github.com/whynotramaa/howzat-app/server/internal/sheet"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const usualDays = 365

type Service struct {
	app.Deps
	kinds map[string]func(*web.Context) (sheet.Table, error)
}

func Register(r *web.Router, d app.Deps) {
	s := &Service{Deps: d}
	s.kinds = map[string]func(*web.Context) (sheet.Table, error){"students": s.students, "attendance": s.attendance, "fees": s.fees, "stats": s.stats}
	r.Academy("POST /exports/{kind}", web.Head, s.export)
}

func (s *Service) export(c *web.Context) (any, error) {
	build := s.kinds[c.Path("kind")]
	if build == nil {
		return nil, web.NotFound()
	}
	table, err := build(c)
	if err != nil {
		return nil, err
	}
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		return audit.Log(c, q, audit.Entry{
			Academy: c.Academy.ID,
			Actor:   c.Viewer.PersonID,
			Action:  "export." + c.Path("kind"),
			Subject: c.Academy.ID,
			Detail:  map[string]any{"rows": len(table.Rows)},
			At:      c.Now,
		})
	}); err != nil {
		return nil, err
	}
	return sheet.File(c.Path("kind")+"-"+c.Now.Format(time.DateOnly)+".xlsx", table)
}

func (s *Service) students(c *web.Context) (sheet.Table, error) {
	rows, err := s.Store.Q().ExportStudents(c, db.ExportStudentsParams{Sport: c.Academy.Sport, AcademyID: c.Academy.ID})
	out := sheet.Table{Name: "Students", Head: []string{"Name", "Date of birth", "Role", "Batches", "Status", "Joined", "Guardian", "Guardian email"}}
	for _, r := range rows {
		out.Rows = append(out.Rows, []any{
			r.Name,
			r.BirthDate,
			lineup.RoleLabels[r.Role],
			r.Batches,
			r.Status,
			r.JoinedAt[:len(time.DateOnly)],
			r.GuardianName,
			r.GuardianEmail,
		})
	}
	return out, err
}

func zone(c *web.Context) *time.Location {
	if loc, err := time.LoadLocation(c.Academy.Timezone); err == nil {
		return loc
	}
	return time.UTC
}

func (s *Service) period(c *web.Context) (from, until time.Time) {
	loc := zone(c)
	until = c.Now.AddDate(0, 0, 1)
	if t, err := time.ParseInLocation(time.DateOnly, c.Query("to"), loc); err == nil {
		until = t.AddDate(0, 0, 1)
	}
	from = until.AddDate(0, 0, -usualDays)
	if t, err := time.ParseInLocation(time.DateOnly, c.Query("from"), loc); err == nil {
		from = t
	}
	return from, until
}

func (s *Service) attendance(c *web.Context) (sheet.Table, error) {
	from, until := s.period(c)
	rows, err := s.Store.Q().ExportAttendance(c, db.ExportAttendanceParams{AcademyID: c.Academy.ID, StartsAt: store.Stamp(from), StartsAt_2: store.Stamp(until)})
	out := sheet.Table{Name: "Attendance", Head: []string{"Date", "Time", "Session", "Batch", "Student", "Status"}}
	loc := zone(c)
	for _, r := range rows {
		at, err := store.ParseStamp(r.StartsAt)
		if err != nil {
			return out, err
		}
		at = at.In(loc)
		out.Rows = append(out.Rows, []any{at.Format(time.DateOnly), at.Format("15:04"), r.Title, r.Batch, r.Name, r.Status})
	}
	return out, err
}

func (s *Service) fees(c *web.Context) (sheet.Table, error) {
	from, until := s.period(c)
	items, err := fees.Items(c, s.Store.Q(), c.Academy, c.Now, "", from.Format(time.DateOnly), until.AddDate(0, 1, 0).Format(time.DateOnly))
	out := sheet.Table{Name: "Fees", Head: []string{"Student", "Plan", "For", "Due on", "Currency", "Amount", "Paid", "Waived", "Left", "Status"}}
	labels := map[string]string{fees.Paid: "Paid", fees.PartPaid: "Part paid", fees.Due: "Due", fees.Overdue: "Overdue", fees.Waived: "Waived"}
	for _, i := range items {
		cell := func(v int) any { return money.Number(v, i.Currency) }
		out.Rows = append(out.Rows, []any{i.Name, i.Plan, i.Label, i.DueOn, i.Currency, cell(i.Amount), cell(i.Paid), cell(i.Waived), cell(i.Left), labels[i.Status]})
	}
	return out, err
}

func (s *Service) stats(c *web.Context) (sheet.Table, error) {
	sport := engine.SportID(c.Academy.Sport)
	out := sheet.Table{Name: "Stats", Head: []string{"Student"}}
	for _, stat := range engine.Derive(sport, nil) {
		out.Head = append(out.Head, stat.Label)
	}
	rows, err := s.Store.Q().ExportTotals(c, db.ExportTotalsParams{Sport: c.Academy.Sport, Scope: "academy:" + c.Academy.ID + "/career"})
	if err != nil {
		return out, err
	}
	for _, r := range rows {
		var counts map[string]int
		if err := r.Counts.Into(&counts); err != nil {
			return out, err
		}
		row := []any{r.Name}
		for _, stat := range engine.Derive(sport, counts) {
			if stat.Value == nil {
				row = append(row, "")
			} else {
				row = append(row, *stat.Value)
			}
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}
