package notes

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/tags"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	confirmed = "confirmed"

	longestClip   = 31_000
	longestText   = 2000
	mostPeople    = 100
	learnAfter    = 3
	trendMonths   = 6
	clockSlip     = 24 * time.Hour
	transcribeJob = "note.transcribe"
	tries         = 3
)

const (
	OpensBefore = 15
	StaysAfter  = 30
)

type Service struct {
	app.Deps
}

type Input struct {
	ID         string   `json:"id"`
	People     []string `json:"people"`
	BatchID    string   `json:"batch_id"`
	Private    bool     `json:"private"`
	DurationMs int      `json:"duration_ms"`
	RecordedAt string   `json:"recorded_at"`
}

type Recipient struct {
	PersonID     string `json:"person_id"`
	Name         string `json:"name"`
	UnderstoodAt string `json:"understood_at"`
}

type View struct {
	db.VoiceNote `tstype:",extends"`
	Recipients   []Recipient `json:"recipients"`
	Skipped      []string    `json:"skipped"`
}

type Review struct {
	Skill      string `json:"skill"`
	Direction  string `json:"direction"`
	Transcript string `json:"transcript"`
	Private    bool   `json:"private"`
}

type Shared struct {
	ID           string `json:"id"`
	AcademyID    string `json:"academy_id"`
	Academy      string `json:"academy"`
	Coach        string `json:"coach"`
	Sport        string `json:"sport"`
	Transcript   string `json:"transcript"`
	Skill        string `json:"skill"`
	Direction    string `json:"direction"`
	Private      bool   `json:"private"`
	HasAudio     bool   `json:"has_audio"`
	DurationMs   int    `json:"duration_ms"`
	RecordedAt   string `json:"recorded_at"`
	UnderstoodAt string `json:"understood_at"`
}

func Register(r *web.Router, d app.Deps) *Service {
	s := &Service{d}
	r.Handle("GET /skills/{sport}", web.Ready, s.skills)
	r.Handle("GET /me/notes", web.Ready, s.mine)
	r.Handle("GET /notes/{note}/audio", web.Ready, s.audio)
	r.Handle("POST /notes/{note}/understood", web.Ready, s.understood)
	r.Academy("GET /notes", web.Coach, s.review)
	r.Academy("POST /notes", web.Coach, s.create)
	r.Academy("GET /notes/{note}", web.Coach, s.show)
	r.Academy("PUT /notes/{note}/audio", web.Coach, s.upload)
	r.Academy("POST /notes/{note}/retry", web.Coach, s.retry)
	r.Academy("POST /notes/{note}/confirm", web.Coach, s.confirm)
	r.Academy("DELETE /notes/{note}", web.Coach, s.remove)
	r.Academy("GET /people/{person}/notes", web.Coach, s.ofPerson)
	r.Academy("GET /people/{person}/tags", web.Player, s.trend)
	d.Jobs.On(transcribeJob, tries, s.transcribe, s.giveUp)
	d.Jobs.Every("old audio", 6*time.Hour, s.expire)
	return s
}

func (s *Service) skills(c *web.Context) (any, error) {
	if !slices.Contains(engine.Sports(), engine.SportID(c.Path("sport"))) {
		return nil, web.NotFound()
	}
	m, err := tags.New(engine.SportID(c.Path("sport")))
	if err != nil {
		return nil, err
	}
	return m.Skills, nil
}

func (s *Service) recording(c *web.Context) error {
	if !s.Config.Voice {
		return web.Conflict("voice_off", "Voice notes aren't available yet.")
	}
	if !c.Roles.Coach {
		return &web.Error{Status: http.StatusForbidden, Code: "coaches_only", Message: "Only coaches can record voice notes."}
	}
	return nil
}

func training(c *web.Context, q *db.Queries, in Input) error {
	at, err := store.ParseStamp(in.RecordedAt)
	if err != nil {
		return err
	}
	startsBy, endsFrom := store.Stamp(at.Add(OpensBefore*time.Minute)), store.Stamp(at.Add(-StaysAfter*time.Minute))
	closed := web.Invalid("not_training", "Voice notes work only while a session is on.")
	if in.BatchID != "" {
		n, err := q.BatchTraining(c, db.BatchTrainingParams{AcademyID: c.Academy.ID, BatchID: in.BatchID, StartsBy: startsBy, EndsFrom: endsFrom})
		if err == nil && n == 0 {
			err = closed
		}
		return err
	}
	for _, id := range in.People {
		n, err := q.PersonTraining(c, db.PersonTrainingParams{AcademyID: c.Academy.ID, PersonID: id, StartsBy: startsBy, EndsFrom: endsFrom})
		if err != nil {
			return err
		}
		if n == 0 {
			return closed
		}
	}
	return nil
}

func (s *Service) create(c *web.Context) (any, error) {
	if err := s.recording(c); err != nil {
		return nil, err
	}
	var in Input
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if err := in.check(c.Now); err != nil {
		return nil, err
	}
	var out View
	asked := in
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if in.BatchID != "" {
			if err := access.Batch(c, q, in.BatchID); err != nil {
				return err
			}
			members, err := q.BatchMembers(c, db.BatchMembersParams{BatchID: in.BatchID, AcademyID: c.Academy.ID})
			if err != nil {
				return err
			}
			in.People = nil
			for _, m := range members {
				in.People = append(in.People, m.ID)
			}
		}
		n, err := q.InsertNote(c, db.InsertNoteParams{
			ID: in.ID, AcademyID: c.Academy.ID, CoachID: c.Viewer.PersonID, BatchID: in.BatchID, Sport: c.Academy.Sport,
			IsPrivate: in.Private, DurationMs: in.DurationMs, RecordedAt: in.RecordedAt,
		})
		if err != nil {
			return err
		}
		var skipped []string
		if n == 1 {
			skipped, err = s.address(c, q, in)
			if err == nil {
				err = training(c, q, asked)
			}
		} else {
			err = s.sentBefore(c, q, in.ID)
		}
		if err != nil {
			return err
		}
		out, err = s.view(c, q, in.ID)
		out.Skipped = append(out.Skipped, skipped...)
		return err
	})
	return out, err
}

func (s *Service) sentBefore(c *web.Context, q *db.Queries, id string) error {
	n, err := q.GetNote(c, db.GetNoteParams{ID: id, AcademyID: c.Academy.ID})
	if err == nil && n.CoachID != c.Viewer.PersonID || store.Missing(err) {
		return web.Conflict("bad_note", "This note can't be saved again.")
	}
	return err
}

func (in *Input) check(now time.Time) error {
	if _, err := uuid.Parse(in.ID); err != nil {
		return web.Invalid("bad_note", "This note needs its own ID.")
	}
	at, err := store.ParseStamp(in.RecordedAt)
	if err != nil || at.After(now.Add(clockSlip)) {
		return web.Invalid("bad_time", "Check the date and time on this phone.")
	}
	in.RecordedAt = store.Stamp(at)
	if in.DurationMs < 0 || in.DurationMs > longestClip {
		return web.Invalid("too_long", "Notes can be up to 30 seconds.")
	}
	if (in.BatchID == "") == (len(in.People) == 0) || len(in.People) > mostPeople {
		return web.Invalid("no_one", "Choose a player or a batch.")
	}
	return nil
}

func (s *Service) address(c *web.Context, q *db.Queries, in Input) ([]string, error) {
	var skipped []string
	added := 0
	for _, id := range in.People {
		if in.BatchID == "" {
			if err := access.Student(c, q, id); err != nil {
				return nil, err
			}
		}
		p, err := q.GetPerson(c, id)
		if err != nil {
			return nil, err
		}
		ok, err := people.Consented(c, q, p, c.Now)
		if err != nil {
			return nil, err
		}
		if !ok {
			skipped = append(skipped, p.Name)
			continue
		}
		added++
		if err := q.AddNoteRecipient(c, db.AddNoteRecipientParams{NoteID: in.ID, PersonID: id, AcademyID: c.Academy.ID}); err != nil {
			return nil, err
		}
	}
	if added == 0 {
		return nil, web.Invalid("consent_missing", "A guardian needs to approve before this player can get voice notes.")
	}
	return skipped, nil
}

func (s *Service) view(ctx context.Context, q *db.Queries, id string) (View, error) {
	n, err := q.GetAnyNote(ctx, id)
	if err != nil {
		return View{}, err
	}
	out := View{VoiceNote: n, Recipients: []Recipient{}, Skipped: []string{}}
	rows, err := q.NoteRecipients(ctx, db.NoteRecipientsParams{NoteID: id, AcademyID: n.AcademyID})
	for _, r := range rows {
		out.Recipients = append(out.Recipients, Recipient{PersonID: r.PersonID, Name: r.Name, UnderstoodAt: r.UnderstoodAt})
	}
	return out, err
}

func (s *Service) own(c *web.Context, q *db.Queries) (db.VoiceNote, error) {
	n, err := q.GetNote(c, db.GetNoteParams{ID: c.Path("note"), AcademyID: c.Academy.ID})
	if err == nil && n.CoachID != c.Viewer.PersonID {
		err = web.Forbidden()
	}
	return n, err
}

func (s *Service) show(c *web.Context) (any, error) {
	n, err := s.own(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	return s.view(c, s.Store.Q(), n.ID)
}

func (s *Service) review(c *web.Context) (any, error) {
	return s.Store.Q().ListReviewNotes(c, db.ListReviewNotesParams{AcademyID: c.Academy.ID, CoachID: c.Viewer.PersonID})
}

func (s *Service) confirm(c *web.Context) (any, error) {
	var in Review
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	in.Transcript = strings.TrimSpace(in.Transcript)
	m, err := tags.New(engine.SportID(c.Academy.Sport))
	if err != nil {
		return nil, err
	}
	label := m.Label(in.Skill)
	if label == "" || !slices.Contains([]string{tags.NeedsWork, tags.Improving, tags.Good}, in.Direction) {
		return nil, web.Invalid("no_tag", "Choose a skill and how it's going.")
	}
	if len(in.Transcript) > longestText {
		return nil, web.Invalid("too_long", "Shorten the text a little.")
	}
	var out View
	err = s.Store.Tx(c, func(q *db.Queries) error {
		n, err := s.own(c, q)
		if err != nil {
			return err
		}
		if n.Status == confirmed && !n.IsPrivate && in.Private {
			return web.Conflict("already_shared", "This note has already been shared.")
		}
		if err := q.ConfirmNote(c, db.ConfirmNoteParams{
			Transcript:  in.Transcript,
			Skill:       in.Skill,
			Direction:   in.Direction,
			IsPrivate:   in.Private,
			ConfirmedAt: cmp.Or(n.ConfirmedAt, store.Stamp(c.Now)),
			ID:          n.ID,
			AcademyID:   n.AcademyID,
		}); err != nil {
			return err
		}
		if n.Status != confirmed {
			if err := s.learn(c, q, m, n, in.Skill); err != nil {
				return err
			}
		}
		if !in.Private && (n.Status != confirmed || n.IsPrivate) {
			if err := s.deliver(c, q, n, label); err != nil {
				return err
			}
		}
		out, err = s.view(c, q, n.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return out, nil
}

func (s *Service) deliver(c *web.Context, q *db.Queries, n db.VoiceNote, label string) error {
	rows, err := q.NoteRecipients(c, db.NoteRecipientsParams{NoteID: n.ID, AcademyID: n.AcademyID})
	if err != nil {
		return err
	}
	var to []string
	for _, r := range rows {
		ok, err := people.Consented(c, q, db.Person{ID: r.PersonID, BirthDate: r.BirthDate}, c.Now)
		if err != nil {
			return err
		}
		if ok {
			to = append(to, r.PersonID)
		} else if err := q.DropNoteRecipient(c, db.DropNoteRecipientParams{NoteID: n.ID, PersonID: r.PersonID, AcademyID: n.AcademyID}); err != nil {
			return err
		}
	}
	coach, err := q.GetPerson(c, n.CoachID)
	if err != nil {
		return err
	}
	return s.Notify.Send(c, q, notify.Message{
		Academy: c.Academy, People: to, Kind: notify.Note, Title: "New note from " + coach.Name, Body: label, Link: "/notes", Dedupe: "note/" + n.ID,
		Combine: func(count int) string { return fmt.Sprintf("%d new notes from your coaches", count) },
	})
}

func (s *Service) learn(ctx context.Context, q *db.Queries, m *tags.Matcher, n db.VoiceNote, skill string) error {
	var guesses []tags.Candidate
	if err := n.Candidates.Into(&guesses); err != nil {
		return err
	}
	if n.OriginalTranscript == "" || len(guesses) > 0 && guesses[0].Skill == skill {
		return nil
	}
	phrase := m.Learnable(n.OriginalTranscript)
	if phrase == "" {
		return nil
	}
	return q.LearnPhrase(ctx, db.LearnPhraseParams{AcademyID: n.AcademyID, Sport: n.Sport, Phrase: phrase, Skill: skill})
}

func (s *Service) matcher(ctx context.Context, q *db.Queries, academy, sport string) (*tags.Matcher, error) {
	m, err := tags.New(engine.SportID(sport))
	if err != nil {
		return nil, err
	}
	learned, err := q.LearnedPhrases(ctx, db.LearnedPhrasesParams{AcademyID: academy, Sport: sport, Hits: learnAfter})
	for _, l := range learned {
		m.Teach(l.Skill, l.Phrase, "")
	}
	return m, err
}

func (s *Service) mine(c *web.Context) (any, error) {
	return s.shared(c, db.ListPersonNotesParams{PersonID: c.Viewer.PersonID})
}

func (s *Service) ofPerson(c *web.Context) (any, error) {
	if err := access.Student(c, s.Store.Q(), c.Path("person")); err != nil {
		return nil, err
	}
	p := db.ListPersonNotesParams{PersonID: c.Path("person"), AcademyID: c.Academy.ID}
	if p.PersonID != c.Viewer.PersonID {
		p.Staff = 1
	}
	return s.shared(c, p)
}

func (s *Service) shared(c *web.Context, p db.ListPersonNotesParams) ([]Shared, error) {
	p.Before, p.BeforeID = c.Query("before"), c.Query("before_id")
	rows, err := s.Store.Q().ListPersonNotes(c, p)
	out := make([]Shared, len(rows))
	for i, r := range rows {
		out[i] = Shared{
			ID: r.ID, AcademyID: r.AcademyID, Academy: r.Academy, Coach: r.Coach, Sport: r.Sport, Transcript: r.Transcript, Skill: r.Skill, Direction: r.Direction,
			Private: r.IsPrivate, HasAudio: r.HasAudio, DurationMs: r.DurationMs, RecordedAt: r.RecordedAt, UnderstoodAt: r.UnderstoodAt,
		}
	}
	return out, err
}

func (s *Service) understood(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		n, err := q.GetAnyNote(c, c.Path("note"))
		if err != nil {
			return err
		}
		if err := received(c, q, n); err != nil {
			return err
		}
		_, err = q.MarkUnderstood(c, db.MarkUnderstoodParams{UnderstoodAt: store.Stamp(c.Now), NoteID: n.ID, PersonID: c.Viewer.PersonID})
		return err
	})
}

func received(c *web.Context, q *db.Queries, n db.VoiceNote) error {
	mine, err := q.IsRecipient(c, db.IsRecipientParams{NoteID: n.ID, PersonID: c.Viewer.PersonID})
	if err == nil && (mine == 0 || n.Status != confirmed || n.IsPrivate) {
		return web.NotFound()
	}
	return err
}

func (s *Service) trend(c *web.Context) (any, error) {
	if err := access.StudentOrSelf(c, s.Store.Q(), c.Path("person")); err != nil {
		return nil, err
	}
	return s.Store.Q().TagTrend(c, db.TagTrendParams{
		PersonID:     c.Path("person"),
		AcademyID:    c.Academy.ID,
		RecordedAt:   store.Stamp(c.Now.AddDate(0, -trendMonths, 0)),
		RecordedAt_2: store.Stamp(c.Now.Add(clockSlip)),
	})
}
