package service

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/speech/internal/model"
)

type said string

func (s said) Transcribe(context.Context, string) (string, error) { return string(s), nil }

func clip(t *testing.T, source string) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "clip.webm")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", source, "-t", "2", "-c:a", "libopus", path).CombinedOutput(); err != nil {
		t.Skipf("ffmpeg can't make a clip: %s", out)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func post(t *testing.T, engine Transcriber, body []byte) (int, Result) {
	t.Helper()
	w := httptest.NewRecorder()
	New(engine, slog.New(slog.DiscardHandler)).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/transcribe", bytes.NewReader(body)))
	var out Result
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func TestClips(t *testing.T) {
	if code, out := post(t, said("late on the front foot"), clip(t, "sine=frequency=300")); code != 200 || out.Text != "late on the front foot" || out.Silent {
		t.Errorf("voice gave %d %+v", code, out)
	}
	if code, out := post(t, said("made up"), clip(t, "anullsrc=r=16000")); code != 200 || !out.Silent || out.Text != "" {
		t.Errorf("silence gave %d %+v", code, out)
	}
	if code, out := post(t, said("made up"), clip(t, "anoisesrc=amplitude=0.002")); code != 200 || !out.Silent {
		t.Errorf("faint hiss gave %d %+v", code, out)
	}
	if code, _ := post(t, said("x"), []byte("not audio")); code != 422 {
		t.Errorf("rubbish gave %d", code)
	}
	if code, _ := post(t, nil, nil); code != 503 {
		t.Errorf("no model gave %d", code)
	}
}

func TestRealModel(t *testing.T) {
	dir, wav := os.Getenv("SPEECH_TEST_MODEL"), os.Getenv("SPEECH_TEST_WAV")
	if dir == "" || wav == "" {
		t.Skip("set SPEECH_TEST_MODEL and SPEECH_TEST_WAV")
	}
	m, err := model.Open(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer m.Close()
	b, err := os.ReadFile(wav)
	if err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	code, out := post(t, m, b)
	t.Logf("%d in %s: %q", code, time.Since(started), out.Text)
	if code != 200 || out.Text == "" {
		t.Fatalf("got %d %+v", code, out)
	}
}
