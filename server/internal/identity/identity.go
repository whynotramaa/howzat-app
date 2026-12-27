package identity

import (
	"context"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type Directory interface {
	Email(ctx context.Context, userID string) (string, error)
}

type Service struct {
	app.Deps
	users Directory
}

type Me struct {
	UserID      string                `json:"user_id"`
	Person      *db.Person            `json:"person"`
	Sports      []db.PersonSport      `json:"sports"`
	Academies   []MyAcademy           `json:"academies"`
	Joining     []db.PendingJoinOfRow `json:"joining"`
	Consent     string                `json:"consent"`
	Minor       bool                  `json:"minor"`
	Onboarding  raw.JSON              `json:"onboarding" tstype:"{ [key: string]: unknown }"`
	Onboarded   bool                  `json:"onboarded"`
	Theme       string                `json:"theme"`
	Unread      int                   `json:"unread"`
	Admin       bool                  `json:"admin"`
	ReadOnly    bool                  `json:"read_only"`
	DeleteAfter string                `json:"delete_after"`
}

type MyAcademy struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Sport           string   `json:"sport"`
	Accent          string   `json:"accent"`
	Crest           raw.JSON `json:"crest" tstype:"Crest"`
	HasLogo         bool     `json:"has_logo"`
	IsDemo          bool     `json:"is_demo"`
	Timezone        string   `json:"timezone"`
	Currency        string   `json:"currency"`
	Roles           []string `json:"roles"`
	RunsTournaments bool     `json:"runs_tournaments"`
}

type ProfileChange struct {
	Name          *string   `json:"name,omitempty"`
	BirthDate     *string   `json:"birth_date,omitempty"`
	GuardianName  *string   `json:"guardian_name,omitempty"`
	GuardianEmail *string   `json:"guardian_email,omitempty"`
	Theme         *string   `json:"theme,omitempty"`
	Onboarding    *raw.JSON `json:"onboarding,omitempty" tstype:"{ [key: string]: unknown }"`
	Onboarded     bool      `json:"onboarded,omitempty"`
}

type SportProfile struct {
	Role       string            `json:"role"`
	Attributes map[string]string `json:"attributes"`
}

func Register(r *web.Router, d app.Deps, users Directory) *Service {
	s := &Service{Deps: d, users: users}
	r.Handle("GET /me", web.SignedIn, s.me)
	r.Handle("PATCH /me", web.SignedIn, s.update)
	r.Handle("PUT /me/sports/{sport}", web.SignedIn, s.putSport)
	r.Strict("POST /me/consent", web.SignedIn, s.askConsent)
	r.Strict("POST /me/consent/code", web.SignedIn, s.useConsentCode)
	r.Strict("GET /consents/{token}", web.Open, s.showConsent)
	r.Strict("POST /consents/{token}", web.Open, s.decideConsent)
	r.Strict("POST /claims", web.SignedIn, s.claim)
	r.Academy("GET /merges", web.Head, s.merges)
	r.Academy("POST /merges/{merge}/{action}", web.Head, s.decideMerge)
	return s
}

func (s *Service) me(c *web.Context) (any, error) { return s.view(c) }

func (s *Service) view(c *web.Context) (Me, error) {
	q := s.Store.Q()
	out := Me{
		UserID:     c.Viewer.UserID,
		Admin:      c.Viewer.Admin,
		ReadOnly:   c.Viewer.ReadOnly,
		Sports:     []db.PersonSport{},
		Academies:  []MyAcademy{},
		Joining:    []db.PendingJoinOfRow{},
		Onboarding: raw.JSON("{}"),
	}
	if c.Viewer.PersonID == "" {
		return out, nil
	}
	person, err := q.GetPerson(c, c.Viewer.PersonID)
	if err != nil {
		return out, err
	}
	out.Person = &person
	if link, err := q.GetLinkByPerson(c, person.ID); err == nil {
		out.Onboarding, out.Onboarded, out.Theme, out.DeleteAfter = link.Onboarding, link.OnboardedAt != "", link.Theme, link.DeleteAfter
	} else if !store.Missing(err) {
		return out, err
	}
	if out.Sports, err = q.ListPersonSports(c, person.ID); err != nil {
		return out, err
	}
	if out.Joining, err = q.PendingJoinOf(c, person.ID); err != nil {
		return out, err
	}
	rows, err := q.MembershipsOf(c, person.ID)
	if err != nil {
		return out, err
	}
	for _, m := range rows {
		if n := len(out.Academies); n == 0 || out.Academies[n-1].ID != m.AcademyID {
			out.Academies = append(out.Academies, MyAcademy{
				ID: m.AcademyID, Name: m.AcademyName, Sport: m.AcademySport, Accent: m.AcademyAccent, Crest: raw.JSON(m.AcademyCrest),
				HasLogo: m.AcademyLogoType != "", IsDemo: bool(m.AcademyIsDemo), Timezone: m.AcademyTimezone, Currency: m.AcademyCurrency,
			})
		}
		a := &out.Academies[len(out.Academies)-1]
		a.Roles = append(a.Roles, m.Role)
		a.RunsTournaments = a.RunsTournaments || m.RunsTournaments || m.Role == "head"
	}
	unread, err := q.CountUnread(c, person.ID)
	if err != nil {
		return out, err
	}
	out.Unread = int(unread)
	out.Minor = people.Minor(person.BirthDate, c.Now)
	if out.Minor {
		out.Consent = "missing"
		consent, err := q.LatestConsent(c, person.ID)
		if err == nil {
			out.Consent = consent.Status
		} else if !store.Missing(err) {
			return out, err
		}
	}
	return out, nil
}

func (s *Service) update(c *web.Context) (any, error) {
	var in ProfileChange
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	var email string
	if c.Viewer.PersonID == "" {
		if in.Name == nil {
			return nil, web.Invalid("name_required", "Enter your name.")
		}
		var err error
		if email, err = s.users.Email(c, c.Viewer.UserID); err != nil {
			s.Log.Warn("email lookup failed", "error", err)
		}
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		person := db.Person{ID: c.Viewer.PersonID, CreatedAt: store.Stamp(c.Now)}
		if person.ID != "" {
			var err error
			if person, err = q.GetPerson(c, person.ID); err != nil {
				return err
			}
		}
		if err := s.apply(c, q, &person, in); err != nil {
			return err
		}
		if c.Viewer.PersonID == "" {
			person.ID = uuid.NewV7().String()
			if err := q.InsertPerson(c, db.InsertPersonParams{
				ID:            person.ID,
				Name:          person.Name,
				BirthDate:     person.BirthDate,
				GuardianName:  person.GuardianName,
				GuardianEmail: person.GuardianEmail,
				CreatedAt:     person.CreatedAt,
			}); err != nil {
				return err
			}
			if err := q.InsertUserLink(c, db.InsertUserLinkParams{UserID: c.Viewer.UserID, PersonID: person.ID, Email: email, CreatedAt: person.CreatedAt}); err != nil {
				return err
			}
			c.Viewer.PersonID = person.ID
		} else if err := q.UpdatePerson(c, db.UpdatePersonParams{
			ID:            person.ID,
			Name:          person.Name,
			BirthDate:     person.BirthDate,
			GuardianName:  person.GuardianName,
			GuardianEmail: person.GuardianEmail,
		}); err != nil {
			return err
		}
		if in.Theme != nil {
			if err := q.SetTheme(c, db.SetThemeParams{Theme: *in.Theme, UserID: c.Viewer.UserID}); err != nil {
				return err
			}
		}
		if in.Onboarding != nil {
			if err := q.SaveOnboarding(c, db.SaveOnboardingParams{Onboarding: *in.Onboarding, UserID: c.Viewer.UserID}); err != nil {
				return err
			}
		}
		if in.Onboarded {
			return q.FinishOnboarding(c, db.FinishOnboardingParams{OnboardedAt: store.Stamp(c.Now), UserID: c.Viewer.UserID})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.view(c)
}

func (s *Service) apply(ctx context.Context, q *db.Queries, p *db.Person, in ProfileChange) error {
	if in.Name != nil {
		name, err := CleanName(*in.Name)
		if err != nil {
			return err
		}
		p.Name = name
	}
	if in.BirthDate != nil && *in.BirthDate != p.BirthDate {
		if err := CheckBirth(*in.BirthDate, s.Now()); err != nil {
			return err
		}
		if p.BirthDate != "" && people.Minor(p.BirthDate, s.Now()) && !people.Minor(*in.BirthDate, s.Now()) {
			return web.Invalid("birth_date_locked", "Ask your academy to correct your date of birth.")
		}
		p.BirthDate = *in.BirthDate
	}
	if in.Theme != nil && *in.Theme != "" && *in.Theme != "light" && *in.Theme != "dark" {
		return web.Invalid("bad_theme", "Choose light or dark.")
	}
	if in.GuardianName != nil {
		p.GuardianName = strings.TrimSpace(*in.GuardianName)
	}
	if in.GuardianEmail != nil {
		address := strings.TrimSpace(*in.GuardianEmail)
		if address != "" {
			if _, err := mail.ParseAddress(address); err != nil {
				return web.Invalid("bad_email", "Check your guardian's email address.")
			}
			if link, err := q.GetLinkByPerson(ctx, p.ID); err == nil && strings.EqualFold(link.Email, address) {
				return web.Invalid("own_email", "Use your guardian's email, not your own.")
			}
		}
		p.GuardianEmail = address
	}
	return nil
}

func CleanName(name string) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if n := utf8.RuneCountInString(name); n < 1 || n > 80 {
		return "", web.Invalid("bad_name", "Enter a name of up to 80 letters.")
	}
	return name, nil
}

func CheckBirth(day string, now time.Time) error {
	age, ok := people.Age(day, now)
	if !ok || age < 3 || age > 100 {
		return web.Invalid("bad_birth_date", "Check the date of birth.")
	}
	return nil
}

func (s *Service) putSport(c *web.Context) (any, error) {
	sport := engine.SportID(c.Path("sport"))
	if !s.Config.SportEnabled(sport) {
		return nil, web.Invalid("sport_unavailable", "That sport isn't available yet.")
	}
	if c.Viewer.PersonID == "" {
		return nil, web.Invalid("name_required", "Enter your name first.")
	}
	var in SportProfile
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := CheckRole(sport, in.Role); err != nil {
		return nil, err
	}
	if len(in.Attributes) > 10 {
		return nil, web.Invalid("bad_profile", "Check these details.")
	}
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		return q.PutPersonSport(c, db.PutPersonSportParams{PersonID: c.Viewer.PersonID, Sport: string(sport), Role: in.Role, Attributes: raw.Of(in.Attributes)})
	}); err != nil {
		return nil, err
	}
	return s.view(c)
}
