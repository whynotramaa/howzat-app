package matches

import (
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/secret"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const handoverFor = 10 * time.Minute

type LockInput struct {
	Action   string `json:"action" tstype:"'claim' | 'offer' | 'accept' | 'takeover' | 'assign'"`
	DeviceID string `json:"device_id"`
	Seq      int    `json:"seq"`
	Code     string `json:"code"`
	PersonID string `json:"person_id"`
}

type LockResult struct {
	Epoch int    `json:"epoch"`
	Seq   int    `json:"seq"`
	Code  string `json:"code"`
}

func (s *Service) lock(c *web.Context) (any, error) {
	var in LockInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if in.DeviceID == "" && in.Action != "assign" {
		return nil, web.Invalid("bad_device", "This phone couldn't be identified.")
	}
	var out LockResult
	err := s.Store.Tx(c, func(q *db.Queries) error {
		m, err := q.GetMatch(c, c.Path("match"))
		if err != nil {
			return err
		}
		rights := Rights{}
		if in.Action != "accept" {
			if rights, err = s.rights(c, q, m); err != nil {
				return err
			}
		}
		out.Seq = m.Seq
		out.Epoch, out.Code, err = s.changeLock(c, q, m, rights, in)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.publish(c, c.Path("match"))
	return out, nil
}

func (s *Service) changeLock(c *web.Context, q *db.Queries, m db.Match, rights Rights, in LockInput) (int, string, error) {
	me := c.Viewer.PersonID
	holds := m.Scorer == me && m.ScorerDevice == in.DeviceID
	switch in.Action {
	case "claim":
		if holds {
			return m.Epoch, "", nil
		}
		if !rights.Manage && !rights.Score {
			return 0, "", web.Forbidden()
		}
		if m.ScorerDevice != "" || m.Scorer != "" && m.Scorer != me && !rights.Manage {
			return 0, "", web.Conflict("locked", "Another phone is scoring this match.")
		}
		return m.Epoch, "", s.give(c, q, m, m.Epoch, me, in.DeviceID)
	case "offer":
		if !holds {
			return 0, "", web.Forbidden()
		}
		if in.Seq != m.Seq {
			return 0, "", web.Conflict("sync_first", "Sync this phone before handing over.")
		}
		code := secret.Token()
		return m.Epoch, code, q.OfferHandover(c, db.OfferHandoverParams{
			HandoverHash:    secret.Hash(code),
			HandoverExpires: store.Stamp(c.Now.Add(handoverFor)),
			ID:              m.ID,
		})
	case "accept":
		if m.HandoverHash == "" || m.HandoverHash != secret.Hash(in.Code) || m.HandoverExpires <= store.Stamp(c.Now) {
			return 0, "", web.Conflict("handover_expired", "This handover code has expired. Show a new one.")
		}
		return m.Epoch + 1, "", s.give(c, q, m, m.Epoch+1, me, in.DeviceID)
	case "takeover":
		if !rights.Manage {
			return 0, "", web.Forbidden()
		}
		if err := s.record(c, q, m, "match.takeover", map[string]any{"from": m.Scorer, "epoch": m.Epoch + 1}); err != nil {
			return 0, "", err
		}
		return m.Epoch + 1, "", s.give(c, q, m, m.Epoch+1, me, in.DeviceID)
	case "assign":
		if !rights.Manage || m.AcademyID == nil {
			return 0, "", web.Forbidden()
		}
		return s.assign(c, q, m, in.PersonID)
	}
	return 0, "", web.Invalid("bad_action", "That can't be done here.")
}

func (s *Service) give(c *web.Context, q *db.Queries, m db.Match, epoch int, person, device string) error {
	if err := q.SetMatchLock(c, db.SetMatchLockParams{Epoch: epoch, Scorer: person, ScorerDevice: device, ID: m.ID}); err != nil {
		return err
	}
	return q.InsertMatchLock(c, db.InsertMatchLockParams{MatchID: m.ID, Epoch: epoch, PersonID: person, DeviceID: device, CreatedAt: store.Stamp(c.Now)})
}

func (s *Service) assign(c *web.Context, q *db.Queries, m db.Match, person string) (int, string, error) {
	if m.ScorerDevice != "" {
		return 0, "", web.Conflict("locked", "Someone is already scoring. Take over or hand over instead.")
	}
	n, err := q.PersonInAcademy(c, db.PersonInAcademyParams{AcademyID: *m.AcademyID, PersonID: person})
	if err != nil || n == 0 {
		return 0, "", errorOr(err, web.Invalid("not_a_member", "Choose someone from this academy."))
	}
	if err := q.SetMatchLock(c, db.SetMatchLockParams{Epoch: m.Epoch, Scorer: person, ID: m.ID}); err != nil {
		return 0, "", err
	}
	return m.Epoch, "", s.Notify.Send(c, q, notify.Message{
		Academy: c.Academy,
		People:  []string{person},
		Kind:    notify.Change,
		Title:   "You're scoring " + m.Title,
		Link:    "/matches/" + m.ID,
		Dedupe:  "scorer/" + m.ID + "/" + store.Stamp(c.Now),
	})
}
