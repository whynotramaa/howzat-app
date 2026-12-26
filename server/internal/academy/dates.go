package academy

import (
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

func monthStart(c *web.Context) string { return store.Stamp(firstOfMonth(c, 0)) }

func previousMonth(c *web.Context) string { return store.Stamp(firstOfMonth(c, -1)) }

func firstOfMonth(c *web.Context, offset int) time.Time {
	now := c.Now
	if loc, err := time.LoadLocation(c.Academy.Timezone); err == nil {
		now = now.In(loc)
	}
	return time.Date(now.Year(), now.Month()+time.Month(offset), 1, 0, 0, 0, 0, now.Location())
}
