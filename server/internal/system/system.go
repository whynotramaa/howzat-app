package system

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	keepKeysFor   = 7 * 24 * time.Hour
	keepEmailsFor = 30 * 24 * time.Hour
)

type AccountEmail struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
	Link    string `json:"link"`
}

func Register(mux *http.ServeMux, d app.Deps) {
	mux.HandleFunc("POST /internal/tick", func(w http.ResponseWriter, r *http.Request) {
		if !same(r.Header.Get("X-Tick-Secret"), d.Config.TickSecret) {
			web.JSON(w, http.StatusNotFound, nil)
			return
		}
		d.Jobs.RunDue(context.WithoutCancel(r.Context()))
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /internal/email", func(w http.ResponseWriter, r *http.Request) {
		if !same(r.Header.Get("X-Internal-Key"), d.Config.InternalKey()) {
			web.JSON(w, http.StatusNotFound, nil)
			return
		}
		if err := queueEmail(r, d); err != nil {
			d.Log.Error("account email failed", "error", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		d.Jobs.Wake()
		w.WriteHeader(http.StatusNoContent)
	})
	d.Jobs.Every("tidy", 24*time.Hour, func(ctx context.Context) error {
		return d.Store.Tx(ctx, func(q *db.Queries) error {
			if err := q.PruneIdempotency(ctx, store.Stamp(d.Now().Add(-keepKeysFor))); err != nil {
				return err
			}
			return q.ForgetEmails(ctx, store.Stamp(d.Now().Add(-keepEmailsFor)))
		})
	})
}

func same(given, wanted string) bool {
	return wanted != "" && subtle.ConstantTimeCompare([]byte(given), []byte(wanted)) == 1
}

func queueEmail(r *http.Request, d app.Deps) error {
	var in AccountEmail
	if err := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<16)).Decode(&in); err != nil {
		return err
	}
	return d.Store.Tx(r.Context(), func(q *db.Queries) error {
		return d.Notify.QueueEmail(r.Context(), q, notify.Email{Priority: notify.Security, To: in.To, Subject: in.Subject, Body: in.Body, Link: in.Link})
	})
}
