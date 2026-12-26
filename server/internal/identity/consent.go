package identity

import (
	"context"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type ConsentRequest struct {
	Player   string `json:"player"`
	Guardian string `json:"guardian"`
	Status   string `json:"status"`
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
	token := secret.Token()
	if err := q.InsertConsent(ctx, db.InsertConsentParams{
		ID: uuid.NewV7().String(), PersonID: p.ID, AcademyID: academy, Method: "email", Status: "pending",
		TokenHash: secret.Hash(token), GuardianName: p.GuardianName, CreatedAt: store.Stamp(s.Now()),
	}); err != nil {
		return err
	}
	return s.Notify.QueueEmail(ctx, q, notify.Email{
		Academy: academy, Priority: notify.Consent, To: p.GuardianEmail,
		Subject: people.FirstName(p.Name) + " needs your approval to use " + s.Config.AppName,
		Body: "Hello " + p.GuardianName + ". " + people.FirstName(p.Name) + " wants to use " + s.Config.AppName +
			" to follow their training and matches. Open the link to approve or say no. You can use the same link to change your mind later.",
		Link: s.Link("/consent/" + token),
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
	err = s.Store.Tx(c, func(q *db.Queries) error {
		if !in.Approve {
			if err := q.WithdrawConsents(c, db.WithdrawConsentsParams{DecidedAt: store.Stamp(c.Now), PersonID: person.ID}); err != nil {
				return err
			}
		}
		if err := q.DecideConsent(c, db.DecideConsentParams{Status: status, GuardianName: guardian, DecidedAt: store.Stamp(c.Now), ID: consent.ID}); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{Academy: consent.AcademyID, Actor: "guardian", Action: "consent." + status, Subject: person.ID, At: c.Now})
	})
	if err != nil {
		return nil, err
	}
	return ConsentRequest{Player: people.FirstName(person.Name), Guardian: guardian, Status: status}, nil
}
