package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/whynotramaa/howzat-app/server/api"
	"github.com/whynotramaa/howzat-app/server/internal/config"
)

func setup(t *testing.T) (http.Handler, *httptest.Server) {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.URL.Path)
	}))
	t.Cleanup(upstream.Close)

	web := t.TempDir()
	if err := os.WriteFile(filepath.Join(web, "index.html"), []byte("shell"), 0o600); err != nil {
		t.Fatal(err)
	}
	vars := map[string]string{"DATA_DIR": t.TempDir(), "WEB_DIR": web, "AUTH_URL": upstream.URL, "SPEECH_URL": upstream.URL}
	cfg, err := config.Load(func(k string) string { return vars[k] })
	if err != nil {
		t.Fatal(err)
	}
	return New(cfg, slog.New(slog.DiscardHandler)), upstream
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestReadyzFollowsDependencies(t *testing.T) {
	h, upstream := setup(t)
	if w := get(h, "/readyz"); w.Code != http.StatusOK {
		t.Fatalf("got %d: %s", w.Code, w.Body)
	}
	upstream.Close()
	if w := get(h, "/readyz"); w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d with services down", w.Code)
	}
	if w := get(h, "/healthz"); w.Code != http.StatusOK {
		t.Fatalf("healthz got %d", w.Code)
	}
}

func TestAppInfoMarksDisabledSports(t *testing.T) {
	h, _ := setup(t)
	var info api.AppInfo
	if err := json.Unmarshal(get(h, "/api/v1/app").Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"cricket": true, "football": true, "basketball": false, "volleyball": false}
	if len(info.Sports) != len(want) {
		t.Fatalf("got %v", info.Sports)
	}
	for _, s := range info.Sports {
		if s.Enabled != want[s.ID] {
			t.Errorf("%s enabled = %v", s.ID, s.Enabled)
		}
	}
}

func TestRouting(t *testing.T) {
	h, upstream := setup(t)
	if w := get(h, "/api/auth/session"); w.Body.String() != "/api/auth/session" {
		t.Errorf("auth proxy got %q", w.Body)
	}
	if w := get(h, "/squad"); w.Body.String() != "shell" {
		t.Errorf("app route got %q", w.Body)
	}
	if w := get(h, "/assets/missing.js"); w.Code != http.StatusNotFound {
		t.Errorf("missing asset got %d", w.Code)
	}
	var body api.ErrorResponse
	w := get(h, "/api/v1/missing")
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusNotFound || body.Error.Code != "not_found" {
		t.Errorf("missing endpoint got %d %+v %v", w.Code, body, err)
	}
	upstream.Close()
	if w := get(h, "/api/auth/session"); w.Code != http.StatusBadGateway {
		t.Errorf("auth down got %d", w.Code)
	}
}
