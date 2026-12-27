package notes

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	maxClip      = 2 << 20
	nothingHeard = "silent"
	noModel      = "failed"
)

type transcribePayload struct {
	Note string `json:"note"`
}

type Transcript struct {
	Text   string `json:"text"`
	Silent bool   `json:"silent"`
}

func Path(dataDir, academy, note string) string {
	return filepath.Join(dataDir, "audio", academy, note)
}

func clipType(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte{0x1A, 0x45, 0xDF, 0xA3}):
		return "audio/webm"
	case bytes.HasPrefix(b, []byte("OggS")):
		return "audio/ogg"
	case len(b) > 12 && string(b[4:8]) == "ftyp":
		return "audio/mp4"
	case len(b) > 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WAVE":
		return "audio/wav"
	}
	return ""
}

func readClip(c *web.Context) ([]byte, string, error) {
	clip, err := io.ReadAll(http.MaxBytesReader(c.W, c.R.Body, maxClip))
	if err != nil {
		return nil, "", &web.Error{Status: http.StatusRequestEntityTooLarge, Code: "too_large", Message: "This recording is too large."}
	}
	kind := clipType(clip)
	if kind == "" {
		return nil, "", web.Invalid("bad_audio", "This recording couldn't be read.")
	}
	return clip, kind, nil
}

func (s *Service) upload(c *web.Context) (any, error) {
	n, err := s.own(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	if n.Status == "recorded" {
		clip, kind, err := readClip(c)
		if err != nil {
			return nil, err
		}
		if err := save(Path(s.Config.DataDir, n.AcademyID, n.ID), clip); err != nil {
			return nil, err
		}
		if err := s.Store.Tx(c, func(q *db.Queries) error {
			if err := q.SetNoteAudio(c, db.SetNoteAudioParams{AudioType: kind, ID: n.ID, AcademyID: n.AcademyID}); err != nil {
				return err
			}
			return s.queue(c, q, n.ID)
		}); err != nil {
			return nil, err
		}
		s.Jobs.Wake()
	}
	return s.view(c, s.Store.Q(), n.ID)
}

func save(path string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	part := path + ".part"
	if err := os.WriteFile(part, body, 0o600); err != nil {
		return err
	}
	return os.Rename(part, path)
}

func (s *Service) queue(ctx context.Context, q *db.Queries, note string) error {
	return s.Jobs.Add(ctx, q, transcribeJob, note, transcribePayload{note}, s.Now())
}

func (s *Service) retry(c *web.Context) (any, error) {
	n, err := s.own(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	if n.Status != "transcription_failed" || !n.HasAudio {
		return nil, web.Conflict("nothing_to_retry", "This note has nothing to retry.")
	}
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		if _, err := q.SetNoteStatus(c, db.SetNoteStatusParams{Status: "uploaded", ID: n.ID}); err != nil {
			return err
		}
		return s.queue(c, q, n.ID)
	}); err != nil {
		return nil, err
	}
	s.Jobs.Wake()
	return s.view(c, s.Store.Q(), n.ID)
}

func (s *Service) transcribe(ctx context.Context, payload raw.JSON) error {
	var job transcribePayload
	if err := payload.Into(&job); err != nil {
		return err
	}
	n, err := s.Store.Q().GetAnyNote(ctx, job.Note)
	if store.Missing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if claimed, err := s.mark(ctx, n.ID, "transcribing", ""); err != nil || !claimed {
		return err
	}
	clip, err := os.ReadFile(Path(s.Config.DataDir, n.AcademyID, n.ID))
	if err != nil {
		return err
	}
	heard, err := s.Speech.Transcribe(ctx, clip)
	if err != nil {
		return err
	}
	if heard.Silent {
		_, err := s.mark(ctx, n.ID, "transcription_failed", nothingHeard)
		return err
	}
	return s.Store.Tx(ctx, func(q *db.Queries) error {
		m, err := s.matcher(ctx, q, n.AcademyID, n.Sport)
		if err != nil {
			return err
		}
		found := m.Match(heard.Text)
		p := db.SetNoteTextParams{Transcript: heard.Text, Candidates: raw.Of(found.Candidates), ID: n.ID}
		if found.Chosen != nil {
			p.Skill, p.Direction = found.Chosen.Skill, found.Chosen.Direction
		}
		_, err = q.SetNoteText(ctx, p)
		return err
	})
}

func (s *Service) mark(ctx context.Context, note, status, problem string) (changed bool, err error) {
	err = s.Store.Tx(ctx, func(q *db.Queries) error {
		n, err := q.SetNoteStatus(ctx, db.SetNoteStatusParams{Status: status, Problem: problem, ID: note})
		changed = n > 0
		return err
	})
	return changed, err
}

func (s *Service) giveUp(ctx context.Context, payload raw.JSON, _ error) error {
	var job transcribePayload
	if err := payload.Into(&job); err != nil {
		return err
	}
	_, err := s.mark(ctx, job.Note, "transcription_failed", noModel)
	return err
}

func (s *Service) transcribeNow(c *web.Context) (any, error) {
	if err := s.recording(); err != nil {
		return nil, err
	}
	clip, _, err := readClip(c)
	if err != nil {
		return nil, err
	}
	heard, err := s.Speech.Transcribe(c, clip)
	if err != nil {
		s.Log.Error("comment transcription failed", "error", err)
		return nil, &web.Error{
			Status:  http.StatusServiceUnavailable,
			Code:    "speech_unavailable",
			Message: "Voice typing isn't available right now. Type the comment instead.",
		}
	}
	return Transcript(heard), nil
}

func (s *Service) audio(c *web.Context) (any, error) {
	q := s.Store.Q()
	n, err := q.GetAnyNote(c, c.Path("note"))
	if err != nil {
		return nil, err
	}
	if n.CoachID != c.Viewer.PersonID {
		if err := received(c, q, n); err != nil && !s.staffMayHear(c, q, n) {
			return nil, err
		}
	} else if _, roles, err := access.Roles(c, q, c.Viewer.PersonID, n.AcademyID); err != nil || !roles.Staff() {
		return nil, web.Forbidden()
	}
	if !n.HasAudio {
		return nil, web.NotFound()
	}
	c.W.Header().Set("Cache-Control", "private, no-store")
	body, err := os.ReadFile(Path(s.Config.DataDir, n.AcademyID, n.ID))
	if errors.Is(err, os.ErrNotExist) {
		return nil, web.NotFound()
	}
	return web.File{Type: n.AudioType, Body: body}, err
}

func (s *Service) staffMayHear(c *web.Context, q *db.Queries, n db.VoiceNote) bool {
	a, roles, err := access.Roles(c, q, c.Viewer.PersonID, n.AcademyID)
	if err != nil || !roles.Staff() || n.Status != confirmed {
		return false
	}
	c.Academy, c.Roles = a, roles
	to, err := q.NoteRecipients(c, db.NoteRecipientsParams{NoteID: n.ID, AcademyID: a.ID})
	if err != nil {
		return false
	}
	for _, r := range to {
		if r.PersonID != c.Viewer.PersonID && access.Student(c, q, r.PersonID) == nil {
			return true
		}
	}
	return false
}

func (s *Service) remove(c *web.Context) (any, error) {
	n, err := s.own(c, s.Store.Q())
	if err != nil {
		return nil, err
	}
	if err := s.Store.Tx(c, func(q *db.Queries) error {
		return q.DeleteNote(c, db.DeleteNoteParams{DeletedAt: store.Stamp(c.Now), ID: n.ID, AcademyID: n.AcademyID})
	}); err != nil {
		return nil, err
	}
	return nil, discard(Path(s.Config.DataDir, n.AcademyID, n.ID))
}

func discard(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (s *Service) expire(ctx context.Context) error {
	old, err := s.Store.Q().ExpiredAudio(ctx, db.ExpiredAudioParams{Now: store.Stamp(s.Now()), Most: int64(s.Config.AudioRetentionDays)})
	if err != nil {
		return err
	}
	for _, n := range old {
		if err := discard(Path(s.Config.DataDir, n.AcademyID, n.ID)); err != nil {
			return err
		}
		if err := s.Store.Tx(ctx, func(q *db.Queries) error { return q.DropNoteAudio(ctx, n.ID) }); err != nil {
			return err
		}
	}
	return nil
}
