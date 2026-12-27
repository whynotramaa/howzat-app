package academy

import (
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const liveWindow = 12 * time.Hour

type AnnouncementInput struct {
	Title   string   `json:"title"`
	Body    string   `json:"body"`
	Batches []string `json:"batches"`
}

func (s *Service) announcements(c *web.Context) (any, error) {
	everything := int64(0)
	if c.Roles.Head {
		everything = 1
	}
	return s.Store.Q().ListAnnouncements(c, db.ListAnnouncementsParams{AcademyID: c.Academy.ID, Everything: everything, PersonID: c.Viewer.PersonID})
}

func (s *Service) seeAnnouncements(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		return q.SeeAnnouncements(c, db.SeeAnnouncementsParams{Now: store.Stamp(c.Now), PersonID: c.Viewer.PersonID, AcademyID: c.Academy.ID})
	})
}

func (s *Service) announce(c *web.Context) (any, error) {
	var in AnnouncementInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	in.Title, in.Body = strings.TrimSpace(in.Title), strings.TrimSpace(in.Body)
	if in.Title == "" || len(in.Title) > 120 || len(in.Body) > 4000 {
		return nil, web.Invalid("bad_announcement", "Add a short title and message.")
	}
	id := uuid.NewV7().String()
	err := s.Store.Tx(c, func(q *db.Queries) error {
		to, err := s.audience(c, q, in.Batches)
		if err != nil {
			return err
		}
		if len(to) == 0 {
			return web.Invalid("no_audience", "There is nobody in those batches yet.")
		}
		if in.Batches == nil {
			in.Batches = []string{}
		}
		if err := q.InsertAnnouncement(c, db.InsertAnnouncementParams{
			ID:        id,
			AcademyID: c.Academy.ID,
			Title:     in.Title,
			Body:      in.Body,
			BatchIds:  raw.Of(in.Batches),
			CreatedBy: c.Viewer.PersonID,
			CreatedAt: store.Stamp(c.Now),
		}); err != nil {
			return err
		}
		for _, person := range to {
			if err := q.AddAnnouncementRecipient(c, db.AddAnnouncementRecipientParams{AnnouncementID: id, PersonID: person}); err != nil {
				return err
			}
		}
		return s.Notify.Send(c, q, notify.Message{
			Academy: c.Academy,
			People:  to,
			Kind:    notify.Announcement,
			Title:   in.Title,
			Body:    c.Academy.Name,
			Link:    "/announcements",
			Dedupe:  "announcement/" + id,
		})
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.announcements(c)
}

func (s *Service) audience(c *web.Context, q *db.Queries, batches []string) ([]string, error) {
	if len(batches) == 0 {
		if !c.Roles.Head {
			return nil, web.Invalid("choose_batch", "Choose at least one of your batches.")
		}
		players, err := q.PeopleWithRole(c, db.PeopleWithRoleParams{AcademyID: c.Academy.ID, Role: string(web.Player)})
		if err != nil {
			return nil, err
		}
		coaches, err := q.PeopleWithRole(c, db.PeopleWithRoleParams{AcademyID: c.Academy.ID, Role: string(web.Coach)})
		return unique(append(players, coaches...)), err
	}
	mine, err := access.Batches(c, q)
	if err != nil {
		return nil, err
	}
	var to []string
	for _, b := range batches {
		if !mine[b] {
			return nil, web.Forbidden()
		}
		members, err := q.BatchMembers(c, db.BatchMembersParams{AcademyID: c.Academy.ID, BatchID: b})
		if err != nil {
			return nil, err
		}
		for _, m := range members {
			to = append(to, m.ID)
		}
	}
	return unique(to), nil
}

func unique(ids []string) []string {
	seen := map[string]bool{}
	out := ids[:0]
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (s *Service) overview(c *web.Context) (any, error) {
	q := s.Store.Q()
	students, err := q.CountActiveStudents(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	out := Overview{Students: int(students)}
	month := monthStart(c)
	if out.Attendance, err = s.attendance(c, q, month, store.Stamp(c.Now)); err != nil {
		return nil, err
	}
	if out.AttendancePrev, err = s.attendance(c, q, previousMonth(c), month); err != nil {
		return nil, err
	}
	joins, err := q.CountPendingJoins(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	held, err := q.CountHeldEmails(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	out.Joins, out.HeldEmails = int(joins), int(held)
	today := c.Now.UTC().Format(store.Day)
	owed, err := q.Outstanding(c, db.OutstandingParams{Today: today, AcademyID: c.Academy.ID})
	if err != nil {
		return nil, err
	}
	out.Outstanding, out.OverdueCount = int(owed.Amount), int(owed.Overdue)
	upcoming, err := q.UpcomingMatches(c, db.UpcomingMatchesParams{AcademyID: &c.Academy.ID, StartsAt: store.Stamp(c.Now.Add(-liveWindow))})
	if err != nil {
		return nil, err
	}
	out.Upcoming = int(upcoming)
	out.Coaches, err = s.listCoaches(c)
	return out, err
}

func (s *Service) attendance(c *web.Context, q *db.Queries, since, until string) (*int, error) {
	r, err := q.AttendanceBetween(c, db.AttendanceBetweenParams{AcademyID: c.Academy.ID, Since: since, Until: until})
	if err != nil || r.Total == 0 {
		return nil, err
	}
	pct := int(100 * int64(r.Attended) / r.Total)
	return &pct, nil
}
