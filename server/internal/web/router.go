package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/whynotramaa/howzat-app/server/api"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type Level int

const (
	Open Level = iota
	SignedIn
	Ready
	Admin
)

type Handler func(c *Context) (any, error)

type Gate interface {
	Viewer(ctx context.Context, r *http.Request) (Viewer, error)
	Ready(ctx context.Context, v Viewer) error
	Academy(ctx context.Context, v Viewer, id string) (db.Academy, Roles, error)
}

type Router struct {
	mux    *http.ServeMux
	gate   Gate
	store  *store.Store
	log    *slog.Logger
	now    func() time.Time
	normal *limiter
	strict *limiter
	busy   sync.Map
	Routes []Route
}

type Route struct {
	Pattern string
	Level   Level
	Role    Role
}

func NewRouter(mux *http.ServeMux, gate Gate, s *store.Store, log *slog.Logger, now func() time.Time) *Router {
	return &Router{mux: mux, gate: gate, store: s, log: log, now: now, normal: newLimiter(600, now), strict: newLimiter(30, now)}
}

func (r *Router) Handle(pattern string, level Level, h Handler) {
	r.add(Route{Pattern: pattern, Level: level}, r.normal, h)
}

func (r *Router) Strict(pattern string, level Level, h Handler) {
	r.add(Route{Pattern: pattern, Level: level}, r.strict, h)
}

func (r *Router) Academy(pattern string, role Role, h Handler) {
	method, path, _ := strings.Cut(pattern, " ")
	r.add(Route{Pattern: method + " /academies/{academy}" + path, Level: Ready, Role: role}, r.normal, func(c *Context) (any, error) {
		academy, roles, err := r.gate.Academy(c, c.Viewer, c.Path("academy"))
		if err != nil {
			return nil, err
		}
		if !roles.Has(role) {
			return nil, Forbidden()
		}
		c.Academy, c.Roles = academy, roles
		return h(c)
	})
}

func (r *Router) add(route Route, limit *limiter, h Handler) {
	r.Routes = append(r.Routes, route)
	method, path, _ := strings.Cut(route.Pattern, " ")
	r.mux.HandleFunc(method+" /api/v1"+path, func(w http.ResponseWriter, req *http.Request) {
		started := time.Now()
		rec := &recorder{ResponseWriter: w}
		defer func() {
			if p := recover(); p != nil {
				r.log.Error("handler panicked", "route", route.Pattern, "problem", p, "stack", string(debug.Stack()))
				if rec.status == 0 {
					writeError(rec, &Error{Status: 500, Code: "internal", Message: "Something went wrong. Try again."})
				}
			}
			r.log.Info("request", "route", route.Pattern, "status", rec.status, "ms", time.Since(started).Milliseconds())
		}()
		c := &Context{Context: req.Context(), W: rec, R: req, Now: r.now()}
		if err := r.admit(c, route, limit); err != nil {
			r.fail(rec, route, err)
			return
		}
		if key := req.Header.Get("Idempotency-Key"); key != "" && method != http.MethodGet && c.Viewer.UserID != "" {
			r.once(c, rec, route, key, h)
			return
		}
		r.run(c, rec, route, h)
	})
}

func (r *Router) admit(c *Context, route Route, limit *limiter) error {
	who := clientIP(c.R)
	if route.Level > Open || c.R.Header.Get("Authorization") != "" {
		v, err := r.gate.Viewer(c, c.R)
		if err != nil && route.Level > Open {
			return err
		}
		c.Viewer = v
		if v.UserID != "" {
			who = v.UserID
		}
	}
	if !limit.allow(who) {
		return &Error{Status: http.StatusTooManyRequests, Code: "slow_down", Message: "Too many tries. Wait a minute, then try again."}
	}
	if c.Viewer.ReadOnly && c.R.Method != http.MethodGet {
		return Forbidden()
	}
	switch route.Level {
	case Ready:
		return r.gate.Ready(c, c.Viewer)
	case Admin:
		if !c.Viewer.Admin {
			return Forbidden()
		}
	}
	return nil
}

func (r *Router) run(c *Context, w *recorder, route Route, h Handler) {
	out, err := h(c)
	if err != nil {
		r.fail(w, route, err)
		return
	}
	if w.status != 0 {
		return
	}
	switch v := out.(type) {
	case nil:
		w.WriteHeader(http.StatusNoContent)
	case File:
		w.Header().Set("Content-Type", v.Type)
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if v.Name != "" {
			w.Header().Set("Content-Disposition", `attachment; filename="`+v.Name+`"`)
		}
		http.ServeContent(w, c.R, "", time.Time{}, bytes.NewReader(v.Body))
	default:
		JSON(w, http.StatusOK, v)
	}
}

func (r *Router) once(c *Context, w *recorder, route Route, key string, h Handler) {
	lock := c.Viewer.UserID + "/" + key
	if _, running := r.busy.LoadOrStore(lock, true); running {
		r.fail(w, route, Conflict("in_progress", "This is already being saved."))
		return
	}
	defer r.busy.Delete(lock)

	body, err := io.ReadAll(http.MaxBytesReader(w, c.R.Body, 4<<20))
	if err != nil {
		r.fail(w, route, &Error{Status: http.StatusRequestEntityTooLarge, Code: "too_large", Message: "That file is too large."})
		return
	}
	c.R.Body = io.NopCloser(bytes.NewReader(body))
	sum := sha256.Sum256(append([]byte(c.R.Method+c.R.URL.Path+"\n"), body...))
	hash := hex.EncodeToString(sum[:])
	saved, err := r.store.Q().GetIdempotency(c, db.GetIdempotencyParams{UserID: c.Viewer.UserID, Key: key})
	if err == nil {
		if saved.RequestHash != hash {
			r.fail(w, route, Conflict("key_reused", "This request key was already used."))
			return
		}
		if len(saved.Body) > 0 {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(saved.Status)
		_, _ = w.Write(saved.Body)
		return
	}
	w.copy = bytes.NewBuffer([]byte{})
	r.run(c, w, route, h)
	if w.status >= 500 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") && w.status != http.StatusNoContent {
		return
	}
	if err := r.store.Tx(context.WithoutCancel(c), func(q *db.Queries) error {
		return q.SaveIdempotency(c, db.SaveIdempotencyParams{
			Key: key, UserID: c.Viewer.UserID, RequestHash: hash, Status: w.status, Body: w.copy.Bytes(), CreatedAt: store.Stamp(c.Now),
		})
	}); err != nil {
		r.log.Error("idempotency save failed", "error", err)
	}
}

func (r *Router) fail(w http.ResponseWriter, route Route, err error) {
	e, known := asError(err)
	if !known {
		r.log.Error("request failed", "route", route.Pattern, "error", err)
	}
	writeError(w, e)
}

func writeError(w http.ResponseWriter, e *Error) {
	details := e.Details
	if details == nil {
		details = map[string]any{}
	}
	JSON(w, e.Status, api.ErrorResponse{Error: api.ErrorBody{Code: e.Code, Message: e.Message, Details: details}})
}

type recorder struct {
	http.ResponseWriter
	status int
	copy   *bytes.Buffer
}

func (r *recorder) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
		r.ResponseWriter.WriteHeader(status)
	}
}

func (r *recorder) Write(b []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	if r.copy != nil {
		r.copy.Write(b)
	}
	return r.ResponseWriter.Write(b)
}

func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }
