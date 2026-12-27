package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/whynotramaa/howzat-app/speech/internal/audio"
)

const (
	maxClip  = 2 << 20
	maxLine  = 600
	longest  = 90 * time.Second
	clipName = "clip"
	wavName  = "clip.wav"
)

type Transcriber interface {
	Transcribe(ctx context.Context, wavPath string) (string, error)
}

type Speaker interface {
	Say(ctx context.Context, text string) ([]float32, int, error)
}

type Result struct {
	Text   string `json:"text"`
	Silent bool   `json:"silent"`
}

type service struct {
	engine     Transcriber
	speaker    Speaker
	turn       chan struct{}
	microphone chan struct{}
	log        *slog.Logger
}

func New(engine Transcriber, speaker Speaker, log *slog.Logger) http.Handler {
	s := &service{engine: engine, speaker: speaker, turn: make(chan struct{}, 1), microphone: make(chan struct{}, 1), log: log}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		answer(w, http.StatusOK, map[string]bool{"ok": true, "model": engine != nil, "speaker": speaker != nil})
	})
	mux.HandleFunc("POST /transcribe", s.transcribe)
	mux.HandleFunc("POST /say", s.say)
	return mux
}

func (s *service) transcribe(w http.ResponseWriter, r *http.Request) {
	if s.engine == nil {
		answer(w, http.StatusServiceUnavailable, map[string]string{"error": "no model"})
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxClip))
	if err != nil {
		answer(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "clip too large"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), longest)
	defer cancel()
	select {
	case s.turn <- struct{}{}:
		defer func() { <-s.turn }()
	case <-ctx.Done():
		answer(w, http.StatusServiceUnavailable, map[string]string{"error": "busy"})
		return
	}
	started := time.Now()
	out, err := s.run(ctx, body)
	if err != nil {
		s.log.Error("transcription failed", "error", err)
		answer(w, http.StatusUnprocessableEntity, map[string]string{"error": "unreadable clip"})
		return
	}
	s.log.Info("transcribed", "ms", time.Since(started).Milliseconds(), "bytes", len(body), "silent", out.Silent)
	answer(w, http.StatusOK, out)
}

func (s *service) say(w http.ResponseWriter, r *http.Request) {
	if s.speaker == nil {
		answer(w, http.StatusServiceUnavailable, map[string]string{"error": "no speaker"})
		return
	}
	line, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxLine))
	if err != nil {
		answer(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "line too long"})
		return
	}
	ctx := r.Context()
	select {
	case s.microphone <- struct{}{}:
		defer func() { <-s.microphone }()
	case <-ctx.Done():
		return
	}
	started := time.Now()
	samples, rate, err := s.speaker.Say(ctx, string(line))
	var clip []byte
	if err == nil {
		clip, err = audio.MP3(ctx, samples, rate)
	}
	if err != nil {
		s.log.Error("line not spoken", "error", err)
		answer(w, http.StatusUnprocessableEntity, map[string]string{"error": "not spoken"})
		return
	}
	s.log.Info("spoken", "ms", time.Since(started).Milliseconds(), "bytes", len(clip))
	w.Header().Set("Content-Type", "audio/mpeg")
	_, _ = w.Write(clip)
}

func (s *service) run(ctx context.Context, clip []byte) (out Result, err error) {
	dir, err := os.MkdirTemp("", "howzat-clip-")
	if err != nil {
		return out, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	raw, wav := filepath.Join(dir, clipName), filepath.Join(dir, wavName)
	if err := os.WriteFile(raw, clip, 0o600); err != nil {
		return out, err
	}
	if err := audio.Convert(ctx, raw, wav); err != nil {
		return out, err
	}
	if out.Silent, err = audio.Silent(wav); err != nil || out.Silent {
		return out, err
	}
	out.Text, err = s.engine.Transcribe(ctx, wav)
	out.Silent = err == nil && out.Text == ""
	return out, err
}

func answer(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
