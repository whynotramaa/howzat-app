package fees

import (
	"context"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/money"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const (
	aheadDays  = 31
	warnBefore = 3
	chaseAfter = 7
	chaseUntil = 14
	once       = "once"
)

func stepOf(cycle string) int {
	switch cycle {
	case "monthly":
		return 1
	case "quarterly":
		return 3
	case "yearly":
		return 12
	case once:
		return 0
	}
	return -1
}

type installment struct {
	period string
	label  string
	dueOn  string
}

func installments(cycle string, dueDay int, startsOn, since, until time.Time) []installment {
	from := startsOn
	if since.After(from) {
		from = since
	}
	step := stepOf(cycle)
	due := time.Date(startsOn.Year(), startsOn.Month(), dueDay, 0, 0, 0, 0, time.UTC)
	var out []installment
	for !due.After(until) {
		if due.Before(from) {
			due = due.AddDate(0, max(step, 1), 0)
			continue
		}
		if step == 0 {
			return []installment{{once, "One-time fee", due.Format(time.DateOnly)}}
		}
		label := due.Format("January 2006")
		if step > 1 {
			label += " to " + due.AddDate(0, step-1, 0).Format("January 2006")
		}
		out = append(out, installment{due.Format("2006-01"), label, due.Format(time.DateOnly)})
		due = due.AddDate(0, step, 0)
	}
	return out
}

func (s *Service) routine(ctx context.Context) error {
	all, err := s.Store.Q().ActiveAcademies(ctx)
	if err != nil {
		return err
	}
	for _, a := range all {
		if err := s.Store.Tx(ctx, func(q *db.Queries) error {
			if err := Settle(ctx, q, a, s.Now()); err != nil {
				return err
			}
			return s.chase(ctx, q, a)
		}); err != nil {
			return err
		}
	}
	return nil
}

func Settle(ctx context.Context, q *db.Queries, a db.Academy, at time.Time) error {
	if err := q.DropStaleDues(ctx, db.DropStaleDuesParams{AcademyID: a.ID, Today: today(a, at)}); err != nil {
		return err
	}
	targets, err := q.FeeTargets(ctx, a.ID)
	if err != nil {
		return err
	}
	now, err := time.Parse(time.DateOnly, today(a, at))
	if err != nil {
		return err
	}
	for _, t := range targets {
		starts, err := time.Parse(time.DateOnly, t.StartsOn)
		if err != nil {
			return err
		}
		joined, err := time.Parse(time.DateOnly, t.Since[:len(time.DateOnly)])
		if err != nil {
			return err
		}
		for _, i := range installments(t.Cycle, t.DueDay, starts, joined, now.AddDate(0, 0, aheadDays)) {
			if err := q.InsertFeeDue(ctx, db.InsertFeeDueParams{
				ID:        uuid.NewV7().String(),
				AcademyID: a.ID,
				PlanID:    t.PlanID,
				PersonID:  t.PersonID,
				Period:    i.period,
				Label:     i.label,
				Amount:    t.Amount,
				Currency:  t.Currency,
				DueOn:     i.dueOn,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) chase(ctx context.Context, q *db.Queries, a db.Academy) error {
	if !a.FeeReminders {
		return nil
	}
	now, err := time.Parse(time.DateOnly, today(a, s.Now()))
	if err != nil {
		return err
	}
	day := func(offset int) string { return now.AddDate(0, 0, offset).Format(time.DateOnly) }
	items, err := Items(ctx, q, a, s.Now(), "", day(-chaseUntil), day(warnBefore))
	if err != nil {
		return err
	}
	for _, i := range items {
		if i.Left <= 0 {
			continue
		}
		due, err := time.Parse(time.DateOnly, i.DueOn)
		if err != nil {
			return err
		}
		stage, title := "before", "Fee due on "+due.Format("2 January")
		switch {
		case i.DueOn <= day(-chaseAfter):
			stage, title = "late", "Fee overdue since "+due.Format("2 January")
		case i.DueOn <= day(0):
			stage = "due"
		}
		if err := s.Notify.Send(ctx, q, notify.Message{
			Academy: a,
			People:  []string{i.PersonID},
			Kind:    notify.Fee,
			Title:   title,
			Body:    i.Plan + ", " + money.Text(i.Left, i.Currency),
			Link:    "/fees/" + i.ID,
			Dedupe:  "fee/" + i.ID + "/" + stage,
		}); err != nil {
			return err
		}
	}
	return nil
}
