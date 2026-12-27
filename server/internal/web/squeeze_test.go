package web

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSqueeze(t *testing.T) {
	long := strings.Repeat("runs ", 400)
	for name, c := range map[string]struct {
		accept, kind, body string
		status             int
		zipped             bool
	}{
		"long answers are zipped":         {"gzip, br", "application/json", long, 201, true},
		"short answers are left alone":    {"gzip", "application/json", "{}", 200, false},
		"empty answers keep their status": {"gzip", "", "", 204, false},
		"other files are left alone":      {"gzip", "audio/mp4", long, 200, false},
		"older clients get plain text":    {"", "application/json", long, 200, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := Squeeze(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if c.kind != "" {
					w.Header().Set("Content-Type", c.kind)
				}
				w.WriteHeader(c.status)
				if c.body != "" {
					_, _ = io.WriteString(w, c.body)
				}
			}))
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Accept-Encoding", c.accept)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			var body io.Reader = w.Body
			if zipped := w.Header().Get("Content-Encoding") == "gzip"; zipped != c.zipped {
				t.Fatalf("zipped = %v", zipped)
			}
			if c.zipped {
				var err error
				if body, err = gzip.NewReader(w.Body); err != nil {
					t.Fatal(err)
				}
			}
			got, err := io.ReadAll(body)
			if err != nil || string(got) != c.body || w.Code != c.status {
				t.Fatalf("status %d, %d bytes, %v", w.Code, len(got), err)
			}
		})
	}
}
