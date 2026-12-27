package identity

import (
	"context"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	consentCodeLength = 6
	consentCodeTries  = 5
	consentCodeFor    = 7 * 24 * time.Hour
)

type ConsentRequest struct {
	Player   string `json:"player"`
	Guardian string `json:"guardian"`
	Status   string `json:"status"`
}

type ConsentCode struct {
	Code string `json:"code"`
}

type ConsentDecision struct {
	Approve  bool   `json:"approve"`
	Guardian string `json:"guardian"`
}

func (s *Service) askConsent(c *web.Context) (any, error) {
	if c.Viewer.PersonID == "" {
		return nil, web.Invalid("name_required", "Enter your name first.")
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		p, err := q.GetPerson(c, c.Viewer.PersonID)
		if err != nil {
			return err
		}
		if !people.Minor(p.BirthDate, c.Now) {
			return web.Invalid("not_needed", "You don't need a guardian's approval.")
		}
		return s.RequestConsent(c, q, p, "")
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.view(c)
}

func (s *Service) RequestConsent(ctx context.Context, q *db.Queries, p db.Person, academy string) error {
	if p.GuardianName == "" || p.GuardianEmail == "" {
		return web.Invalid("guardian_required", "Add your guardian's name and email.")
	}
	token, code := secret.Token(), secret.Digits(consentCodeLength)
	if err := q.InsertConsent(ctx, db.InsertConsentParams{
		ID: uuid.NewV7().String(), PersonID: p.ID, AcademyID: academy, Method: "email", Status: "pending",
		TokenHash: secret.Hash(token), CodeHash: secret.Hash(code), GuardianName: p.GuardianName, CreatedAt: store.Stamp(s.Now()),
	}); err != nil {
		return err
	}
	return s.Notify.QueueEmail(ctx, q, notify.Email{
		Academy: academy, Priority: notify.Consent, To: p.GuardianEmail,
		Subject: people.FirstName(p.Name) + " needs your approval to use " + s.Config.AppName,
		Body: "Hello " + p.GuardianName + ". " + people.FirstName(p.Name) + " wants to use " + s.Config.AppName +
			" to follow their training and matches. If you approve, give them this code and it opens on their phone. To say no, or to change your mind later, use the link below.",
		Code: code,
		Link: s.Link("/consent/" + token),
	})
}

func (s *Service) useConsentCode(c *web.Context) (any, error) {
	var in ConsentCode
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	badCode := web.Invalid("bad_code", "That code doesn't match. Check the newest email.")
	consent, err := s.Store.Q().LatestConsent(c, c.Viewer.PersonID)
	if store.Missing(err) {
		return nil, badCode
	}
	if err != nil {
		return nil, err
	}
	sent, err := time.Parse(time.RFC3339, consent.CreatedAt)
	if err != nil {
		return nil, err
	}
	if consent.Status != "pending" || consent.CodeTries >= consentCodeTries || c.Now.Sub(sent) > consentCodeFor {
		return nil, web.Invalid("code_expired", "That code has expired. Send a new one.")
	}
	if secret.Hash(in.Code) != consent.CodeHash {
		if err := s.Store.Tx(c, func(q *db.Queries) error { return q.TryConsentCode(c, consent.ID) }); err != nil {
			return nil, err
		}
		return nil, badCode
	}
	if err := s.settleConsent(c, consent, "granted", consent.GuardianName); err != nil {
		return nil, err
	}
	return s.view(c)
}

func (s *Service) settleConsent(c *web.Context, consent db.GuardianConsent, status, guardian string) error {
	return s.Store.Tx(c, func(q *db.Queries) error {
		if status == "withdrawn" {
			if err := q.WithdrawConsents(c, db.WithdrawConsentsParams{DecidedAt: store.Stamp(c.Now), PersonID: consent.PersonID}); err != nil {
				return err
			}
		}
		if err := q.DecideConsent(c, db.DecideConsentParams{Status: status, GuardianName: guardian, DecidedAt: store.Stamp(c.Now), ID: consent.ID}); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{Academy: consent.AcademyID, Actor: "guardian", Action: "consent." + status, Subject: consent.PersonID, At: c.Now})
	})
}

func (s *Service) showConsent(c *web.Context) (any, error) {
	consent, person, err := s.consent(c)
	if err != nil {
		return nil, err
	}
	return ConsentRequest{Player: people.FirstName(person.Name), Guardian: consent.GuardianName, Status: consent.Status}, nil
}

func (s *Service) consent(c *web.Context) (db.GuardianConsent, db.Person, error) {
	consent, err := s.Store.Q().GetConsentByToken(c, secret.Hash(c.Path("token")))
	if err != nil {
		return consent, db.Person{}, err
	}
	person, err := s.Store.Q().GetPerson(c, consent.PersonID)
	return consent, person, err
}

func (s *Service) decideConsent(c *web.Context) (any, error) {
	var in ConsentDecision
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	guardian, err := CleanName(in.Guardian)
	if err != nil {
		return nil, err
	}
	consent, person, err := s.consent(c)
	if err != nil {
		return nil, err
	}
	status := "withdrawn"
	if in.Approve {
		status = "granted"
	}
	if err := s.settleConsent(c, consent, status, guardian); err != nil {
		return nil, err
	}
	return ConsentRequest{Player: people.FirstName(person.Name), Guardian: guardian, Status: status}, nil
}
