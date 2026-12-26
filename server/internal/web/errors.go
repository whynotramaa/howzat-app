package web

import (
	"errors"
	"net/http"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/store"
)

type Error struct {
	Status  int
	Code    string
	Message string
	Details map[string]any
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func Invalid(code, message string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Code: code, Message: message}
}

func Conflict(code, message string) *Error {
	return &Error{Status: http.StatusConflict, Code: code, Message: message}
}

func Forbidden() *Error {
	return &Error{Status: http.StatusForbidden, Code: "forbidden", Message: "You don't have access to this."}
}

func NotFound() *Error {
	return &Error{Status: http.StatusNotFound, Code: "not_found", Message: "Nothing here."}
}

func SignIn() *Error {
	return &Error{Status: http.StatusUnauthorized, Code: "sign_in", Message: "Sign in to continue."}
}

func asError(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	if store.Missing(err) {
		return NotFound(), true
	}
	var rule *engine.RuleError
	if errors.As(err, &rule) {
		out := Invalid(engine.ErrorCode(err), rule.Message)
		var broken *engine.BrokenError
		if errors.As(err, &broken) {
			out.Details = map[string]any{"event_id": broken.EventID, "seq": broken.Seq}
		}
		return out, true
	}
	return &Error{Status: http.StatusInternalServerError, Code: "internal", Message: "Something went wrong. Try again."}, false
}
