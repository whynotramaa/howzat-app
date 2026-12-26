package fees

import (
	"context"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	Paid     = "paid"
	PartPaid = "part_paid"
	Due      = "due"
	Overdue  = "overdue"
	Waived   = "waived"

	Payment  = "payment"
	Waiver   = "waiver"
	reversal = "reversal"

	mostAmount = 100_000_000_000
	firstDay   = "0000-01-01"
	lastDay    = "9999-12-31"
)

type Service struct {
	app.Deps
}

type PlanInput struct {
	Name   string `json:"name"`
	Amount int    `json:"amount"`
	Cycle  string `json:"cycle"`
	DueDay int    `json:"due_day"`
}

type AssignInput struct {
	BatchID  string `json:"batch_id"`
	PersonID string `json:"person_id"`
	StartsOn string `json:"starts_on"`
}

type Plan struct {
	db.FeePlan  `tstype:",extends"`
	Assignments []db.FeeAssignment `json:"assignments"`
}

type Item struct {
	ID        string `json:"id"`
	AcademyID string `json:"academy_id"`
	Academy   string `json:"academy"`
	PersonID  string `json:"person_id"`
	Name      string `json:"name"`
	Plan      string `json:"plan"`
	Label     string `json:"label"`
	Currency  string `json:"currency"`
	Amount    int    `json:"amount"`
	Paid      int    `json:"paid"`
	Waived    int    `json:"waived"`
	Left      int    `json:"left"`
	DueOn     string `json:"due_on"`
	Status    string `json:"status"`
}

type ItemView struct {
	Item    Item                `json:"item"`
	Entries []db.ListEntriesRow `json:"entries"`
}

type EntryInput struct {
	Kind      string `json:"kind" tstype:"'payment' | 'waiver'"`
	Amount    int    `json:"amount"`
	PaidOn    string `json:"paid_on"`
	Method    string `json:"method"`
	Reference string `json:"reference"`
}

func Register(r *web.Router, d app.Deps) *Service {
	s := &Service{d}
	r.Handle("GET /me/fees", web.Ready, s.mine)
	r.Handle("GET /me/fees/{due}", web.Ready, s.myItem)
	r.Handle("GET /receipts/{receipt}", web.Ready, s.receipt)
	r.Academy("GET /fee-plans", web.Head, s.plans)
	r.Academy("POST /fee-plans", web.Head, s.addPlan)
	r.Academy("DELETE /fee-plans/{plan}", web.Head, s.archivePlan)
	r.Academy("POST /fee-plans/{plan}/assignments", web.Head, s.assign)
	r.Academy("DELETE /fee-assignments/{assignment}", web.Head, s.unassign)
	r.Academy("GET /fees", web.Head, s.list)
	r.Academy("GET /fees/{due}", web.Head, s.item)
	r.Academy("POST /fees/{due}/entries", web.Head, s.addEntry)
	r.Academy("POST /fee-entries/{entry}/reverse", web.Head, s.reverse)
	d.Jobs.Every("fees", 3*time.Hour, s.routine)
	return s
}

func today(a db.Academy, now time.Time) string {
	if loc, err := time.LoadLocation(a.Timezone); err == nil {
		now = now.In(loc)
	}
	return now.Format(time.DateOnly)
}

func itemOf(r db.ListDuesRow, today string) Item {
	out := Item{ID: r.ID, AcademyID: r.AcademyID, Academy: r.Academy, PersonID: r.PersonID, Name: r.Name, Plan: r.Plan, Label: r.Label, Currency: r.Currency, Amount: r.Amount, Paid: int(r.Paid), Waived: int(r.Waived), DueOn: r.DueOn}
	out.Left = out.Amount - out.Paid - out.Waived
	out.Status = status(out, today)
	return out
}

func status(i Item, today string) string {
	switch {
	case i.Left <= 0 && i.Paid == 0:
		return Waived
	case i.Left <= 0:
		return Paid
	case i.DueOn < today:
		return Overdue
	case i.Paid > 0:
		return PartPaid
	}
	return Due
}

func Items(ctx context.Context, q *db.Queries, a db.Academy, now time.Time, person, since, until string) ([]Item, error) {
	rows, err := q.ListDues(ctx, db.ListDuesParams{AcademyID: a.ID, PersonID: person, Since: since, Until: until})
	out := make([]Item, len(rows))
	for i, r := range rows {
		out[i] = itemOf(r, today(a, now))
	}
	return out, err
}

func (s *Service) mine(c *web.Context) (any, error) {
	rows, err := s.Store.Q().ListDues(c, db.ListDuesParams{PersonID: c.Viewer.PersonID, Since: firstDay, Until: lastDay})
	out := make([]Item, len(rows))
	for i, r := range rows {
		out[i] = itemOf(r, c.Now.Format(time.DateOnly))
	}
	return out, err
}

func (s *Service) list(c *web.Context) (any, error) {
	since, until := firstDay, lastDay
	if month, err := time.Parse("2006-01", c.Query("month")); err == nil {
		since, until = month.Format(time.DateOnly), month.AddDate(0, 1, -1).Format(time.DateOnly)
	}
	all, err := Items(c, s.Store.Q(), c.Academy, c.Now, c.Query("person"), since, until)
	if want := c.Query("status"); want != "" {
		all = slices.DeleteFunc(all, func(i Item) bool { return i.Status != want })
	}
	return all, err
}

func (s *Service) one(ctx context.Context, q *db.Queries, academy, person, id string, now time.Time) (ItemView, error) {
	var out ItemView
	rows, err := q.ListDues(ctx, db.ListDuesParams{ID: id, AcademyID: academy, PersonID: person, Since: firstDay, Until: lastDay})
	if err != nil {
		return out, err
	}
	if len(rows) == 0 {
		return out, web.NotFound()
	}
	a, err := q.GetAcademy(ctx, rows[0].AcademyID)
	if err != nil {
		return out, err
	}
	out.Item = itemOf(rows[0], today(a, now))
	out.Entries, err = q.ListEntries(ctx, db.ListEntriesParams{DueID: id, AcademyID: a.ID})
	return out, err
}

func (s *Service) myItem(c *web.Context) (any, error) {
	return s.one(c, s.Store.Q(), "", c.Viewer.PersonID, c.Path("due"), c.Now)
}

func (s *Service) item(c *web.Context) (any, error) {
	return s.one(c, s.Store.Q(), c.Academy.ID, "", c.Path("due"), c.Now)
}

func (s *Service) plans(c *web.Context) (any, error) {
	return s.planList(c, s.Store.Q())
}

func (s *Service) planList(c *web.Context, q *db.Queries) ([]Plan, error) {
	rows, err := q.ListFeePlans(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	given, err := q.ListFeeAssignments(c, c.Academy.ID)
	out := []Plan{}
	for _, r := range rows {
		p := Plan{FeePlan: r, Assignments: []db.FeeAssignment{}}
		for _, g := range given {
			if g.PlanID == r.ID {
				p.Assignments = append(p.Assignments, g)
			}
		}
		out = append(out, p)
	}
	return out, err
}

func (s *Service) record(c *web.Context, q *db.Queries, action, subject string, detail map[string]any) error {
	return audit.Log(c, q, audit.Entry{Academy: c.Academy.ID, Actor: c.Viewer.PersonID, Action: action, Subject: subject, Detail: detail, At: c.Now})
}

func (s *Service) addPlan(c *web.Context) (any, error) {
	var in PlanInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	in.Name = strings.TrimSpace(in.Name)
	switch {
	case in.Name == "" || len(in.Name) > 60:
		return nil, web.Invalid("bad_name", "Give the plan a short name.")
	case in.Amount < 1 || in.Amount > mostAmount:
		return nil, web.Invalid("bad_amount", "Enter an amount above 0.")
	case stepOf(in.Cycle) < 0:
		return nil, web.Invalid("bad_cycle", "Choose monthly, quarterly, yearly or once.")
	case in.DueDay < 1 || in.DueDay > 28:
		return nil, web.Invalid("bad_day", "Choose a due day from 1 to 28.")
	}
	return s.change(c, func(q *db.Queries) error {
		id := uuid.NewV7().String()
		if err := q.InsertFeePlan(c, db.InsertFeePlanParams{ID: id, AcademyID: c.Academy.ID, Name: in.Name, Amount: in.Amount, Currency: c.Academy.Currency, Cycle: in.Cycle, DueDay: in.DueDay, CreatedAt: store.Stamp(c.Now)}); err != nil {
			return err
		}
		return s.record(c, q, "fee.plan_added", id, map[string]any{"name": in.Name, "amount": in.Amount, "cycle": in.Cycle})
	})
}

func (s *Service) change(c *web.Context, fn func(q *db.Queries) error) (plans []Plan, err error) {
	err = s.Store.Tx(c, func(q *db.Queries) error {
		if err := fn(q); err != nil {
			return err
		}
		plans, err = s.planList(c, q)
		return err
	})
	return plans, err
}

func (s *Service) archivePlan(c *web.Context) (any, error) {
	return s.change(c, func(q *db.Queries) error {
		p, err := q.GetFeePlan(c, db.GetFeePlanParams{ID: c.Path("plan"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		if err := q.ArchiveFeePlan(c, db.ArchiveFeePlanParams{ArchivedAt: store.Stamp(c.Now), ID: p.ID, AcademyID: p.AcademyID}); err != nil {
			return err
		}
		if err := q.EndPlanAssignments(c, db.EndPlanAssignmentsParams{EndsOn: today(c.Academy, c.Now), PlanID: p.ID, AcademyID: p.AcademyID}); err != nil {
			return err
		}
		if err := s.dropFuture(c, q, p.ID); err != nil {
			return err
		}
		return s.record(c, q, "fee.plan_archived", p.ID, map[string]any{"name": p.Name})
	})
}

func (s *Service) dropFuture(c *web.Context, q *db.Queries, plan string) error {
	return q.DropFutureDues(c, db.DropFutureDuesParams{PlanID: plan, AcademyID: c.Academy.ID, Today: today(c.Academy, c.Now)})
}

func (s *Service) assign(c *web.Context) (any, error) {
	var in AssignInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if _, err := time.Parse(time.DateOnly, in.StartsOn); err != nil {
		return nil, web.Invalid("bad_date", "Choose when this fee starts.")
	}
	if (in.BatchID == "") == (in.PersonID == "") {
		return nil, web.Invalid("no_one", "Choose a batch or a student.")
	}
	return s.change(c, func(q *db.Queries) error {
		p, err := q.GetFeePlan(c, db.GetFeePlanParams{ID: c.Path("plan"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		if p.ArchivedAt != "" {
			return web.NotFound()
		}
		if in.BatchID != "" {
			err = access.Batch(c, q, in.BatchID)
		} else {
			err = access.Student(c, q, in.PersonID)
		}
		if err != nil {
			return err
		}
		if err := q.AssignFee(c, db.AssignFeeParams{ID: uuid.NewV7().String(), AcademyID: c.Academy.ID, PlanID: p.ID, BatchID: in.BatchID, PersonID: in.PersonID, StartsOn: in.StartsOn}); err != nil {
			return err
		}
		if err := s.record(c, q, "fee.assigned", p.ID, map[string]any{"batch": in.BatchID, "person": in.PersonID, "starts_on": in.StartsOn}); err != nil {
			return err
		}
		return Raise(c, q, c.Academy, c.Now)
	})
}

func (s *Service) unassign(c *web.Context) (any, error) {
	return s.change(c, func(q *db.Queries) error {
		given, err := q.ListFeeAssignments(c, c.Academy.ID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(given, func(g db.FeeAssignment) bool { return g.ID == c.Path("assignment") })
		if i < 0 {
			return web.NotFound()
		}
		if _, err := q.EndFeeAssignment(c, db.EndFeeAssignmentParams{EndsOn: today(c.Academy, c.Now), ID: given[i].ID, AcademyID: c.Academy.ID}); err != nil {
			return err
		}
		if err := s.dropFuture(c, q, given[i].PlanID); err != nil {
			return err
		}
		return s.record(c, q, "fee.unassigned", given[i].PlanID, map[string]any{"batch": given[i].BatchID, "person": given[i].PersonID})
	})
}
