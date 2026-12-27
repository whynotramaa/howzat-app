package analysis

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	callsSpoken = 12
	spokenKept  = 48 * time.Hour
	sayingLimit = 20 * time.Second
)

func (s *Service) spoken(c *web.Context) (any, error) {
	m, _, err := s.matches.See(c)
	if err != nil {
		return nil, err
	}
	return s.speak(c, m, false)
}

func (s *Service) publicSpoken(c *web.Context) (any, error) {
	m, err := s.matches.SeePublic(c)
	if err != nil {
		return nil, err
	}
	return s.speak(c, m, true)
}

func (s *Service) speak(c *web.Context, m db.Match, public bool) (any, error) {
	if !s.Config.Voice {
		return nil, noVoice()
	}
	calls, err := s.call(c, m, public)
	if err != nil {
		return nil, err
	}
	recent := calls[max(0, len(calls)-callsSpoken):]
	at := slices.IndexFunc(recent, func(call engine.Call) bool { return call.EventID == c.Path("event") })
	if at < 0 {
		return nil, web.NotFound()
	}
	clip, err := s.clip(c, recent[at].Aloud)
	if err != nil {
		if c.Err() == nil {
			s.Log.Error("commentary not spoken", "match", m.ID, "error", err)
		}
		return nil, noVoice()
	}
	return web.File{Type: "audio/mpeg", Body: clip}, nil
}

func noVoice() error {
	return web.Conflict("no_voice", "The commentator isn't available right now.")
}

func (s *Service) clip(ctx context.Context, text string) ([]byte, error) {
	sum := sha256.Sum256([]byte(text))
	path := filepath.Join(s.spokenDir(), hex.EncodeToString(sum[:])+".mp3")
	if kept, err := os.ReadFile(path); !errors.Is(err, os.ErrNotExist) {
		return kept, err
	}
	ctx, cancel := context.WithTimeout(ctx, sayingLimit)
	defer cancel()
	select {
	case s.microphone <- struct{}{}:
		defer func() { <-s.microphone }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if kept, err := os.ReadFile(path); !errors.Is(err, os.ErrNotExist) {
		return kept, err
	}
	clip, err := s.Speech.Say(ctx, text)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(s.spokenDir(), 0o700); err != nil {
		return nil, err
	}
	part := path + ".part"
	if err := os.WriteFile(part, clip, 0o600); err != nil {
		return nil, err
	}
	return clip, os.Rename(part, path)
}

func (s *Service) spokenDir() string { return filepath.Join(s.Config.DataDir, "commentary") }

func (s *Service) forgetSpoken(context.Context) error {
	files, err := os.ReadDir(s.spokenDir())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, f := range files {
		info, err := f.Info()
		if err != nil {
			return err
		}
		if s.Now().Sub(info.ModTime()) < spokenKept {
			continue
		}
		if err := os.Remove(filepath.Join(s.spokenDir(), f.Name())); err != nil {
			return err
		}
	}
	return nil
}
