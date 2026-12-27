package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const maxBody = 1 << 20

type Role string

const (
	Player Role = "player"
	Coach  Role = "coach"
	Head   Role = "head"
)

type Viewer struct {
	UserID   string
	PersonID string
	ReadOnly bool
	Admin    bool
}

type Context struct {
	context.Context
	W       http.ResponseWriter
	R       *http.Request
	Viewer  Viewer
	Now     time.Time
	Academy db.Academy
	Roles   Roles
}

type Roles struct {
	Player          bool
	Coach           bool
	Head            bool
	RunsTournaments bool
}

func (r Roles) Staff() bool { return r.Coach || r.Head }

func (r Roles) Has(want Role) bool {
	switch want {
	case Head:
		return r.Head
	case Coach:
		return r.Staff()
	}
	return r.Player || r.Staff()
}

func (c *Context) Path(name string) string { return c.R.PathValue(name) }

func (c *Context) Query(name string) string { return strings.TrimSpace(c.R.URL.Query().Get(name)) }

func (c *Context) QueryInt(name string, fallback, most int) int {
	n, err := strconv.Atoi(c.Query(name))
	if err != nil || n < 1 {
		return fallback
	}
	return min(n, most)
}

func (c *Context) Body(v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(c.W, c.R.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		if errors.Is(err, io.EOF) {
			return &Error{Status: http.StatusBadRequest, Code: "bad_request", Message: "The request was empty."}
		}
		return &Error{Status: http.StatusBadRequest, Code: "bad_request", Message: "The request couldn't be read."}
	}
	return nil
}

type File struct {
	Name string
	Type string
	Body []byte
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
