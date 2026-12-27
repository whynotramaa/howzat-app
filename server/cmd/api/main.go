package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/accounts"
	"github.com/whynotramaa/howzat-app/server/internal/config"
	"github.com/whynotramaa/howzat-app/server/internal/httpapi"
	"github.com/whynotramaa/howzat-app/server/internal/store"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return err
	}
	for _, f := range cfg.Features {
		if !f.Enabled {
			log.Warn("feature disabled", "feature", f.Name, "missing", f.Missing)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	db, err := store.Open(ctx, cfg.DataDir)
	if err != nil {
		return err
	}
	defer db.Close()
	deps, err := httpapi.NewDeps(cfg, db, log, time.Now)
	if err != nil {
		return err
	}
	tokens := access.NewJWKS(cfg.AuthURL.JoinPath("api", "auth", "jwks").String(), cfg.AppURL.String(), time.Now)
	api := httpapi.New(deps, tokens, accounts.New(cfg.AuthURL, cfg.InternalKey()))
	working := make(chan struct{})
	go func() {
		defer close(working)
		deps.Jobs.Start(ctx)
	}()
	defer func() { <-working }()

	srv := &http.Server{Addr: cfg.Addr, Handler: api.Handler, ReadHeaderTimeout: 10 * time.Second, BaseContext: func(net.Listener) context.Context { return ctx }}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	log.Info("api listening", "addr", cfg.Addr)

	select {
	case err := <-failed:
		stop()
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
