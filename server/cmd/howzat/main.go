package main

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/backup"
	"github.com/whynotramaa/howzat-app/server/internal/config"
	"github.com/whynotramaa/howzat-app/server/internal/httpapi"
	"github.com/whynotramaa/howzat-app/server/internal/store"
)

const usage = `Usage:
  howzat backup-keys                   make a key pair for encrypted backups
  howzat push-keys                     make a key pair for push notifications
  howzat restore -to DIR [-copy NAME]  bring back the newest copy, or a named one
  howzat rebuild                       rebuild every stat from its events and compare`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "backup-keys":
		return backupKeys()
	case "push-keys":
		return pushKeys()
	case "restore":
		return restore(ctx, args[1:])
	case "rebuild":
		return rebuild(ctx)
	}
	return errors.New(usage)
}

func backupKeys() error {
	public, private, err := backup.NewKeys()
	if err != nil {
		return err
	}
	fmt.Printf("BACKUP_PUBLIC_KEY=%s\nBACKUP_PRIVATE_KEY=%s\n", public, private)
	fmt.Fprintln(os.Stderr, "Set only the public key on the server. Keep the private key safe and off the server.")
	return nil
}

func pushKeys() error {
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	encode := base64.RawURLEncoding.EncodeToString
	fmt.Printf("VAPID_PUBLIC_KEY=%s\nVAPID_PRIVATE_KEY=%s\n", encode(key.PublicKey().Bytes()), encode(key.Bytes()))
	return nil
}

func restore(ctx context.Context, args []string) error {
	set := flag.NewFlagSet("restore", flag.ContinueOnError)
	to := set.String("to", "", "empty folder to restore into")
	name := set.String("copy", "", "copy to restore, newest by default")
	if err := set.Parse(args); err != nil {
		return err
	}
	key := os.Getenv("BACKUP_PRIVATE_KEY")
	if *to == "" || key == "" {
		return errors.New("-to and BACKUP_PRIVATE_KEY are required")
	}
	bucket, err := backup.OpenBucket(os.Getenv)
	if err != nil {
		return err
	}
	which, err := backup.Restore(ctx, bucket, key, *to, *name)
	if err != nil {
		return err
	}
	fmt.Printf("Restored %s into %s\n", which, *to)
	return nil
}

func rebuild(ctx context.Context) error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	s, err := store.Open(ctx, cfg.DataDir)
	if err != nil {
		return err
	}
	defer s.Close()
	deps, err := httpapi.NewDeps(cfg, s, slog.New(slog.DiscardHandler), time.Now)
	if err != nil {
		return err
	}
	changed, err := httpapi.New(deps, nil, nil).Stats.RebuildAndCompare(ctx)
	if err != nil {
		return err
	}
	for _, key := range changed {
		fmt.Println(key)
	}
	fmt.Printf("%d differences\n", len(changed))
	if len(changed) > 0 {
		return errors.New("the saved stats did not match their events. They are correct now")
	}
	return nil
}
