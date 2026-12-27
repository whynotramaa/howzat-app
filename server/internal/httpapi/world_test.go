package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/api"
	"github.com/whynotramaa/howzat-app/server/internal/config"
	"github.com/whynotramaa/howzat-app/server/internal/identity"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type world struct {
	*Server
	t        *testing.T
	now      time.Time
	upstream *httptest.Server
	deleted  []string
	key      int
	hearing  *ears
}

func (w *world) Verify(_ context.Context, token string) (string, error) {
	if token == "" || token == "bad" {
		return "", errors.New("bad token")
	}
	return token, nil
}

func (w *world) Email(_ context.Context, userID string) (string, error) {
	return userID + "@example.com", nil
}

func (w *world) Delete(_ context.Context, userID string) error {
	w.deleted = append(w.deleted, userID)
	return nil
}

func newWorld(t *testing.T) *world {
	t.Helper()
	return newWorldWith(t, map[string]string{"VOICE_NOTES": "true"})
}

func newWorldWith(t *testing.T, extra map[string]string) *world {
	t.Helper()
	w := &world{t: t, now: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)}
	w.upstream = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, r.URL.Path) }))
	t.Cleanup(w.upstream.Close)
	web := t.TempDir()
	if err := os.WriteFile(filepath.Join(web, "index.html"), []byte("shell<title>Howzat</title>"), 0o600); err != nil {
		t.Fatal(err)
	}
	vars := map[string]string{
		"DATA_DIR": t.TempDir(), "WEB_DIR": web, "AUTH_URL": w.upstream.URL, "SPEECH_URL": w.upstream.URL,
		"BETTER_AUTH_SECRET": "test-secret", "TICK_SECRET": "tick", "ADMIN_USER_IDS": "root",
	}
	maps.Copy(vars, extra)
	cfg, err := config.Load(func(k string) string { return vars[k] })
	if err != nil {
		t.Fatal(err)
	}
	s, err := store.Open(t.Context(), cfg.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	d, err := NewDeps(cfg, s, slog.New(slog.DiscardHandler), func() time.Time { return w.now })
	if err != nil {
		t.Fatal(err)
	}
	w.hearing = &ears{}
	d.Speech = w.hearing
	w.Server = New(d, w, w)
	return w
}

type reply struct {
	*httptest.ResponseRecorder
	w *world
}

func (w *world) send(user, method, path string, body any, headers ...string) reply {
	w.t.Helper()
	var in io.Reader
	switch b := body.(type) {
	case nil:
	case []byte:
		in = bytes.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			w.t.Fatal(err)
		}
		in = bytes.NewReader(raw)
	}
	r := httptest.NewRequest(method, "/api/v1"+path, in)
	if user != "" {
		r.Header.Set("Authorization", "Bearer "+user)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	w.Handler.ServeHTTP(rec, r)
	return reply{rec, w}
}

func (r reply) want(status int) reply {
	r.w.t.Helper()
	if r.Code != status {
		r.w.t.Fatalf("got %d, want %d: %s", r.Code, status, strings.TrimSpace(r.Body.String()))
	}
	return r
}

func (r reply) code() string {
	var e api.ErrorResponse
	_ = json.Unmarshal(r.Body.Bytes(), &e)
	return e.Error.Code
}

func (r reply) wantCode(status int, code string) {
	r.w.t.Helper()
	if r.want(status); r.code() != code {
		r.w.t.Fatalf("got code %q, want %q", r.code(), code)
	}
}

func into[T any](r reply) T {
	r.w.t.Helper()
	if r.Code != http.StatusOK {
		r.w.t.Fatalf("got %d: %s", r.Code, strings.TrimSpace(r.Body.String()))
	}
	var out T
	if err := json.Unmarshal(r.Body.Bytes(), &out); err != nil {
		r.w.t.Fatalf("%v: %s", err, r.Body)
	}
	return out
}

type obj = map[string]any

func (w *world) join(user, name, birth string) string {
	w.t.Helper()
	me := into[identity.Me](w.send(user, "PATCH", "/me", obj{"name": name, "birth_date": birth}))
	return me.Person.ID
}

type club struct {
	*world
	id       string
	head     string
	coach    string
	batchA   string
	batchB   string
	asha     string
	bo       string
	coachB   string
	outsider string
}

func newClub(t *testing.T, sport string) *club {
	t.Helper()
	w := newWorld(t)
	c := &club{world: w}
	c.head = w.join("head", "Hari Head", "1980-01-01")
	c.coach = w.join("coach", "Chitra Coach", "1985-01-01")
	c.coachB = w.join("coachb", "Bala Coach", "1986-01-01")
	c.outsider = w.join("outsider", "Omar Outsider", "1987-01-01")
	c.id = into[db.Academy](w.send("head", "POST", "/academies", obj{
		"name":     "Tigers",
		"city":     "Pune",
		"sport":    sport,
		"timezone": "Asia/Kolkata",
		"currency": "INR",
	})).ID
	c.batchA = c.batch("Under 14")
	c.batchB = c.batch("Seniors")
	c.hire("coach", c.batchA)
	c.hire("coachb", c.batchB)
	c.asha = c.student("asha", "Asha Patil", "2013-05-31", c.batchA)
	c.bo = c.student("bo", "Bo Iyer", "2000-02-01", c.batchB)
	return c
}

func (c *club) at(path string) string { return "/academies/" + c.id + path }

func (c *club) batch(name string) string {
	c.t.Helper()
	return into[db.Batch](c.send("head", "POST", c.at("/batches"), obj{"name": name})).ID
}

func (c *club) hire(user, batch string) {
	c.t.Helper()
	link := into[obj](c.send("head", "POST", c.at("/invites"), obj{"batches": []string{batch}}))["link"].(string)
	into[obj](c.send(user, "POST", "/invites/"+link[strings.LastIndex(link, "/")+1:], nil))
}

func (c *club) student(user, name, birth, batch string) string {
	c.t.Helper()
	id := into[obj](c.send("head", "POST", c.at("/people"), obj{
		"name":           name,
		"birth_date":     birth,
		"batches":        []string{batch},
		"guardian_name":  "Guardian",
		"guardian_email": "g@example.com",
	}))["id"].(string)
	code := into[obj](c.send("head", "POST", c.at("/people/"+id+"/claim-code"), nil))["code"].(string)
	into[obj](c.send(user, "POST", "/claims", obj{"code": code}))
	return id
}

func (c *club) consent(person string) {
	c.t.Helper()
	c.send("head", "PUT", c.at("/people/"+person+"/consent"), obj{"granted": true, "guardian": "Guardian", "signed_on": "2026-12-01"}).want(200)
}
