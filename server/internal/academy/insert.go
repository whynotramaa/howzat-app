package academy

import (
	"context"
	"math"
	"strconv"
	"strings"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const minContrast = 4.5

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

func ReadableAccent(hex string) (string, error) {
	if hex == "" {
		return "", nil
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil || len(hex) != 7 {
		return "", web.Invalid("bad_accent", "Choose a colour.")
	}
	rgb := [3]float64{float64(n >> 16), float64(n >> 8 & 255), float64(n & 255)}
	for contrastWithWhite(rgb) < minContrast {
		for i := range rgb {
			rgb[i] *= 0.95
		}
	}
	return "#" + hexByte(rgb[0]) + hexByte(rgb[1]) + hexByte(rgb[2]), nil
}

func hexByte(v float64) string {
	s := strconv.FormatInt(int64(v), 16)
	if len(s) == 1 {
		return "0" + s
	}
	return s
}

func contrastWithWhite(rgb [3]float64) float64 {
	linear := func(v float64) float64 {
		v = math.Floor(v) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 1.05 / (0.2126*linear(rgb[0]) + 0.7152*linear(rgb[1]) + 0.0722*linear(rgb[2]) + 0.05)
}
