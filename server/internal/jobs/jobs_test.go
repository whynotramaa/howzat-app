package jobs

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type bench struct {
	*Runner
	t   *testing.T
	at  time.Time
	ran int
}

func newBench(t *testing.T) *bench {
	t.Helper()
	s, err := store.Open(t.Context(), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	b := &bench{t: t, at: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)}
	b.Runner = New(s, slog.New(slog.DiscardHandler), func() time.Time { return b.at })
	return b
}

func (b *bench) add(name, dedupe string, due time.Time) {
	b.t.Helper()
	if err := b.store.Tx(b.t.Context(), func(q *db.Queries) error {
		return b.Add(b.t.Context(), q, name, dedupe, struct{}{}, due)
	}); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) after(d time.Duration, want int) {
	b.t.Helper()
	b.at = b.at.Add(d)
	b.RunDue(b.t.Context())
	if b.ran != want {
		b.t.Fatalf("ran %d times, want %d", b.ran, want)
	}
}

func TestFailedJobIsTriedAgainLaterThenGivenUp(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var lost error
	b.On("send", 3, func(context.Context, raw.JSON) error {
		b.ran++
		if b.ran == 2 {
			panic("broken pipe")
		}
		return errors.New("no answer")
	}, func(_ context.Context, _ raw.JSON, cause error) error {
		lost = cause
		return nil
	})
	b.add("send", "one", b.at)
	b.after(0, 1)
	b.after(time.Second, 1)
	b.after(time.Minute, 2)
	b.after(10*time.Second, 2)
	b.after(2*time.Minute, 3)
	b.after(24*time.Hour, 3)
	if lost == nil || lost.Error() != "no answer" {
		t.Fatalf("lost with %v", lost)
	}
}

func TestSameJobWaitsOnceAndOnlyRunsWhenDue(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.On("remind", 1, func(context.Context, raw.JSON) error { b.ran++; return nil }, nil)
	due := b.at.Add(time.Hour)
	b.add("remind", "session", due)
	b.add("remind", "session", due)
	b.after(59*time.Minute, 0)
	b.after(time.Minute, 1)
	b.after(time.Hour, 1)
}

func TestJobCutShortByARestartRunsAgain(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.On("stats", 5, func(context.Context, raw.JSON) error { b.ran++; return nil }, nil)
	b.add("stats", "match", b.at)
	if _, err := b.claim(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.after(0, 0)
	if err := b.store.Tx(t.Context(), func(q *db.Queries) error { return q.RequeueRunningJobs(t.Context()) }); err != nil {
		t.Fatal(err)
	}
	b.after(0, 1)
}

func TestOverdueRoutineRunsOnceThenWaits(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.Every("backup", 24*time.Hour, func(context.Context) error { b.ran++; return nil })
	b.after(0, 1)
	b.after(23*time.Hour, 1)
	b.after(72*time.Hour, 2)
}
