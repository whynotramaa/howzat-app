package access

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type Verifier interface {
	Verify(ctx context.Context, token string) (userID string, err error)
}

type Gate struct {
	store  *store.Store
	tokens Verifier
	admins []string
	now    func() time.Time
}

func New(s *store.Store, tokens Verifier, admins []string, now func() time.Time) *Gate {
	return &Gate{store: s, tokens: tokens, admins: admins, now: now}
}

func (g *Gate) Viewer(ctx context.Context, r *http.Request) (web.Viewer, error) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		return web.Viewer{}, web.SignIn()
	}
	userID, err := g.tokens.Verify(ctx, token)
	if err != nil {
		return web.Viewer{}, web.SignIn()
	}
	v := web.Viewer{UserID: userID, Admin: slices.Contains(g.admins, userID)}
	if view := r.Header.Get("X-View-As"); view != "" && v.Admin {
		s, err := g.store.Q().GetSupportView(ctx, view)
		if err != nil || s.AdminUser != userID || s.ExpiresAt <= store.Stamp(g.now()) {
			return web.Viewer{}, web.Forbidden()
		}
		return web.Viewer{UserID: userID, PersonID: s.PersonID, ReadOnly: true}, nil
	}
	link, err := g.store.Q().GetUserLink(ctx, userID)
	if err != nil && !store.Missing(err) {
		return web.Viewer{}, err
	}
	v.PersonID = link.PersonID
	return v, nil
}

func (g *Gate) Ready(ctx context.Context, v web.Viewer) error {
	if v.PersonID == "" {
		return &web.Error{Status: http.StatusForbidden, Code: "onboarding_required", Message: "Finish setting up your profile first."}
	}
	person, err := g.store.Q().GetPerson(ctx, v.PersonID)
	if err != nil {
		return err
	}
	ok, err := people.Consented(ctx, g.store.Q(), person, g.now())
	if err != nil {
		return err
	}
	if !ok {
		return &web.Error{Status: http.StatusForbidden, Code: "consent_required", Message: "Ask your guardian to approve first."}
	}
	return nil
}

func (g *Gate) Academy(ctx context.Context, v web.Viewer, id string) (db.Academy, web.Roles, error) {
	return Roles(ctx, g.store.Q(), v.PersonID, id)
}

func Roles(ctx context.Context, q *db.Queries, person, academy string) (db.Academy, web.Roles, error) {
	var roles web.Roles
	rows, err := q.RolesIn(ctx, db.RolesInParams{AcademyID: academy, PersonID: person})
	if err != nil {
		return db.Academy{}, roles, err
	}
	if len(rows) == 0 {
		return db.Academy{}, roles, web.Forbidden()
	}
	for _, m := range rows {
		switch web.Role(m.Role) {
		case web.Player:
			roles.Player = true
		case web.Coach:
			roles.Coach = true
		case web.Head:
			roles.Head = true
		}
		roles.RunsTournaments = roles.RunsTournaments || m.RunsTournaments || roles.Head
	}
	a, err := q.GetAcademy(ctx, academy)
	if err != nil {
		return a, roles, err
	}
	if a.SuspendedAt != "" {
		return a, roles, &web.Error{Status: http.StatusForbidden, Code: "academy_suspended", Message: "This academy is suspended. " + a.SuspendedReason}
	}
	return a, roles, nil
}

func Batch(c *web.Context, q *db.Queries, batchID string) error {
	if c.Roles.Head {
		b, err := q.GetBatch(c, db.GetBatchParams{ID: batchID, AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		if b.ID == "" {
			return web.NotFound()
		}
		return nil
	}
	n, err := q.CoachHasBatch(c, db.CoachHasBatchParams{AcademyID: c.Academy.ID, PersonID: c.Viewer.PersonID, BatchID: batchID})
	if err != nil {
		return err
	}
	if !c.Roles.Coach || n == 0 {
		return web.Forbidden()
	}
	return nil
}

func Ground(ctx context.Context, q *db.Queries, academy, ground string) error {
	if ground == "" {
		return nil
	}
	n, err := q.OwnsGround(ctx, db.OwnsGroundParams{ID: ground, AcademyID: academy})
	if err != nil {
		return err
	}
	if n == 0 {
		return web.NotFound()
	}
	return nil
}

func Student(c *web.Context, q *db.Queries, personID string) error {
	var n int64
	var err error
	switch {
	case c.Roles.Head:
		n, err = q.PersonInAcademy(c, db.PersonInAcademyParams{AcademyID: c.Academy.ID, PersonID: personID})
	case c.Roles.Coach:
		n, err = q.CoachSeesPerson(c, db.CoachSeesPersonParams{AcademyID: c.Academy.ID, CoachID: c.Viewer.PersonID, PersonID: personID})
	}
	if err != nil {
		return err
	}
	if n == 0 {
		return web.Forbidden()
	}
	return nil
}

func StudentOrSelf(c *web.Context, q *db.Queries, personID string) error {
	if personID == c.Viewer.PersonID {
		return nil
	}
	return Student(c, q, personID)
}

func Batches(c *web.Context, q *db.Queries) (map[string]bool, error) {
	mine := map[string]bool{}
	if c.Roles.Head {
		all, err := q.ListBatches(c, c.Academy.ID)
		if err != nil {
			return nil, err
		}
		for _, b := range all {
			mine[b.ID] = true
		}
		return mine, nil
	}
	if c.Roles.Coach {
		ids, err := q.BatchIDsOfCoach(c, db.BatchIDsOfCoachParams{AcademyID: c.Academy.ID, PersonID: c.Viewer.PersonID})
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			mine[id] = true
		}
	}
	if c.Roles.Player {
		ids, err := q.BatchIDsOfMember(c, db.BatchIDsOfMemberParams{AcademyID: c.Academy.ID, PersonID: c.Viewer.PersonID})
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			mine[id] = true
		}
	}
	return mine, nil
}
