package httpapi

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/notes"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type ears struct {
	heard app.Heard
	err   error
	calls int
	said  []string
}

func (e *ears) Transcribe(context.Context, []byte) (app.Heard, error) {
	e.calls++
	return e.heard, e.err
}

func (e *ears) Say(_ context.Context, text string) ([]byte, error) {
	e.said = append(e.said, text)
	return []byte("ID3 " + text), e.err
}

var clip = []byte("OggS and then some sound")

func (c *club) train(batch string, from, to time.Time) {
	c.t.Helper()
	c.send("head", "POST", c.at("/sessions"), obj{"batch_id": batch, "title": "Nets", "starts_at": from, "ends_at": to}).want(200)
}

func (c *club) record(user string, fields obj) string {
	c.t.Helper()
	c.train(c.batchA, c.now, c.now.Add(time.Hour))
	id := uuid.NewV7().String()
	body := obj{"id": id, "duration_ms": 6000, "recorded_at": c.now}
	for k, v := range fields {
		body[k] = v
	}
	c.send(user, "POST", c.at("/notes"), body).want(200)
	c.send(user, "PUT", c.at("/notes/"+id+"/audio"), clip).want(200)
	c.Jobs.RunDue(c.t.Context())
	return id
}

func (c *club) sharedWith(user string) []notes.Shared {
	c.t.Helper()
	return into[[]notes.Shared](c.send(user, "GET", "/me/notes", nil))
}

func TestNoteReachesThePlayerOnlyAfterConfirming(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	*c.hearing = ears{heard: app.Heard{Text: "late on the front foot"}}
	c.train(c.batchA, c.now, c.now.Add(time.Hour))
	c.send("coach", "POST", c.at("/notes"), obj{"id": uuid.NewV7().String(), "people": []string{c.asha}, "recorded_at": c.now}).wantCode(422, "consent_missing")
	c.consent(c.asha)
	c.send("coach", "POST", c.at("/notes"), obj{"id": uuid.NewV7().String(), "people": []string{c.bo}, "recorded_at": c.now}).want(403)

	id := c.record("coach", obj{"people": []string{c.asha}})
	n := into[notes.View](c.send("coach", "GET", c.at("/notes/"+id), nil))
	if n.Status != "needs_review" || n.Skill != "footwork" || n.Direction != "needs_work" {
		t.Fatalf("got %+v", n.VoiceNote)
	}
	if got := c.sharedWith("asha"); len(got) != 0 {
		t.Fatalf("unconfirmed note was shared: %+v", got)
	}
	c.send("asha", "GET", "/notes/"+id+"/audio", nil).want(404)
	c.send("coachb", "GET", "/notes/"+id+"/audio", nil).want(404)
	c.send("head", "GET", "/notes/"+id+"/audio", nil).want(404)
	c.send("coachb", "POST", c.at("/notes/"+id+"/confirm"), obj{"skill": "footwork", "direction": "good"}).want(403)

	c.send("coach", "POST", c.at("/notes/"+id+"/confirm"), obj{"skill": "footwork", "direction": "needs_work", "transcript": "Late on the front foot."}).want(200)
	got := c.sharedWith("asha")
	if len(got) != 1 || got[0].Transcript != "Late on the front foot." || got[0].Coach != "Chitra Coach" {
		t.Fatalf("got %+v", got)
	}
	if n := into[notes.View](c.send("coach", "GET", c.at("/notes/"+id), nil)); n.OriginalTranscript != "late on the front foot" {
		t.Fatalf("original lost: %q", n.OriginalTranscript)
	}
	if body := c.send("asha", "GET", "/notes/"+id+"/audio", nil).want(200); body.Body.String() != string(clip) || body.Header().Get("Content-Type") != "audio/ogg" {
		t.Fatal("wrong clip")
	}
	c.send("head", "GET", "/notes/"+id+"/audio", nil).want(200)
	c.send("bo", "GET", "/notes/"+id+"/audio", nil).want(404)
	c.send("", "GET", "/notes/"+id+"/audio", nil).want(401)
	c.send("asha", "POST", "/notes/"+id+"/understood", nil).want(204)
	if got := c.sharedWith("asha"); got[0].UnderstoodAt == "" {
		t.Fatal("not marked as understood")
	}
	c.send("coach", "POST", c.at("/notes/"+id+"/confirm"), obj{"skill": "footwork", "direction": "needs_work", "private": true}).wantCode(409, "already_shared")
}

func TestPrivateNoteStaysWithTheCoaches(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	*c.hearing = ears{heard: app.Heard{Text: "attitude was poor"}}
	c.consent(c.asha)
	id := c.record("coach", obj{"people": []string{c.asha}, "private": true})
	c.send("coach", "POST", c.at("/notes/"+id+"/confirm"), obj{"skill": "effort", "direction": "needs_work", "private": true}).want(200)
	if len(c.sharedWith("asha")) != 0 {
		t.Fatal("private note was shared")
	}
	c.send("asha", "GET", "/notes/"+id+"/audio", nil).want(404)
	c.send("asha", "POST", "/notes/"+id+"/understood", nil).want(404)
	c.send("asha", "GET", c.at("/people/"+c.asha+"/notes"), nil).want(403)
	if trend := into[[]db.TagTrendRow](c.send("asha", "GET", c.at("/people/"+c.asha+"/tags"), nil)); len(trend) != 0 {
		t.Fatalf("private tag leaked: %+v", trend)
	}
	if seen := into[[]notes.Shared](c.send("head", "GET", c.at("/people/"+c.asha+"/notes"), nil)); len(seen) != 1 || !seen[0].Private {
		t.Fatalf("got %+v", seen)
	}
}

func TestBatchNoteSkipsChildrenWithoutConsent(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	*c.hearing = ears{heard: app.Heard{Text: "really good catching"}}
	c.train(c.batchA, c.now, c.now.Add(time.Hour))
	zed := c.student("zed", "Zed Khan", "2001-01-01", c.batchA)
	id := uuid.NewV7().String()
	body := obj{"id": id, "batch_id": c.batchA, "recorded_at": c.now}
	v := into[notes.View](c.send("coach", "POST", c.at("/notes"), body))
	if len(v.Recipients) != 1 || v.Recipients[0].PersonID != zed || len(v.Skipped) != 1 {
		t.Fatalf("got %+v", v)
	}
	c.send("coach", "POST", c.at("/notes"), body).want(200)
	c.send("coachb", "POST", c.at("/notes"), obj{"id": id, "batch_id": c.batchB, "recorded_at": c.now}).wantCode(409, "bad_note")
}

func TestClipSurvivesFailedTranscription(t *testing.T) {
	t.Parallel()
	c := newClub(t, "football")
	c.consent(c.asha)
	*c.hearing = ears{err: errors.New("speech is down")}
	id := c.record("coach", obj{"people": []string{c.asha}})
	for range 4 {
		c.now = c.now.Add(5 * time.Minute)
		c.Jobs.RunDue(t.Context())
	}
	show := func() notes.View { return into[notes.View](c.send("coach", "GET", c.at("/notes/"+id), nil)) }
	if n := show(); n.Status != "transcription_failed" || !n.HasAudio || c.hearing.calls != 3 {
		t.Fatalf("status %s after %d calls", n.Status, c.hearing.calls)
	}
	c.hearing.err, c.hearing.heard = nil, app.Heard{Silent: true}
	c.send("coach", "POST", c.at("/notes/"+id+"/retry"), nil).want(200)
	c.Jobs.RunDue(t.Context())
	if n := show(); n.Status != "transcription_failed" || n.Problem != "silent" {
		t.Fatalf("got %+v", n.VoiceNote)
	}
	c.send("coach", "POST", c.at("/notes/"+id+"/confirm"), obj{"skill": "passing", "direction": "good"}).want(200)
	if got := c.sharedWith("asha"); len(got) != 1 || !got[0].HasAudio {
		t.Fatalf("got %+v", got)
	}
	c.now = c.now.AddDate(0, 0, 181)
	c.Jobs.RunDue(t.Context())
	if got := c.sharedWith("asha"); len(got) != 1 || got[0].HasAudio || got[0].Skill != "passing" {
		t.Fatalf("old audio: %+v", got)
	}
	c.send("asha", "GET", "/notes/"+id+"/audio", nil).want(404)
}

func TestThreeCorrectionsTeachAPhrase(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	*c.hearing = ears{heard: app.Heard{Text: "the gate is wide open today"}}
	for i := range 3 {
		id := c.record("coach", obj{"people": []string{c.asha}})
		if n := into[notes.View](c.send("coach", "GET", c.at("/notes/"+id), nil)); string(n.Candidates) != "[]" {
			t.Fatalf("note %d already matched %s", i, n.Candidates)
		}
		c.send("coach", "POST", c.at("/notes/"+id+"/confirm"), obj{"skill": "defence", "direction": "needs_work"}).want(200)
	}
	id := c.record("coach", obj{"people": []string{c.asha}})
	if n := into[notes.View](c.send("coach", "GET", c.at("/notes/"+id), nil)); !strings.Contains(string(n.Candidates), "defence") {
		t.Fatalf("not learned: %s", n.Candidates)
	}
}

func TestVoiceIsForCoachesWhileASessionIsOn(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	from, to := c.now.Add(-2*time.Hour), c.now.Add(-time.Hour)
	c.train(c.batchA, from, to)
	at := func(user string, when time.Time, fields obj) reply {
		body := obj{"id": uuid.NewV7().String(), "recorded_at": when}
		for k, v := range fields {
			body[k] = v
		}
		return c.send(user, "POST", c.at("/notes"), body)
	}
	one, all := obj{"people": []string{c.asha}}, obj{"batch_id": c.batchA}
	at("head", from, one).wantCode(403, "coaches_only")
	at("asha", from, one).want(403)
	at("coach", from.Add(-16*time.Minute), one).wantCode(422, "not_training")
	at("coach", to.Add(31*time.Minute), one).wantCode(422, "not_training")
	at("coach", to.Add(31*time.Minute), all).wantCode(422, "not_training")
	at("coach", from.Add(-14*time.Minute), one).want(200)
	at("coach", to.Add(29*time.Minute), one).want(200)
}

func TestBadClipsAreRefused(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.train(c.batchA, c.now, c.now.Add(time.Hour))
	c.consent(c.asha)
	id := uuid.NewV7().String()
	c.send("coach", "POST", c.at("/notes"), obj{"id": id, "people": []string{c.asha}, "recorded_at": c.now}).want(200)
	c.send("coach", "PUT", c.at("/notes/"+id+"/audio"), []byte("<html>")).wantCode(422, "bad_audio")
	c.send("coach", "PUT", c.at("/notes/"+id+"/audio"), append(clip, make([]byte, 2<<20)...)).wantCode(413, "too_large")
}
