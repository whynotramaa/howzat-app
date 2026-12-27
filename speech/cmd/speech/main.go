package main

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/whynotramaa/howzat-app/speech/internal/model"
	"github.com/whynotramaa/howzat-app/speech/internal/service"
)

const (
	threads       = 2
	spokenThreads = 3
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("process", "speech")
	if err := run(log); err != nil {
		log.Error("stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	models := filepath.Join(cmp.Or(os.Getenv("DATA_DIR"), "/data"), "models")
	dir := cmp.Or(os.Getenv("SPEECH_MODEL_DIR"), filepath.Join(models, "speech"))
	voiceDir := cmp.Or(os.Getenv("COMMENTARY_VOICE_DIR"), filepath.Join(models, "commentary"))

	var engine service.Transcriber
	loaded, err := model.Open(dir, threads)
	switch {
	case errors.Is(err, os.ErrNotExist):
		log.Warn("no speech model, notes need a tag by hand", "dir", dir)
	case err != nil:
		return err
	default:
		defer loaded.Close()
		engine = loaded
	}

	var speaker service.Speaker
	commentator, err := model.OpenCommentator(voiceDir, spokenThreads)
	switch {
	case errors.Is(err, os.ErrNotExist):
		log.Warn("no commentary voice, phones use their own", "dir", voiceDir)
	case err != nil:
		return err
	default:
		defer commentator.Close()
		speaker = commentator
	}

	srv := &http.Server{Addr: cmp.Or(os.Getenv("SPEECH_ADDR"), "127.0.0.1:3002"), Handler: service.New(engine, speaker, log), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		limit, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(limit)
	}()
	log.Info("listening", "addr", srv.Addr, "model", engine != nil, "speaker", speaker != nil)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
