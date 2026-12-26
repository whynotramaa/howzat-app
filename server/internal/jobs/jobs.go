package jobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const (
	pollEvery = 15 * time.Second
	stuckFor  = 10 * time.Minute
)

type Handler func(ctx context.Context, payload raw.JSON) error

type kind struct {
	tries int
	run   Handler
	lost  func(ctx context.Context, payload raw.JSON, cause error) error
}

type routine struct {
	name  string
	every time.Duration
	run   func(ctx context.Context) error
}

type Runner struct {
	store    *store.Store
	log      *slog.Logger
	now      func() time.Time
	kinds    map[string]kind
	routines []routine
	wake     chan struct{}
	busy     chan struct{}
}

func New(s *store.Store, log *slog.Logger, now func() time.Time) *Runner {
	return &Runner{store: s, log: log, now: now, kinds: map[string]kind{}, wake: make(chan struct{}, 1), busy: make(chan struct{}, 1)}
}

func (r *Runner) On(name string, tries int, run Handler, lost func(context.Context, raw.JSON, error) error) {
	r.kinds[name] = kind{tries: tries, run: run, lost: lost}
}

func (r *Runner) Every(name string, every time.Duration, run func(context.Context) error) {
	r.routines = append(r.routines, routine{name, every, run})
}

func (r *Runner) Add(ctx context.Context, q *db.Queries, name, dedupe string, payload any, due time.Time) error {
	return q.AddJob(ctx, db.AddJobParams{
		ID: uuid.NewV7().String(), Kind: name, Dedupe: name + "/" + dedupe, Payload: raw.Of(payload),
		DueAt: store.Stamp(due), CreatedAt: store.Stamp(r.now()),
	})
}

func (r *Runner) Wake() {
	select {
	case r.wake <- struct{}{}:
	default:
	}
}

func (r *Runner) Start(ctx context.Context) {
	if err := r.store.Tx(ctx, func(q *db.Queries) error { return q.RequeueRunningJobs(ctx) }); err != nil {
		r.log.Error("job recovery failed", "error", err)
	}
	tick := time.NewTicker(pollEvery)
	defer tick.Stop()
	for {
		r.RunDue(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-r.wake:
		}
	}
}

func (r *Runner) RunDue(ctx context.Context) {
	r.busy <- struct{}{}
	defer func() { <-r.busy }()
	r.runRoutines(ctx)
	for ctx.Err() == nil {
		job, err := r.claim(ctx)
		if store.Missing(err) {
			return
		}
		if err != nil {
			r.log.Error("job claim failed", "error", err)
			return
		}
		r.runOne(ctx, job)
	}
}

func (r *Runner) claim(ctx context.Context) (job db.Job, err error) {
	if _, err := r.store.Q().NextJob(ctx, store.Stamp(r.now())); err != nil {
		return job, err
	}
	err = r.store.Tx(ctx, func(q *db.Queries) error {
		job, err = q.ClaimJob(ctx, store.Stamp(r.now()))
		return err
	})
	return job, err
}

func (r *Runner) runOne(ctx context.Context, job db.Job) {
	k, ok := r.kinds[job.Kind]
	err := fmt.Errorf("no handler for %s", job.Kind)
	if ok {
		limited, cancel := context.WithTimeout(ctx, stuckFor)
		err = attempt(limited, k.run, job.Payload)
		cancel()
	}
	if err == nil {
		if err := r.store.Tx(ctx, func(q *db.Queries) error { return q.FinishJob(ctx, job.ID) }); err != nil {
			r.log.Error("job finish failed", "kind", job.Kind, "error", err)
		}
		return
	}
	failed := job.Attempts >= max(k.tries, 1)
	r.log.Error("job failed", "kind", job.Kind, "attempt", job.Attempts, "final", failed, "error", err)
	if failed && k.lost != nil {
		if lostErr := k.lost(ctx, job.Payload, err); lostErr != nil {
			r.log.Error("job failure handler failed", "kind", job.Kind, "error", lostErr)
		}
	}
	status := "queued"
	if failed {
		status = "failed"
	}
	delay := time.Duration(1<<min(job.Attempts, 10)) * 15 * time.Second
	if err := r.store.Tx(ctx, func(q *db.Queries) error {
		return q.RetryJob(ctx, db.RetryJobParams{Status: status, DueAt: store.Stamp(r.now().Add(delay)), Problem: err.Error(), ID: job.ID})
	}); err != nil {
		r.log.Error("job retry failed", "kind", job.Kind, "error", err)
	}
}

func attempt(ctx context.Context, run Handler, payload raw.JSON) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return run(ctx, payload)
}

func (r *Runner) runRoutines(ctx context.Context) {
	for _, t := range r.routines {
		key := "routine/" + t.name
		last, err := r.store.Q().GetState(ctx, key)
		if err == nil {
			if at, err := store.ParseStamp(last); err == nil && r.now().Sub(at) < t.every {
				continue
			}
		}
		if err := t.run(ctx); err != nil {
			r.log.Error("routine failed", "name", t.name, "error", err)
			continue
		}
		if err := r.store.Tx(ctx, func(q *db.Queries) error {
			return q.SetState(ctx, db.SetStateParams{Key: key, Value: store.Stamp(r.now())})
		}); err != nil {
			r.log.Error("routine save failed", "name", t.name, "error", err)
		}
	}
}
