package academy

import (
	"net/mail"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/audit"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const inviteFor = 7 * 24 * time.Hour

type CoachView struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Head            bool     `json:"head"`
	RunsTournaments bool     `json:"runs_tournaments"`
	Batches         []string `json:"batches"`
	Notes           int      `json:"notes"`
}

type CoachChange struct {
	Batches         []string `json:"batches"`
	RunsTournaments bool     `json:"runs_tournaments"`
}

type InviteInput struct {
	Email   string   `json:"email"`
	Batches []string `json:"batches"`
}

type InviteLink struct {
	Code    string `json:"code"`
	Link    string `json:"link"`
	Emailed bool   `json:"emailed"`
}

type InviteInfo struct {
	Academy string `json:"academy"`
	Valid   bool   `json:"valid"`
}

func (s *Service) coaches(c *web.Context) (any, error) { return s.listCoaches(c) }

func (s *Service) listCoaches(c *web.Context) ([]CoachView, error) {
	q := s.Store.Q()
	rows, err := q.ListCoaches(c, db.ListCoachesParams{Since: store.Stamp(c.Now.AddDate(0, 0, -30)), AcademyID: c.Academy.ID})
	if err != nil {
		return nil, err
	}
	links, err := q.ListBatchCoaches(c, c.Academy.ID)
	if err != nil {
		return nil, err
	}
	out := make([]CoachView, 0, len(rows))
	for _, r := range rows {
		v := CoachView{ID: r.ID, Name: r.Name, Head: r.Head != 0, RunsTournaments: r.RunsTournaments != 0, Batches: []string{}, Notes: int(r.Notes)}
		for _, l := range links {
			if l.PersonID == r.ID {
				v.Batches = append(v.Batches, l.BatchID)
			}
		}
		out = append(out, v)
	}
	return out, nil
}

func (s *Service) updateCoach(c *web.Context) (any, error) {
	var in CoachChange
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	id := c.Path("person")
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := s.checkCoach(c, q, id); err != nil {
			return err
		}
		if err := s.assign(c, q, id, in.Batches); err != nil {
			return err
		}
		if err := q.SetRunsTournaments(c, db.SetRunsTournamentsParams{RunsTournaments: in.RunsTournaments, AcademyID: c.Academy.ID, PersonID: id}); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{
			Academy: c.Academy.ID,
			Actor:   c.Viewer.PersonID,
			Action:  "coach.changed",
			Subject: id,
			Detail:  map[string]any{"batches": in.Batches, "runs_tournaments": in.RunsTournaments},
			At:      c.Now,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.listCoaches(c)
}

func (s *Service) assign(c *web.Context, q *db.Queries, coach string, batches []string) error {
	if err := q.ClearCoachBatches(c, db.ClearCoachBatchesParams{AcademyID: c.Academy.ID, PersonID: coach}); err != nil {
		return err
	}
	for _, b := range batches {
		if err := q.AddBatchCoach(c, db.AddBatchCoachParams{PersonID: coach, BatchID: b, AcademyID: c.Academy.ID}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) removeCoach(c *web.Context) (any, error) {
	id := c.Path("person")
	if id == c.Viewer.PersonID {
		return nil, web.Invalid("self", "You can't remove yourself.")
	}
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.SetMembership(c, db.SetMembershipParams{Status: "left", Now: store.Stamp(c.Now), AcademyID: c.Academy.ID, PersonID: id, Role: string(web.Coach)})
		if err != nil || n == 0 {
			return missing(err)
		}
		if err := s.assign(c, q, id, nil); err != nil {
			return err
		}
		return audit.Log(c, q, audit.Entry{Academy: c.Academy.ID, Actor: c.Viewer.PersonID, Action: "coach.removed", Subject: id, At: c.Now})
	})
}

func (s *Service) invites(c *web.Context) (any, error) {
	return s.Store.Q().ListInvites(c, db.ListInvitesParams{AcademyID: c.Academy.ID, ExpiresAt: store.Stamp(c.Now)})
}

func (s *Service) invite(c *web.Context) (any, error) {
	var in InviteInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	in.Email = strings.TrimSpace(in.Email)
	if in.Email != "" {
		if _, err := mail.ParseAddress(in.Email); err != nil {
			return nil, web.Invalid("bad_email", "Check the email address.")
		}
	}
	if in.Batches == nil {
		in.Batches = []string{}
	}
	code := secret.Code(inviteCodeLength)
	out := InviteLink{Code: code, Link: s.Link("/invite/" + code), Emailed: in.Email != "" && s.Notify.MailReady()}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if err := q.InsertInvite(c, db.InsertInviteParams{
			ID:        uuid.NewV7().String(),
			AcademyID: c.Academy.ID,
			Email:     in.Email,
			TokenHash: secret.Hash(code),
			BatchIds:  raw.Of(in.Batches),
			CreatedBy: c.Viewer.PersonID,
			CreatedAt: store.Stamp(c.Now),
			ExpiresAt: store.Stamp(c.Now.Add(inviteFor)),
		}); err != nil {
			return err
		}
		if in.Email == "" || c.Academy.IsDemo {
			return nil
		}
		return s.Notify.QueueEmail(c, q, notify.Email{
			Academy: c.Academy.ID, Priority: notify.Invite, To: in.Email, Subject: "Coach at " + c.Academy.Name,
			Body: c.Academy.Name + " has invited you to coach on " + s.Config.AppName + ". In the app, choose I coach, then type this code. It works once, for 7 days.", Code: code, Link: out.Link,
		})
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return out, nil
}

func (s *Service) cancelInvite(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.CancelInvite(c, db.CancelInviteParams{ExpiresAt: store.Stamp(c.Now), ID: c.Path("invite"), AcademyID: c.Academy.ID})
		if err != nil || n == 0 {
			return missing(err)
		}
		return nil
	})
}

func (s *Service) showInvite(c *web.Context) (any, error) {
	inv, err := s.Store.Q().GetInvite(c, secret.Hash(secret.Clean(c.Path("token"))))
	if err != nil {
		return nil, err
	}
	return InviteInfo{Academy: inv.AcademyName, Valid: inv.UsedAt == "" && inv.ExpiresAt > store.Stamp(c.Now)}, nil
}

func (s *Service) acceptInvite(c *web.Context) (any, error) {
	var academy string
	err := s.Store.Tx(c, func(q *db.Queries) error {
		inv, err := q.GetInvite(c, secret.Hash(secret.Clean(c.Path("token"))))
		if err != nil {
			return err
		}
		used, err := q.UseInvite(c, db.UseInviteParams{Now: store.Stamp(c.Now), ID: inv.ID})
		if err != nil {
			return err
		}
		if used == 0 {
			return web.Conflict("invite_used", "This invite has been used or has expired. Ask for a new one.")
		}
		academy = inv.AcademyID
		if err := AddMember(c, q, academy, c.Viewer.PersonID, web.Coach, store.Stamp(c.Now)); err != nil {
			return err
		}
		var batches []string
		if err := inv.BatchIds.Into(&batches); err != nil {
			return err
		}
		for _, b := range batches {
			if err := q.AddBatchCoach(c, db.AddBatchCoachParams{PersonID: c.Viewer.PersonID, BatchID: b, AcademyID: academy}); err != nil {
				return err
			}
		}
		return audit.Log(c, q, audit.Entry{Academy: academy, Actor: c.Viewer.PersonID, Action: "coach.joined", Subject: c.Viewer.PersonID, At: c.Now})
	})
	return map[string]string{"academy_id": academy}, err
}

type JoinInfo struct {
	Academy string      `json:"academy"`
	City    string      `json:"city"`
	Sport   string      `json:"sport"`
	Batches []PersonRef `json:"batches"`
}

type JoinInput struct {
	Code    string `json:"code"`
	BatchID string `json:"batch_id"`
}

type JoinDecision struct {
	BatchID string `json:"batch_id"`
}

func (s *Service) joinInfo(c *web.Context, code string) (db.Academy, JoinInfo, error) {
	a, err := s.Store.Q().AcademyByCode(c, secret.Clean(code))
	if store.Missing(err) {
		return a, JoinInfo{}, web.Invalid("bad_code", "No academy uses that code. Check it and try again.")
	}
	if err != nil {
		return a, JoinInfo{}, err
	}
	batches, err := s.Store.Q().ListBatches(c, a.ID)
	info := JoinInfo{Academy: a.Name, City: a.City, Sport: a.Sport, Batches: []PersonRef{}}
	for _, b := range batches {
		info.Batches = append(info.Batches, PersonRef{ID: b.ID, Name: b.Name})
	}
	return a, info, err
}

func (s *Service) showJoin(c *web.Context) (any, error) {
	_, info, err := s.joinInfo(c, c.Path("code"))
	return info, err
}

func (s *Service) join(c *web.Context) (any, error) {
	var in JoinInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	a, info, err := s.joinInfo(c, in.Code)
	if err != nil {
		return nil, err
	}
	if in.BatchID != "" && !slices.ContainsFunc(info.Batches, func(b PersonRef) bool { return b.ID == in.BatchID }) {
		return nil, web.Invalid("bad_batch", "Choose a batch from the list.")
	}
	err = s.Store.Tx(c, func(q *db.Queries) error {
		roles, err := q.RolesIn(c, db.RolesInParams{AcademyID: a.ID, PersonID: c.Viewer.PersonID})
		if err != nil {
			return err
		}
		if slices.ContainsFunc(roles, func(r db.RolesInRow) bool { return r.Role == string(web.Player) }) {
			return web.Conflict("already_member", "You're already in this academy.")
		}
		if _, err := q.PendingJoin(c, db.PendingJoinParams{AcademyID: a.ID, PersonID: c.Viewer.PersonID}); !store.Missing(err) {
			return err
		}
		id := uuid.NewV7().String()
		if err := q.InsertJoinRequest(c, db.InsertJoinRequestParams{
			ID:        id,
			AcademyID: a.ID,
			PersonID:  c.Viewer.PersonID,
			BatchID:   in.BatchID,
			CreatedAt: store.Stamp(c.Now),
		}); err != nil {
			return err
		}
		return s.tellStaff(c, q, a, in.BatchID, id)
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return info, nil
}

func (s *Service) tellStaff(c *web.Context, q *db.Queries, a db.Academy, batch, request string) error {
	staff, err := q.PeopleWithRole(c, db.PeopleWithRoleParams{AcademyID: a.ID, Role: string(web.Head)})
	if err != nil {
		return err
	}
	coaches, err := q.ListBatchCoaches(c, a.ID)
	if err != nil {
		return err
	}
	for _, coach := range coaches {
		if coach.BatchID == batch && !slices.Contains(staff, coach.PersonID) {
			staff = append(staff, coach.PersonID)
		}
	}
	p, err := q.GetPerson(c, c.Viewer.PersonID)
	if err != nil {
		return err
	}
	return s.Notify.Send(c, q, notify.Message{
		Academy: a,
		People:  staff,
		Kind:    notify.Join,
		Title:   p.Name + " wants to join",
		Body:    a.Name,
		Link:    "/academy/requests",
		Dedupe:  "join/" + request,
	})
}

func (s *Service) joinRequests(c *web.Context) (any, error) {
	q := s.Store.Q()
	rows, err := q.ListJoinRequests(c, c.Academy.ID)
	if err != nil || c.Roles.Head {
		return rows, err
	}
	mine, err := access.Batches(c, q)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(rows, func(r db.ListJoinRequestsRow) bool { return !mine[r.BatchID] }), nil
}

func (s *Service) decideJoin(c *web.Context) (any, error) {
	status := map[string]string{"approve": "approved", "decline": "declined"}[c.Path("action")]
	if status == "" {
		return nil, web.NotFound()
	}
	var in JoinDecision
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		r, err := q.GetJoinRequest(c, db.GetJoinRequestParams{ID: c.Path("request"), AcademyID: c.Academy.ID})
		if err != nil {
			return err
		}
		batch := r.BatchID
		if in.BatchID != "" {
			batch = in.BatchID
		}
		if !c.Roles.Head {
			mine, err := access.Batches(c, q)
			if err != nil {
				return err
			}
			if !mine[r.BatchID] || !mine[batch] {
				return web.Forbidden()
			}
		}
		n, err := q.DecideJoinRequest(c, db.DecideJoinRequestParams{
			Status:    status,
			BatchID:   batch,
			DecidedBy: c.Viewer.PersonID,
			DecidedAt: store.Stamp(c.Now),
			ID:        r.ID,
			AcademyID: c.Academy.ID,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return web.Conflict("already_decided", "Someone has already answered this request.")
		}
		title := c.Academy.Name + " couldn't add you"
		if status == "approved" {
			title = "Welcome to " + c.Academy.Name
			if err := AddMember(c, q, c.Academy.ID, r.PersonID, web.Player, store.Stamp(c.Now)); err != nil {
				return err
			}
			if batch != "" {
				if err := q.AddBatchMember(c, db.AddBatchMemberParams{
					PersonID:  r.PersonID,
					JoinedAt:  store.Stamp(c.Now),
					BatchID:   batch,
					AcademyID: c.Academy.ID,
				}); err != nil {
					return err
				}
			}
		}
		return s.Notify.Send(c, q, notify.Message{
			Academy: c.Academy,
			People:  []string{r.PersonID},
			Kind:    notify.Join,
			Title:   title,
			Link:    "/",
			Dedupe:  "join-answer/" + r.ID,
		})
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.joinRequests(c)
}
