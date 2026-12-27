package matches

import (
	"context"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

func insertEvent(ctx context.Context, q *db.Queries, m db.Match, e engine.Event, by string, received time.Time) error {
	return q.InsertMatchEvent(ctx, db.InsertMatchEventParams{
		ID: e.ID, MatchID: m.ID, AcademyID: m.AcademyID, Seq: e.Seq, Epoch: e.Epoch, Type: e.Type, Version: e.Version, Payload: raw.JSON(e.Payload),
		OccurredAt: e.OccurredAt.UTC().Format(time.RFC3339Nano), DeviceID: e.DeviceID, RecordedBy: by, ReceivedAt: store.Stamp(received),
	})
}

func Record(ctx context.Context, q *db.Queries, m db.Match, game *engine.Match, by string) error {
	var last time.Time
	for _, e := range game.Log() {
		last = e.OccurredAt
		if err := insertEvent(ctx, q, m, e, by, last); err != nil {
			return err
		}
	}
	result, status, finished := game.Result(), Live, ""
	if result.Finished {
		status, finished = Confirmed, store.Stamp(last)
	}
	return q.SetMatchProgress(ctx, db.SetMatchProgressParams{
		Status:     status,
		Seq:        game.Seq(),
		Winner:     result.Winner,
		Summary:    result.Summary,
		FinishedAt: finished,
		ID:         m.ID,
	})
}
