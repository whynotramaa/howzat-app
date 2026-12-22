package main

import (
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	addr := os.Getenv("SPEECH_ADDR")
	if addr == "" {
		addr = "127.0.0.1:3002"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true}`)
	})
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Info("speech listening", "addr", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Error("speech stopped", "error", err)
		os.Exit(1)
	}
}
