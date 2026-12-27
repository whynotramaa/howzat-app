package schedule

import (
	"slices"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	AttendanceJob = "attendance.saved"

	coachEditFor = 7 * 24 * time.Hour
	openEarly    = 2 * time.Hour
)

type Mark struct {
	PersonID string `json:"person_id"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	Answer   string `json:"answer"`
}

type RegisterView struct {
	Session  db.Session `json:"session"`
	Taken    bool       `json:"taken"`
	Editable bool       `json:"editable"`
	Marks    []Mark     `json:"marks"`
}

type RegisterInput struct {
	Marks map[string]string `json:"marks"`
}

type Answer struct {
	Answer string `json:"answer"`
}

type AttendanceView struct {
	Percent  *int                 `json:"percent"`
	Attended int                  `json:"attended"`
	Total    int                  `json:"total"`
	Days     []db.AttendanceOfRow `json:"days"`
}

func (s *Service) register(c *web.Context) (any, error) {
	session, err := s.mySession(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	return s.registerView(c, session)
}

func (s *Service) registerView(c *web.Context, session db.Session) (RegisterView, error) {
	q := s.Store.Q()
	out := RegisterView{Session: session, Taken: session.AttendanceAt != "", Editable: editable(c, session) == nil, Marks: []Mark{}}
	members, err := q.BatchMembers(c, db.BatchMembersParams{AcademyID: c.Academy.ID, BatchID: session.BatchID})
	if err != nil {
		return out, err
	}
	saved, err := q.ListAttendance(c, db.ListAttendanceParams{SessionID: session.ID, AcademyID: c.Academy.ID})
	if err != nil {
		return out, err
	}
	answers, err := q.ListAvailability(c, session.ID)
	if err != nil {
		return out, err
	}
	for _, m := range members {
		mark := Mark{PersonID: m.ID, Name: m.Name, Status: "present"}
		if i := slices.IndexFunc(saved, func(a db.Attendance) bool { return a.PersonID == m.ID }); i >= 0 {
			mark.Status = saved[i].Status
		}
		if i := slices.IndexFunc(answers, func(a db.Availability) bool { return a.PersonID == m.ID }); i >= 0 {
			mark.Answer = answers[i].Answer
		}
		out.Marks = append(out.Marks, mark)
	}
	return out, nil
}

func editable(c *web.Context, session db.Session) error {
	starts, err := store.ParseStamp(session.StartsAt)
	switch {
	case err != nil:
		return err
	case session.Status == "cancelled":
		return web.Conflict("cancelled", "This session was cancelled.")
	case c.Now.Before(starts.Add(-openEarly)):
		return web.Conflict("too_early", "Attendance opens 2 hours before the session.")
	case !c.Roles.Head && c.Now.After(starts.Add(coachEditFor)):
		return web.Conflict("too_late", "Only the head coach can change attendance after 7 days.")
	}
	return nil
}

func (s *Service) saveRegister(c *web.Context) (any, error) {
	var in RegisterInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if len(in.Marks) == 0 {
		return nil, web.Invalid("no_marks", "There is nobody to mark.")
	}
	var session db.Session
	err := s.Store.Tx(c, func(q *db.Queries) error {
		var err error
		if session, err = s.mySession(c, q); err != nil {
			return err
		}
		if err := editable(c, session); err != nil {
			return err
		}
		now := store.Stamp(c.Now)
		for person, status := range in.Marks {
			if !slices.Contains([]string{"present", "absent", "late"}, status) {
				return web.Invalid("bad_status", "Choose present, absent or late.")
			}
			if n, err := q.PersonInAcademy(c, db.PersonInAcademyParams{AcademyID: c.Academy.ID, PersonID: person}); err != nil || n == 0 {
				return web.Invalid("not_a_student", "Someone on this list isn't in the academy.")
			}
			if err := q.PutAttendance(c, db.PutAttendanceParams{
				SessionID:  session.ID,
				PersonID:   person,
				AcademyID:  c.Academy.ID,
				Status:     status,
				RecordedBy: c.Viewer.PersonID,
				RecordedAt: now,
			}); err != nil {
				return err
			}
		}
		session.AttendanceAt = now
		if err := s.Jobs.Add(c, q, AttendanceJob, c.Academy.ID, map[string]string{"academy": c.Academy.ID}, c.Now); err != nil {
			return err
		}
		return q.MarkAttendanceSaved(c, db.MarkAttendanceSavedParams{AttendanceAt: now, ID: session.ID, AcademyID: c.Academy.ID})
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.registerView(c, session)
}

func CheckAnswer(answer string) error {
	if answer != "in" && answer != "out" {
		return web.Invalid("bad_answer", "Choose in or out.")
	}
	return nil
}

func (s *Service) answer(c *web.Context) (any, error) {
	var in Answer
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := CheckAnswer(in.Answer); err != nil {
		return nil, err
	}
	return in, s.Store.Tx(c, func(q *db.Queries) error {
		session, err := q.GetSession(c, db.GetSessionParams{ID: c.Path("session"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		mine, err := q.BatchIDsOfMember(c, db.BatchIDsOfMemberParams{AcademyID: c.Academy.ID, PersonID: c.Viewer.PersonID})
		if err != nil {
			return err
		}
		if !slices.Contains(mine, session.BatchID) {
			return web.Forbidden()
		}
		if session.EndsAt <= store.Stamp(c.Now) {
			return web.Conflict("too_late", "This session is over.")
		}
		return q.PutAvailability(c, db.PutAvailabilityParams{
			SubjectID: session.ID,
			PersonID:  c.Viewer.PersonID,
			AcademyID: c.Academy.ID,
			Answer:    in.Answer,
			UpdatedAt: store.Stamp(c.Now),
		})
	})
}

func (s *Service) personAttendance(c *web.Context) (any, error) {
	if err := access.StudentOrSelf(c, s.Store.Q(), c.Path("person")); err != nil {
		return nil, err
	}
	return s.attendanceOf(c, c.Path("person"), c.Academy.ID)
}

func (s *Service) myAttendance(c *web.Context) (any, error) {
	return s.attendanceOf(c, c.Viewer.PersonID, "")
}

func (s *Service) attendanceOf(c *web.Context, person, academy string) (AttendanceView, error) {
	month, err := time.Parse("2006-01", c.Query("month"))
	if err != nil {
		month = time.Date(c.Now.Year(), c.Now.Month(), 1, 0, 0, 0, 0, time.UTC)
	}
	out := AttendanceView{}
	out.Days, err = s.Store.Q().AttendanceOf(c, db.AttendanceOfParams{
		PersonID:  person,
		AcademyID: academy,
		Since:     store.Stamp(month),
		Until:     store.Stamp(month.AddDate(0, 1, 0)),
	})
	for _, d := range out.Days {
		out.Total++
		if d.Status != "absent" {
			out.Attended++
		}
	}
	if out.Total > 0 {
		pct := 100 * out.Attended / out.Total
		out.Percent = &pct
	}
	return out, err
}
