package notify

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"crypto/ecdsa"
	"crypto/elliptic"

	"github.com/whynotramaa/howzat-app/server/internal/jobs"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const phone = "https://fcm.googleapis.com/fcm/send/phone"

type outside struct {
	*Service
	t      *testing.T
	at     time.Time
	jobs   *jobs.Runner
	status int
	calls  []*http.Request
	bodies [][]byte
	key    *ecdh.PrivateKey
}

func (o *outside) RoundTrip(r *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	o.calls, o.bodies = append(o.calls, r), append(o.bodies, body)
	if o.status == 0 {
		return nil, errors.New("no connection")
	}
	return &http.Response{StatusCode: o.status, Body: http.NoBody, Request: r}, nil
}

func newOutside(t *testing.T) *outside {
	t.Helper()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	s, err := store.Open(t.Context(), t.TempDir())
	check(err)
	t.Cleanup(func() { _ = s.Close() })
	o := &outside{t: t, at: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC), status: http.StatusCreated}
	clock := func() time.Time { return o.at }
	signing, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	check(err)
	private, err := signing.Bytes()
	check(err)
	public, err := signing.PublicKey.Bytes()
	check(err)
	enc := base64.RawURLEncoding.EncodeToString
	push, err := NewPusher(enc(public), enc(private), "mailto:hello@howzat.test", clock)
	check(err)
	mail := NewMailer("secret", "Howzat <hello@howzat.test>")
	push.client.Transport, mail.client.Transport = o, o
	log := slog.New(slog.DiscardHandler)
	o.jobs = jobs.New(s, log, clock)
	o.Service = New(s, o.jobs, push, mail, log, clock)
	o.key, err = ecdh.P256().GenerateKey(rand.Reader)
	check(err)
	o.tx(func(q *db.Queries) error {
		for id, birth := range map[string]string{"adult": "1990-01-01", "child": "2014-01-01"} {
			if err := q.InsertPerson(t.Context(), db.InsertPersonParams{ID: id, Name: id, BirthDate: birth, CreatedAt: store.Stamp(o.at)}); err != nil {
				return err
			}
		}
		return nil
	})
	return o
}

func (o *outside) tx(run func(q *db.Queries) error) {
	o.t.Helper()
	if err := o.store.Tx(o.t.Context(), run); err != nil {
		o.t.Fatal(err)
	}
}

func (o *outside) subscribe(person string) {
	o.t.Helper()
	o.tx(func(q *db.Queries) error {
		return q.PutPushSubscription(o.t.Context(), db.PutPushSubscriptionParams{
			Endpoint: phone, PersonID: person, P256dh: base64.RawURLEncoding.EncodeToString(o.key.PublicKey().Bytes()),
			Auth: base64.RawURLEncoding.EncodeToString(make([]byte, 16)), CreatedAt: store.Stamp(o.at),
		})
	})
}

func (o *outside) send(m Message) {
	o.t.Helper()
	m.Academy = db.Academy{Timezone: "Asia/Kolkata"}
	o.tx(func(q *db.Queries) error { return o.Send(o.t.Context(), q, m) })
}

func (o *outside) after(d time.Duration, calls int) {
	o.t.Helper()
	o.at = o.at.Add(d)
	o.jobs.RunDue(o.t.Context())
	if len(o.calls) != calls {
		o.t.Fatalf("%d calls, want %d", len(o.calls), calls)
	}
}

func (o *outside) open(body []byte) map[string]string {
	o.t.Helper()
	salt, public, sealed := body[:16], body[21:86], body[86:]
	sender, err := ecdh.P256().NewPublicKey(public)
	if err != nil {
		o.t.Fatal(err)
	}
	shared, err := o.key.ECDH(sender)
	if err != nil {
		o.t.Fatal(err)
	}
	ikm, _ := hkdf.Key(sha256.New, shared, make([]byte, 16), "WebPush: info\x00"+string(o.key.PublicKey().Bytes())+string(public), 32)
	key, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	block, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(block)
	text, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		o.t.Fatal(err)
	}
	var m map[string]string
	if err := json.Unmarshal(text[:len(text)-1], &m); err != nil {
		o.t.Fatal(err)
	}
	return m
}

func TestPushReachesThePhone(t *testing.T) {
	t.Parallel()
	for person, want := range map[string]string{"adult": "Footwork, needs work", "child": "New coach note"} {
		o := newOutside(t)
		o.subscribe(person)
		m := Message{People: []string{person}, Kind: Note, Title: "Footwork, needs work", Link: "/progress/notes", Dedupe: "note/1"}
		o.send(m)
		o.send(m)
		o.after(0, 1)
		if got := o.open(o.bodies[0]); got["title"] != want || got["link"] != "/progress/notes" {
			t.Errorf("%s got %v", person, got)
		}
		if auth := o.calls[0].Header.Get("Authorization"); !strings.HasPrefix(auth, "vapid t=") {
			t.Errorf("signed with %q", auth)
		}
	}
}

func TestPushWaitsForMorningUnlessUrgent(t *testing.T) {
	t.Parallel()
	o := newOutside(t)
	o.subscribe("adult")
	o.at = time.Date(2026, 12, 22, 16, 0, 0, 0, time.UTC)
	o.send(Message{People: []string{"adult"}, Kind: Result, Title: "Tigers won", Dedupe: "1"})
	o.after(0, 0)
	o.send(Message{People: []string{"adult"}, Kind: Change, Title: "Nets is cancelled", Dedupe: "2", Urgent: true})
	o.after(0, 1)
	o.after(9*time.Hour+29*time.Minute, 1)
	o.after(time.Minute, 2)
}

func TestMutedKindsStayInTheInbox(t *testing.T) {
	t.Parallel()
	o := newOutside(t)
	o.subscribe("adult")
	o.tx(func(q *db.Queries) error {
		return q.Mute(t.Context(), db.MuteParams{PersonID: "adult", Kind: string(Change)})
	})
	o.send(Message{People: []string{"adult"}, Kind: Change, Title: "Nets has moved", Dedupe: "1"})
	o.after(0, 0)
	o.send(Message{People: []string{"adult"}, Kind: Change, Title: "Nets is cancelled", Dedupe: "2", Urgent: true})
	o.after(0, 1)
	rows, err := o.store.Q().ListNotifications(t.Context(), db.ListNotificationsParams{PersonID: "adult", Most: 10})
	if err != nil || len(rows) != 2 {
		t.Fatalf("%d rows, %v", len(rows), err)
	}
}

func TestPushRetriesAndForgetsLostPhones(t *testing.T) {
	t.Parallel()
	o := newOutside(t)
	o.subscribe("adult")
	o.status = 0
	o.send(Message{People: []string{"adult"}, Kind: Note, Title: "Note", Dedupe: "1"})
	o.after(0, 1)
	o.status = http.StatusGone
	o.after(time.Hour, 2)
	left, err := o.store.Q().ListPushSubscriptions(t.Context(), "adult")
	if err != nil || len(left) != 0 {
		t.Fatalf("%d subscriptions left, %v", len(left), err)
	}
	o.send(Message{People: []string{"adult"}, Kind: Note, Title: "Note", Dedupe: "2"})
	o.after(0, 2)
}

func TestNotesCloseTogetherBecomeOne(t *testing.T) {
	t.Parallel()
	o := newOutside(t)
	o.subscribe("adult")
	note := func(key string) {
		o.send(Message{People: []string{"adult"}, Kind: Note, Title: "Footwork", Dedupe: key, Combine: func(n int) string { return plural(n) }})
	}
	note("1")
	o.after(4*time.Minute, 1)
	note("2")
	note("3")
	o.after(time.Minute, 1)
	o.after(20*time.Minute, 1)
	note("4")
	o.after(0, 2)
	rows, err := o.store.Q().ListNotifications(t.Context(), db.ListNotificationsParams{PersonID: "adult", Most: 10})
	if err != nil || len(rows) != 2 || rows[1].Title != "3 notes" {
		t.Fatalf("%+v, %v", rows, err)
	}
}

func plural(n int) string { return string(rune('0'+n)) + " notes" }

func (o *outside) mailed() (subjects []string) {
	for i, r := range o.calls {
		var m struct{ Subject string }
		if r.URL.Host == "api.resend.com" && json.Unmarshal(o.bodies[i], &m) == nil {
			subjects = append(subjects, m.Subject)
		}
	}
	return subjects
}

func TestImportantEmailsGoFirstAndTheRestWaitForTomorrow(t *testing.T) {
	t.Parallel()
	o := newOutside(t)
	o.tx(func(q *db.Queries) error {
		for range perDay {
			if err := o.QueueEmail(t.Context(), q, Email{Priority: Reports, To: "a@example.com", Subject: "Report", Body: "<b>"}); err != nil {
				return err
			}
		}
		return o.QueueEmail(t.Context(), q, Email{Priority: Security, To: "b@example.com", Subject: "Reset", Link: "https://howzat.test/r"})
	})
	o.after(0, perDay)
	if got := o.mailed(); got[0] != "Reset" {
		t.Fatalf("%s went first", got[0])
	}
	if !strings.Contains(string(o.bodies[1]), `\u0026lt;b\u0026gt;`) {
		t.Errorf("body isn't escaped: %s", o.bodies[1])
	}
	o.after(time.Hour, perDay)
	o.after(13*time.Hour, perDay+1)
}

func TestEmailLeavesAtOnce(t *testing.T) {
	t.Parallel()
	o := newOutside(t)
	for sent, subject := range []string{"Confirm", "Reset"} {
		o.tx(func(q *db.Queries) error {
			return o.QueueEmail(t.Context(), q, Email{Priority: Security, To: "a@example.com", Subject: subject})
		})
		o.after(time.Second, sent+1)
	}
}

func TestFailedEmailIsTriedAgainThenGivenUp(t *testing.T) {
	t.Parallel()
	o := newOutside(t)
	o.status = http.StatusInternalServerError
	o.tx(func(q *db.Queries) error {
		return o.QueueEmail(t.Context(), q, Email{Priority: Invite, To: "a@example.com", Subject: "Invite"})
	})
	o.after(0, 1)
	for try := 2; try <= emailTries; try++ {
		o.after(time.Hour, try)
	}
	o.after(time.Hour, emailTries)
}

func TestQuietHours(t *testing.T) {
	const zone = "Asia/Kolkata"
	at := func(text string) time.Time {
		v, err := time.Parse(time.RFC3339, text+"+05:30")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for start, want := range map[string]string{
		"2026-12-22T18:00:00": "2026-12-22T16:00:00",
		"2026-12-22T07:30:00": "2026-12-21T19:00:00",
		"2026-12-22T08:30:00": "2026-12-22T07:00:00",
	} {
		if got := ReminderAt(at(start), zone); !got.Equal(at(want)) {
			t.Errorf("%s reminded at %s", start, got)
		}
	}
	for sent, want := range map[string]string{
		"2026-12-22T20:59:00": "2026-12-22T20:59:00",
		"2026-12-22T21:00:00": "2026-12-23T07:00:00",
		"2026-12-22T06:59:00": "2026-12-22T07:00:00",
	} {
		if got := afterQuietHours(at(sent), zone); !got.Equal(at(want)) {
			t.Errorf("%s sent at %s", sent, got)
		}
	}
}
