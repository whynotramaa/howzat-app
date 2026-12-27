package notify

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/jobs"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type Kind string

const (
	Reminder     Kind = "reminder"
	Change       Kind = "change"
	Note         Kind = "note"
	Join         Kind = "join"
	Report       Kind = "report"
	Fee          Kind = "fee"
	Result       Kind = "result"
	Announcement Kind = "announcement"
)

const (
	combineFor = 10 * time.Minute
	quietFrom  = 21
	quietUntil = 7
	pushTries  = 5
)

func Kinds() []Kind { return []Kind{Reminder, Change, Note, Join, Report, Fee, Result, Announcement} }

type Message struct {
	Academy db.Academy
	People  []string
	Kind    Kind
	Title   string
	Body    string
	Link    string
	Dedupe  string
	Urgent  bool
	Combine func(count int) string
}

type Service struct {
	store *store.Store
	jobs  *jobs.Runner
	push  *Pusher
	mail  *Mailer
	log   *slog.Logger
	now   func() time.Time
}

type pushJob struct {
	Notification string `json:"notification"`
}

func New(s *store.Store, r *jobs.Runner, push *Pusher, mail *Mailer, log *slog.Logger, now func() time.Time) *Service {
	n := &Service{store: s, jobs: r, push: push, mail: mail, log: log, now: now}
	r.On("push", pushTries, n.deliver, nil)
	r.On("email", 1, func(ctx context.Context, _ raw.JSON) error { return n.sendEmails(ctx) }, nil)
	r.Every("email", time.Minute, n.sendEmails)
	return n
}

func (n *Service) Send(ctx context.Context, q *db.Queries, m Message) error {
	if m.Academy.IsDemo {
		return n.insertOnly(ctx, q, m)
	}
	for _, person := range m.People {
		id, fresh, err := n.insert(ctx, q, m, person)
		if err != nil {
			return err
		}
		if !fresh || n.push == nil {
			continue
		}
		muted, err := q.ListMuted(ctx, person)
		if err != nil {
			return err
		}
		if slices.Contains(muted, string(m.Kind)) && !m.Urgent {
			continue
		}
		due := n.now()
		if !m.Urgent && m.Kind != Reminder {
			due = afterQuietHours(due, m.Academy.Timezone)
		}
		if err := n.jobs.Add(ctx, q, "push", id, pushJob{id}, due); err != nil {
			return err
		}
	}
	return nil
}

func (n *Service) insertOnly(ctx context.Context, q *db.Queries, m Message) error {
	for _, person := range m.People {
		if _, _, err := n.insert(ctx, q, m, person); err != nil {
			return err
		}
	}
	return nil
}

func (n *Service) insert(ctx context.Context, q *db.Queries, m Message, person string) (string, bool, error) {
	if m.Combine != nil {
		recent, err := q.RecentNotification(ctx, db.RecentNotificationParams{
			PersonID:  person,
			Kind:      string(m.Kind),
			CreatedAt: store.Stamp(n.now().Add(-combineFor)),
		})
		if err == nil {
			count := 1
			_, _ = fmt.Sscanf(recent.Title, "%d", &count)
			return recent.ID, false, q.RewordNotification(ctx, db.RewordNotificationParams{Title: m.Combine(count + 1), Body: "", Link: m.Link, ID: recent.ID})
		}
		if !store.Missing(err) {
			return "", false, err
		}
	}
	id := uuid.NewV7().String()
	rows, err := q.InsertNotification(ctx, db.InsertNotificationParams{
		ID: id, PersonID: person, AcademyID: m.Academy.ID, Kind: string(m.Kind), Title: m.Title, Body: m.Body,
		Link: m.Link, Dedupe: m.Dedupe, CreatedAt: store.Stamp(n.now()),
	})
	return id, rows == 1, err
}

func (n *Service) deliver(ctx context.Context, payload raw.JSON) error {
	var job pushJob
	if err := payload.Into(&job); err != nil {
		return err
	}
	q := n.store.Q()
	note, err := q.GetNotification(ctx, job.Notification)
	if err != nil {
		return err
	}
	if note.ReadAt != "" {
		return nil
	}
	person, err := q.GetPerson(ctx, note.PersonID)
	if err != nil {
		return err
	}
	if Kind(note.Kind) == Note && people.Minor(person.BirthDate, n.now()) {
		note.Title, note.Body = "New coach note", ""
	}
	subs, err := q.ListPushSubscriptions(ctx, note.PersonID)
	if err != nil {
		return err
	}
	var failed error
	for _, s := range subs {
		gone, err := n.push.Send(ctx, s, raw.Of(map[string]string{"id": note.ID, "title": note.Title, "body": note.Body, "link": note.Link}))
		if gone {
			if err := n.store.Tx(ctx, func(q *db.Queries) error { return q.DeletePushSubscription(ctx, s.Endpoint) }); err != nil {
				return err
			}
			continue
		}
		if err != nil {
			failed = err
		}
	}
	return failed
}

func afterQuietHours(at time.Time, zone string) time.Time {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return at
	}
	local := at.In(loc)
	if local.Hour() >= quietUntil && local.Hour() < quietFrom {
		return at
	}
	morning := time.Date(local.Year(), local.Month(), local.Day(), quietUntil, 0, 0, 0, loc)
	if local.Hour() >= quietFrom {
		morning = morning.AddDate(0, 0, 1)
	}
	return morning
}

func ReminderAt(start time.Time, zone string) time.Time {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return start.Add(-2 * time.Hour)
	}
	local := start.In(loc)
	if local.Hour() < 8 {
		return time.Date(local.Year(), local.Month(), local.Day()-1, 19, 0, 0, 0, loc)
	}
	remind := local.Add(-2 * time.Hour)
	if remind.Hour() < quietUntil {
		return time.Date(local.Year(), local.Month(), local.Day(), quietUntil, 0, 0, 0, loc)
	}
	return remind
}
