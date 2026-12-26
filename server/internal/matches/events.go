package matches

import (
	"errors"
	"net/http"
	"slices"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	maxEvents = 100
	clockSlip = 24 * time.Hour
)

type EventsInput struct {
	DeviceID string         `json:"device_id"`
	Events   []engine.Event `json:"events"`
}

type EventsResult struct {
	Seq      int      `json:"seq"`
	Epoch    int      `json:"epoch"`
	Status   string   `json:"status"`
	Stored   int      `json:"stored"`
	Reviewed int      `json:"reviewed"`
	Stopped  *Stopped `json:"stopped"`
}

type Stopped struct {
	EventID string `json:"event_id"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Breaks  string `json:"breaks"`
}

type HistoryRow struct {
	engine.HistoryItem `tstype:",extends"`
	By                 string `json:"by"`
	ReceivedAt         string `json:"received_at"`
}

type StatusInput struct {
	Status string `json:"status"`
	Winner string `json:"winner"`
	Reason string `json:"reason"`
}

type intake struct {
	*Service
	c      *web.Context
	q      *db.Queries
	m      db.Match
	rights Rights
	game   *engine.Match
	out    EventsResult
}

func (s *Service) receive(c *web.Context) (any, error) {
	var in EventsInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if len(in.Events) == 0 || len(in.Events) > maxEvents || in.DeviceID == "" {
		return nil, web.Invalid("bad_batch", "Send between 1 and 100 entries.")
	}
	var t intake
	err := s.Store.Tx(c, func(q *db.Queries) error {
		t = intake{Service: s, c: c, q: q}
		var err error
		if t.m, err = q.GetMatch(c, c.Path("match")); err != nil {
			return err
		}
		held, err := q.HeldLock(c, db.HeldLockParams{MatchID: t.m.ID, PersonID: c.Viewer.PersonID, DeviceID: in.DeviceID})
		if err != nil {
			return err
		}
		if t.rights, err = s.rights(c, q, t.m); err != nil && held == 0 {
			return err
		}
		if !t.rights.Manage && !t.rights.Score && held == 0 {
			return web.Forbidden()
		}
		return t.run(in)
	})
	if err != nil {
		return nil, err
	}
	if t.out.Stored > 0 {
		s.publish(c, t.m.ID)
	}
	s.Jobs.Wake()
	return t.out, nil
}

func (t *intake) run(in EventsInput) error {
	before := t.m
	for _, e := range in.Events {
		e.DeviceID, e.MatchID = in.DeviceID, t.m.ID
		stored, err := t.known(e)
		if err != nil {
			return err
		}
		if stored {
			continue
		}
		if e.Epoch < t.m.Epoch {
			if err := t.review(e); err != nil {
				return err
			}
			continue
		}
		if err := t.accept(e); err != nil {
			stop := t.stop(e, err)
			if stop != nil {
				return stop
			}
			break
		}
	}
	t.out.Seq, t.out.Epoch, t.out.Status = t.m.Seq, t.m.Epoch, t.m.Status
	if t.out.Stored == 0 {
		return nil
	}
	return t.settle(before)
}

func (t *intake) known(e engine.Event) (bool, error) {
	_, err := uuid.Parse(e.ID)
	if err != nil {
		return false, web.Invalid("bad_event", "This entry needs its own ID.")
	}
	owner, err := t.q.EventOwner(t.c, e.ID)
	if store.Missing(err) {
		return false, nil
	}
	if err == nil && owner != t.m.ID {
		return false, web.Conflict("bad_event", "This entry belongs to another match.")
	}
	return err == nil, err
}

func (t *intake) review(e engine.Event) error {
	n, err := t.q.InsertMatchReview(t.c, db.InsertMatchReviewParams{
		ID: e.ID, MatchID: t.m.ID, AcademyID: t.m.AcademyID, Epoch: e.Epoch, Event: raw.Of(e), Reason: "older_scorer", SentBy: t.c.Viewer.PersonID, CreatedAt: store.Stamp(t.c.Now),
	})
	t.out.Reviewed += int(n)
	return err
}

func (t *intake) accept(e engine.Event) error {
	if err := t.permit(e); err != nil {
		return err
	}
	if t.game == nil {
		var err error
		if t.game, err = Replay(t.c, t.q, t.m); err != nil {
			return err
		}
	}
	if e.Seq != t.game.Seq()+1 {
		return &web.Error{Status: http.StatusConflict, Code: "seq_conflict", Message: "This phone is behind the saved score.", Details: map[string]any{"seq": t.game.Seq()}}
	}
	if e.OccurredAt.IsZero() || e.OccurredAt.After(t.c.Now.Add(clockSlip)) {
		return web.Invalid("bad_time", "Check the date and time on this phone.")
	}
	if err := t.game.Append(e); err != nil {
		return err
	}
	if err := t.q.InsertMatchEvent(t.c, db.InsertMatchEventParams{
		ID: e.ID, MatchID: t.m.ID, AcademyID: t.m.AcademyID, Seq: e.Seq, Epoch: e.Epoch, Type: e.Type, Version: e.Version, Payload: raw.JSON(e.Payload),
		OccurredAt: e.OccurredAt.UTC().Format(time.RFC3339Nano), DeviceID: e.DeviceID, RecordedBy: t.c.Viewer.PersonID, ReceivedAt: store.Stamp(t.c.Now),
	}); err != nil {
		return err
	}
	t.out.Stored++
	t.m.Seq = e.Seq
	result := t.game.Result()
	t.m.Status = Live
	if result.Finished {
		t.m.Status = Finished
	}
	return nil
}

func (t *intake) permit(e engine.Event) error {
	mine := t.rights.Score && t.m.ScorerDevice == e.DeviceID
	switch {
	case e.Epoch > t.m.Epoch:
		return web.Invalid("bad_epoch", "This entry is from an unknown scorer.")
	case t.m.Status == Draft:
		return web.Conflict("not_ready", "Finish both line-ups first.")
	case slices.Contains([]string{Confirmed, Abandoned, Walkover, Cancelled}, t.m.Status):
		return web.Conflict("match_closed", "This match is closed. A coach can reopen it.")
	case t.m.Status == Finished && !t.rights.Manage && !(mine && e.Type == engine.Void):
		return web.Conflict("match_finished", "This match has finished. A coach can correct it.")
	case t.m.Status != Finished && !mine:
		return web.Conflict("not_scorer", "Another phone is scoring this match.")
	}
	return nil
}

func (t *intake) stop(e engine.Event, err error) error {
	var known *web.Error
	if errors.As(err, &known) {
		if t.out.Stored == 0 && known.Status == http.StatusConflict {
			return known
		}
		t.out.Stopped = &Stopped{EventID: e.ID, Code: known.Code, Message: known.Message}
		return nil
	}
	rule, broken, ok := ruleOf(err)
	if !ok {
		return err
	}
	t.out.Stopped = &Stopped{EventID: e.ID, Code: engine.ErrorCode(err), Message: rule, Breaks: broken}
	return nil
}

func (t *intake) settle(before db.Match) error {
	result := t.game.Result()
	t.m.Winner, t.m.Summary = result.Winner, result.Summary
	if t.m.Status == Finished && before.Status != Finished {
		t.m.FinishedAt = store.Stamp(t.c.Now)
	}
	if t.m.Status != Finished {
		t.m.FinishedAt = ""
	}
	if err := t.save(t.c, t.q, t.m); err != nil {
		return err
	}
	if err := saveSnapshot(t.c, t.q, t.m.ID, t.game); err != nil {
		return err
	}
	if before.Status == Finished {
		if err := t.record(t.c, t.q, t.m, "match.corrected", map[string]any{"from_seq": before.Seq, "to_seq": t.m.Seq}); err != nil {
			return err
		}
	}
	if before.Status != Finished && t.m.Status != Finished {
		return nil
	}
	if t.m.Status == Finished && before.Status != Finished {
		if err := t.Jobs.Add(t.c, t.q, "match.result", t.m.ID, map[string]string{"match": t.m.ID}, t.c.Now.Add(resultDelay)); err != nil {
			return err
		}
	}
	return t.rebuild(t.c, t.q, t.m.ID)
}

func (s *Service) save(c *web.Context, q *db.Queries, m db.Match) error {
	return q.SetMatchProgress(c, db.SetMatchProgressParams{Status: m.Status, Seq: m.Seq, Winner: m.Winner, Summary: m.Summary, FinishedAt: m.FinishedAt, ID: m.ID})
}

func (s *Service) history(c *web.Context) (any, error) {
	q := s.Store.Q()
	m, _, err := s.load(c, q)
	if err != nil {
		return nil, err
	}
	game, err := Replay(c, q, m)
	if err != nil {
		return nil, err
	}
	authors, err := q.ListEventAuthors(c, m.ID)
	if err != nil {
		return nil, err
	}
	who := map[string]db.ListEventAuthorsRow{}
	for _, a := range authors {
		who[a.ID] = a
	}
	out := []HistoryRow{}
	for _, item := range game.History() {
		a := who[item.Event.ID]
		out = append(out, HistoryRow{HistoryItem: item, By: a.Name, ReceivedAt: a.ReceivedAt})
	}
	return out, nil
}

func (s *Service) reviews(c *web.Context) (any, error) {
	m, err := s.manage(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	return s.Store.Q().ListMatchReviews(c, m.ID)
}

func (s *Service) resolve(c *web.Context) (any, error) {
	resolution := map[string]string{"add": "added", "dismiss": "dismissed"}[c.Path("action")]
	if resolution == "" {
		return nil, web.NotFound()
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		m, err := s.manage(c, q)
		if err != nil {
			return err
		}
		r, err := q.GetMatchReview(c, db.GetMatchReviewParams{ID: c.Path("review"), MatchID: m.ID})
		if err != nil {
			return err
		}
		n, err := q.ResolveMatchReview(c, db.ResolveMatchReviewParams{Resolution: resolution, ResolvedBy: c.Viewer.PersonID, ResolvedAt: store.Stamp(c.Now), ID: r.ID, MatchID: m.ID})
		if err != nil || n == 0 {
			return errorOr(err, web.Conflict("already_decided", "Someone has already dealt with this entry."))
		}
		if err := s.record(c, q, m, "match.review_"+resolution, map[string]any{"event": r.ID}); err != nil || resolution == "dismissed" {
			return err
		}
		return s.addReviewed(c, q, m, r)
	})
	if err != nil {
		return nil, err
	}
	s.publish(c, c.Path("match"))
	s.Jobs.Wake()
	return s.reviews(c)
}

func (s *Service) addReviewed(c *web.Context, q *db.Queries, m db.Match, r db.MatchEventReview) error {
	var e engine.Event
	if err := r.Event.Into(&e); err != nil {
		return err
	}
	e.Seq, e.Epoch = m.Seq+1, m.Epoch
	t := intake{Service: s, c: c, q: q, m: m, rights: Rights{Manage: true, Score: true}}
	t.m.ScorerDevice = e.DeviceID
	if err := t.accept(e); err != nil {
		return err
	}
	return t.settle(m)
}

var moves = map[string][]string{
	Draft:     {Cancelled},
	Ready:     {Cancelled, Walkover},
	Live:      {Paused, Abandoned, Walkover},
	Paused:    {Live, Abandoned, Walkover},
	Finished:  {Confirmed},
	Confirmed: {Finished},
	Abandoned: {Live},
	Walkover:  {Live},
	Cancelled: {Live},
}

func (s *Service) changeStatus(c *web.Context) (any, error) {
	var in StatusInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		m, rights, err := s.load(c, q)
		if err != nil {
			return err
		}
		casual := in.Status == Paused || m.Status == Paused && in.Status == Live
		if !rights.Manage && !(rights.Score && casual) {
			return web.Forbidden()
		}
		if !slices.Contains(moves[m.Status], in.Status) {
			return web.Conflict("bad_status", "This match can't change to that.")
		}
		return s.move(c, q, m, in)
	})
	if err != nil {
		return nil, err
	}
	s.publish(c, c.Path("match"))
	s.Jobs.Wake()
	return s.show(c)
}

func (s *Service) move(c *web.Context, q *db.Queries, m db.Match, in StatusInput) error {
	from := m.Status
	m.Status = in.Status
	switch in.Status {
	case Walkover:
		teams, err := q.ListMatchTeams(c, m.ID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(teams, func(t db.MatchTeam) bool { return t.ID == in.Winner })
		if i < 0 {
			return web.Invalid("no_winner", "Choose the team that wins the walkover.")
		}
		m.Winner, m.Summary, m.FinishedAt = in.Winner, teams[i].Name+" won by walkover", store.Stamp(c.Now)
	case Abandoned:
		m.Winner, m.Summary, m.FinishedAt = "", "Abandoned, no result", store.Stamp(c.Now)
	case Cancelled:
		m.Summary = "Cancelled"
		if err := s.tell(c, q, m, notify.Message{Kind: notify.Change, Urgent: true, Title: m.Title + " is cancelled", Body: in.Reason, Dedupe: "cancelled/" + m.ID}); err != nil {
			return err
		}
	case Live:
		if from != Paused {
			m.Winner, m.Summary, m.FinishedAt = "", "", ""
		}
		if m.Seq == 0 {
			m.Status = Ready
		}
	}
	if err := s.save(c, q, m); err != nil {
		return err
	}
	if in.Status == Paused || from == Paused && in.Status == Live {
		return nil
	}
	if err := s.record(c, q, m, "match."+in.Status, map[string]any{"from": from, "reason": in.Reason}); err != nil {
		return err
	}
	return s.rebuild(c, q, m.ID)
}

func ruleOf(err error) (message, broken string, ok bool) {
	var rule *engine.RuleError
	if !errors.As(err, &rule) {
		return "", "", false
	}
	var later *engine.BrokenError
	if errors.As(err, &later) {
		broken = later.EventID
	}
	return rule.Message, broken, true
}
