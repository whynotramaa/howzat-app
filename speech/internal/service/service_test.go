package service

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
	New(engine, nil, slog.New(slog.DiscardHandler)).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/transcribe", bytes.NewReader(body)))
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

type tone struct{}

func (tone) Say(context.Context, string) ([]float32, int, error) {
	out := make([]float32, 24000)
	for i := range out {
		out[i] = float32(math.Sin(float64(i)/20)) / 4
	}
	return out, 24000, nil
}

func say(speaker Speaker, line string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	New(nil, speaker, slog.New(slog.DiscardHandler)).ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/say", strings.NewReader(line)))
	return w
}

func TestLinesAreSpoken(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg isn't here")
	}
	if w := say(tone{}, "Four!"); w.Code != 200 || w.Header().Get("Content-Type") != "audio/mpeg" || w.Body.Len() < 4000 {
		t.Errorf("a line gave %d, %d bytes", w.Code, w.Body.Len())
	}
	if w := say(tone{}, strings.Repeat("long ", 200)); w.Code != 413 {
		t.Errorf("a long line gave %d", w.Code)
	}
	if w := say(nil, "Four!"); w.Code != 503 {
		t.Errorf("no voice gave %d", w.Code)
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
