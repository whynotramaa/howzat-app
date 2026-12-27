package academy

import (
	"context"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

func Insert(ctx context.Context, q *db.Queries, a db.Academy) error {
	if err := q.InsertAcademy(ctx, db.InsertAcademyParams{
		ID: a.ID, Name: a.Name, City: a.City, Sport: a.Sport, Timezone: a.Timezone, Currency: a.Currency, JoinCode: a.JoinCode,
		Crest: a.Crest, AudioDays: a.AudioDays, IsDemo: a.IsDemo, CreatedBy: a.CreatedBy, CreatedAt: a.CreatedAt,
	}); err != nil {
		return err
	}
	return AddMember(ctx, q, a.ID, a.CreatedBy, web.Head, a.CreatedAt)
}

func AddMember(ctx context.Context, q *db.Queries, academy, person string, role web.Role, at string) error {
	return q.AddMembership(ctx, db.AddMembershipParams{ID: uuid.NewV7().String(), AcademyID: academy, PersonID: person, Role: string(role), JoinedAt: at})
}
