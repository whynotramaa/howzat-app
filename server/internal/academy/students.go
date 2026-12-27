package academy

import (
	"context"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/fees"
	"github.com/whynotramaa/howzat-app/server/internal/form"
	"github.com/whynotramaa/howzat-app/server/internal/identity"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	claimCodeLength = 10
	claimCodeFor    = 30 * 24 * time.Hour
	recentDays      = 90
	attendanceDays  = 30
)

type StudentInput struct {
	Name          string            `json:"name"`
	BirthDate     string            `json:"birth_date"`
	Role          string            `json:"role"`
	Attributes    map[string]string `json:"attributes,omitempty"`
	GuardianName  string            `json:"guardian_name"`
	GuardianEmail string            `json:"guardian_email"`
	Batches       []string          `json:"batches"`
}

type StudentRow struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Age        *int       `json:"age"`
	Role       string     `json:"role"`
	Status     string     `json:"status"`
	Claimed    bool       `json:"claimed"`
	Batches    []string   `json:"batches"`
	Attendance *int       `json:"attendance"`
	Form       form.State `json:"form"`
	TopTag     *TagCount  `json:"top_tag"`
}

type TagCount struct {
	Skill     string `json:"skill"`
	Direction string `json:"direction"`
	Hits      int    `json:"hits"`
}

type StudentView struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	BirthDate     string   `json:"birth_date"`
	Age           *int     `json:"age"`
	Minor         bool     `json:"minor"`
	Role          string   `json:"role"`
	Attributes    raw.JSON `json:"attributes" tstype:"{ [key: string]: string }"`
	GuardianName  string   `json:"guardian_name"`
	GuardianEmail string   `json:"guardian_email"`
	Consent       string   `json:"consent"`
	Claimed       bool     `json:"claimed"`
	Status        string   `json:"status"`
	Batches       []string `json:"batches"`
}

type StatusChange struct {
	Status string `json:"status"`
}

type ClaimCode struct {
	Code      string `json:"code"`
	ExpiresAt string `json:"expires_at"`
}

type PaperConsent struct {
	Granted  bool   `json:"granted"`
	Guardian string `json:"guardian"`
	SignedOn string `json:"signed_on"`
}

func (s *Service) squad(c *web.Context) (any, error) {
	q := s.Store.Q()
	status := "active"
	if c.Query("status") == "archived" && c.Roles.Head {
		status = "archived"
	}
	rows, err := q.ListStudents(c, db.ListStudentsParams{Sport: c.Academy.Sport, AcademyID: c.Academy.ID, Status: status})
	if err != nil {
		return nil, err
	}
	mine, err := access.Batches(c, q)
	if err != nil {
		return nil, err
	}
	rates, err := q.AttendanceRates(c, db.AttendanceRatesParams{AcademyID: c.Academy.ID, StartsAt: store.Stamp(c.Now.AddDate(0, 0, -attendanceDays))})
	if err != nil {
		return nil, err
	}
	attended := map[string]int{}
	for _, r := range rates {
		attended[r.PersonID] = int(100 * int64(r.Attended) / r.Total)
	}
	tags, err := q.TopTags(c, db.TopTagsParams{AcademyID: c.Academy.ID, RecordedAt: store.Stamp(c.Now.AddDate(0, 0, -recentDays))})
	if err != nil {
		return nil, err
	}
	top := map[string]*TagCount{}
	for _, t := range tags {
		if top[t.PersonID] == nil {
			top[t.PersonID] = &TagCount{Skill: t.Skill, Direction: t.Direction, Hits: int(t.Hits)}
		}
	}
	forms, err := form.ForAcademy(c, q, c.Academy, s.Config.Form, form.Lately)
	if err != nil {
		return nil, err
	}
	batch := c.Query("batch")
	out := []StudentRow{}
	for _, r := range rows {
		batches := splitIDs(r.BatchIds)
		if batch != "" && !slices.Contains(batches, batch) {
			continue
		}
		if !c.Roles.Head && !slices.ContainsFunc(batches, func(id string) bool { return mine[id] }) {
			continue
		}
		state, err := forms.Of(r.ID, r.Role)
		if err != nil {
			return nil, err
		}
		row := StudentRow{ID: r.ID, Name: r.Name, Role: r.Role, Status: r.Status, Claimed: r.Claimed, Batches: batches, TopTag: top[r.ID], Form: state}
		if age, ok := people.Age(r.BirthDate, c.Now); ok {
			row.Age = &age
		}
		if pct, ok := attended[r.ID]; ok {
			row.Attendance = &pct
		}
		out = append(out, row)
	}
	return out, nil
}

func splitIDs(text string) []string {
	if text == "" {
		return []string{}
	}
	return strings.Split(text, ",")
}

func (in *StudentInput) check(sport string, now time.Time) error {
	name, err := identity.CleanName(in.Name)
	if err != nil {
		return err
	}
	in.Name = name
	if err := identity.CheckBirth(in.BirthDate, now); err != nil {
		return err
	}
	return identity.CheckRole(engine.SportID(sport), in.Role)
}

func (s *Service) addStudent(c *web.Context) (any, error) {
	var in StudentInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(c.Academy.Sport, c.Now); err != nil {
		return nil, err
	}
	var id string
	err := s.Store.Tx(c, func(q *db.Queries) error {
		same, err := q.FindStudent(c, db.FindStudentParams{AcademyID: c.Academy.ID, Name: in.Name, BirthDate: in.BirthDate})
		if err != nil {
			return err
		}
		if len(same) > 0 {
			return web.Conflict("duplicate", in.Name+" is already in this academy.")
		}
		id, err = InsertStudent(c, q, c.Academy, in, c.Now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.studentView(c, id)
}

func InsertStudent(ctx context.Context, q *db.Queries, a db.Academy, in StudentInput, now time.Time) (string, error) {
	id, at := uuid.NewV7().String(), store.Stamp(now)
	if err := q.InsertPerson(ctx, db.InsertPersonParams{
		ID:            id,
		Name:          in.Name,
		BirthDate:     in.BirthDate,
		GuardianName:  in.GuardianName,
		GuardianEmail: in.GuardianEmail,
		CreatedAt:     at,
	}); err != nil {
		return "", err
	}
	if in.Attributes == nil {
		in.Attributes = map[string]string{}
	}
	if err := q.PutPersonSport(ctx, db.PutPersonSportParams{PersonID: id, Sport: a.Sport, Role: in.Role, Attributes: raw.Of(in.Attributes)}); err != nil {
		return "", err
	}
	if err := AddMember(ctx, q, a.ID, id, web.Player, at); err != nil {
		return "", err
	}
	for _, batch := range in.Batches {
		if err := q.AddBatchMember(ctx, db.AddBatchMemberParams{PersonID: id, JoinedAt: at, BatchID: batch, AcademyID: a.ID}); err != nil {
			return "", err
		}
	}
	return id, nil
}

func (s *Service) student(c *web.Context) (any, error) {
	id := c.Path("person")
	if err := access.StudentOrSelf(c, s.Store.Q(), id); err != nil {
		return nil, err
	}
	return s.studentView(c, id)
}

func (s *Service) studentView(c *web.Context, id string) (StudentView, error) {
	q := s.Store.Q()
	p, err := q.GetPerson(c, id)
	if err != nil {
		return StudentView{}, err
	}
	out := StudentView{
		ID:         p.ID,
		Name:       p.Name,
		BirthDate:  p.BirthDate,
		Minor:      people.Minor(p.BirthDate, c.Now),
		Attributes: raw.JSON("{}"),
		Consent:    "missing",
		Status:     "left",
	}
	if c.Roles.Head || id == c.Viewer.PersonID {
		out.GuardianName, out.GuardianEmail = p.GuardianName, p.GuardianEmail
	}
	if age, ok := people.Age(p.BirthDate, c.Now); ok {
		out.Age = &age
	}
	if sport, err := q.GetPersonSport(c, db.GetPersonSportParams{PersonID: id, Sport: c.Academy.Sport}); err == nil {
		out.Role, out.Attributes = sport.Role, sport.Attributes
	} else if !store.Missing(err) {
		return out, err
	}
	if consent, err := q.LatestConsent(c, id); err == nil {
		out.Consent = consent.Status
	} else if !store.Missing(err) {
		return out, err
	}
	if _, err := q.GetLinkByPerson(c, id); err == nil {
		out.Claimed = true
	} else if !store.Missing(err) {
		return out, err
	}
	if out.Batches, err = q.BatchIDsOfMember(c, db.BatchIDsOfMemberParams{AcademyID: c.Academy.ID, PersonID: id}); err != nil {
		return out, err
	}
	status, err := q.StudentStatus(c, db.StudentStatusParams{AcademyID: c.Academy.ID, PersonID: id})
	if err == nil {
		out.Status = status
	} else if !store.Missing(err) {
		return out, err
	}
	return out, nil
}

func (s *Service) updateStudent(c *web.Context) (any, error) {
	id := c.Path("person")
	var in StudentInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(c.Academy.Sport, c.Now); err != nil {
		return nil, err
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := access.Student(c, q, id); err != nil {
			return err
		}
		if err := q.UpdatePerson(c, db.UpdatePersonParams{
			Name:          in.Name,
			BirthDate:     in.BirthDate,
			GuardianName:  in.GuardianName,
			GuardianEmail: in.GuardianEmail,
			ID:            id,
		}); err != nil {
			return err
		}
		if in.Attributes == nil {
			in.Attributes = map[string]string{}
		}
		if err := q.PutPersonSport(c, db.PutPersonSportParams{PersonID: id, Sport: c.Academy.Sport, Role: in.Role, Attributes: raw.Of(in.Attributes)}); err != nil {
			return err
		}
		if err := q.LeaveAllBatches(c, db.LeaveAllBatchesParams{LeftAt: store.Stamp(c.Now), AcademyID: c.Academy.ID, PersonID: id}); err != nil {
			return err
		}
		for _, batch := range in.Batches {
			if err := q.AddBatchMember(c, db.AddBatchMemberParams{PersonID: id, JoinedAt: store.Stamp(c.Now), BatchID: batch, AcademyID: c.Academy.ID}); err != nil {
				return err
			}
		}
		return fees.Settle(c, q, c.Academy, c.Now)
	})
	if err != nil {
		return nil, err
	}
	return s.studentView(c, id)
}

func (s *Service) setStatus(c *web.Context) (any, error) {
	var in StatusChange
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if !slices.Contains([]string{"active", "archived", "left"}, in.Status) {
		return nil, web.Invalid("bad_status", "Choose active, archived or left.")
	}
	id := c.Path("person")
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.SetMembership(c, db.SetMembershipParams{
			Status:    in.Status,
			Now:       store.Stamp(c.Now),
			AcademyID: c.Academy.ID,
			PersonID:  id,
			Role:      string(web.Player),
		})
		if err != nil || n == 0 {
			return missing(err)
		}
		if err := fees.Settle(c, q, c.Academy, c.Now); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{Academy: c.Academy.ID, Actor: c.Viewer.PersonID, Action: "student." + in.Status, Subject: id, At: c.Now})
	})
}

func (s *Service) claimCode(c *web.Context) (any, error) {
	id := c.Path("person")
	out := ClaimCode{Code: secret.Code(claimCodeLength), ExpiresAt: store.Stamp(c.Now.Add(claimCodeFor))}
	return out, s.Store.Tx(c, func(q *db.Queries) error {
		if err := access.Student(c, q, id); err != nil {
			return err
		}
		if _, err := q.GetLinkByPerson(c, id); err == nil {
			return web.Conflict("already_claimed", "This profile is already linked to an account.")
		} else if !store.Missing(err) {
			return err
		}
		if err := q.ExpireClaimCodes(c, db.ExpireClaimCodesParams{ExpiresAt: store.Stamp(c.Now), PersonID: id}); err != nil {
			return err
		}
		return q.InsertClaimCode(c, db.InsertClaimCodeParams{
			ID:        uuid.NewV7().String(),
			AcademyID: c.Academy.ID,
			PersonID:  id,
			CodeHash:  secret.Hash(out.Code),
			ExpiresAt: out.ExpiresAt,
			CreatedAt: store.Stamp(c.Now),
		})
	})
}

func (s *Service) paperConsent(c *web.Context) (any, error) {
	id := c.Path("person")
	var in PaperConsent
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if in.Granted {
		signed, err := time.Parse(store.Day, in.SignedOn)
		if strings.TrimSpace(in.Guardian) == "" || err != nil || signed.After(c.Now.AddDate(0, 0, 1)) {
			return nil, web.Invalid("bad_consent", "Enter the guardian's name and the date they signed.")
		}
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := access.Student(c, q, id); err != nil {
			return err
		}
		at, action := store.Stamp(c.Now), "consent.withdrawn"
		if in.Granted {
			action = "consent.granted"
			if err := q.InsertConsent(c, db.InsertConsentParams{
				ID:           uuid.NewV7().String(),
				PersonID:     id,
				AcademyID:    c.Academy.ID,
				Method:       "paper",
				Status:       "granted",
				GuardianName: strings.TrimSpace(in.Guardian),
				SignedOn:     in.SignedOn,
				RecordedBy:   c.Viewer.PersonID,
				CreatedAt:    at,
				DecidedAt:    at,
			}); err != nil {
				return err
			}
		} else if err := q.WithdrawConsents(c, db.WithdrawConsentsParams{DecidedAt: at, PersonID: id}); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{
			Academy: c.Academy.ID,
			Actor:   c.Viewer.PersonID,
			Action:  action,
			Subject: id,
			Detail:  map[string]any{"method": "paper"},
			At:      c.Now,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.studentView(c, id)
}

func (s *Service) playingRoles(c *web.Context) (any, error) {
	rows, err := s.Store.Q().PlayingRoles(c, db.PlayingRolesParams{AcademyID: c.Academy.ID, Sport: c.Academy.Sport})
	if err != nil {
		return nil, err
	}
	roles := make(map[string]string, len(rows))
	for _, r := range rows {
		roles[r.PersonID] = r.Role
	}
	return roles, nil
}
