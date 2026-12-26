package people

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

const adultAge = 18

func Age(birth string, now time.Time) (int, bool) {
	b, err := time.Parse(store.Day, birth)
	if err != nil {
		return 0, false
	}
	age := now.Year() - b.Year()
	if now.Month() < b.Month() || now.Month() == b.Month() && now.Day() < b.Day() {
		age--
	}
	return age, true
}

func Minor(birth string, now time.Time) bool {
	age, known := Age(birth, now)
	return !known || age < adultAge
}

func PublicName(name, birth string, now time.Time) string {
	parts := strings.Fields(name)
	if !Minor(birth, now) || len(parts) < 2 {
		return name
	}
	initial, _ := utf8.DecodeRuneInString(parts[len(parts)-1])
	return parts[0] + " " + string(initial)
}

func FirstName(name string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(name), " ")
	return first
}

func Consented(ctx context.Context, q *db.Queries, p db.Person, now time.Time) (bool, error) {
	if !Minor(p.BirthDate, now) {
		return true, nil
	}
	c, err := q.LatestConsent(ctx, p.ID)
	if store.Missing(err) {
		return false, nil
	}
	return c.Status == "granted", err
}
