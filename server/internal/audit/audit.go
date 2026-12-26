package audit

import (
	"context"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type Entry struct {
	Academy string
	Actor   string
	Action  string
	Subject string
	Detail  map[string]any
	At      time.Time
}

func Log(ctx context.Context, q *db.Queries, e Entry) error {
	if e.Detail == nil {
		e.Detail = map[string]any{}
	}
	return q.InsertAudit(ctx, db.InsertAuditParams{
		ID: uuid.NewV7().String(), AcademyID: e.Academy, Actor: e.Actor, Action: e.Action,
		Subject: e.Subject, Detail: raw.Of(e.Detail), CreatedAt: store.Stamp(e.At),
	})
}
