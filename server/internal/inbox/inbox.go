package inbox

import (
	"slices"

	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const maxDevices = 10

type Service struct {
	app.Deps
}

type Page struct {
	Items []db.Notification `json:"items"`
	Next  string            `json:"next"`
}

type ReadInput struct {
	Upto string `json:"upto"`
}

type PushInput struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

type Settings struct {
	PushKey string        `json:"push_key"`
	Kinds   []notify.Kind `json:"kinds"`
	Muted   []string      `json:"muted"`
}

type MuteInput struct {
	Kind  notify.Kind `json:"kind"`
	Muted bool        `json:"muted"`
}

func Register(r *web.Router, d app.Deps) {
	s := &Service{d}
	r.Handle("GET /me/notifications", web.SignedIn, s.list)
	r.Handle("POST /me/notifications/read", web.SignedIn, s.read)
	r.Handle("GET /me/notification-settings", web.SignedIn, s.settings)
	r.Handle("PUT /me/notification-settings", web.SignedIn, s.mute)
	r.Handle("PUT /me/push", web.SignedIn, s.subscribe)
	r.Handle("DELETE /me/push", web.SignedIn, s.unsubscribe)
}

func (s *Service) list(c *web.Context) (any, error) {
	limit := c.QueryInt("limit", 30, 100)
	items, err := s.Store.Q().ListNotifications(c, db.ListNotificationsParams{PersonID: c.Viewer.PersonID, Before: c.Query("before"), Most: int64(limit)})
	page := Page{Items: items}
	if len(items) == limit {
		page.Next = items[limit-1].ID
	}
	return page, err
}

func (s *Service) read(c *web.Context) (any, error) {
	var in ReadInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		return q.ReadNotifications(c, db.ReadNotificationsParams{Now: store.Stamp(c.Now), PersonID: c.Viewer.PersonID, Upto: in.Upto})
	})
}

func (s *Service) settings(c *web.Context) (any, error) {
	muted, err := s.Store.Q().ListMuted(c, c.Viewer.PersonID)
	out := Settings{Kinds: notify.Kinds(), Muted: muted}
	if s.Config.Has("push") {
		out.PushKey = s.Config.Secrets["VAPID_PUBLIC_KEY"]
	}
	return out, err
}

func (s *Service) mute(c *web.Context) (any, error) {
	var in MuteInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if !slices.Contains(notify.Kinds(), in.Kind) {
		return nil, web.Invalid("bad_kind", "Choose a type of notification.")
	}
	err := s.Store.Tx(c, func(q *db.Queries) error {
		if in.Muted {
			return q.Mute(c, db.MuteParams{PersonID: c.Viewer.PersonID, Kind: string(in.Kind)})
		}
		return q.Unmute(c, db.UnmuteParams{PersonID: c.Viewer.PersonID, Kind: string(in.Kind)})
	})
	if err != nil {
		return nil, err
	}
	return s.settings(c)
}

func (s *Service) subscribe(c *web.Context) (any, error) {
	var in PushInput
	if err := c.Body(&in); err != nil {
		return nil, err
	}
	if !notify.ValidEndpoint(in.Endpoint) || in.P256dh == "" || in.Auth == "" {
		return nil, web.Invalid("bad_subscription", "This browser can't receive notifications.")
	}
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		devices, err := q.ListPushSubscriptions(c, c.Viewer.PersonID)
		if err != nil {
			return err
		}
		if len(devices) >= maxDevices {
			return web.Invalid("too_many_devices", "Turn off notifications on another device first.")
		}
		return q.PutPushSubscription(c, db.PutPushSubscriptionParams{Endpoint: in.Endpoint, PersonID: c.Viewer.PersonID, P256dh: in.P256dh, Auth: in.Auth, CreatedAt: store.Stamp(c.Now)})
	})
}

func (s *Service) unsubscribe(c *web.Context) (any, error) {
	return nil, s.Store.Tx(c, func(q *db.Queries) error {
		return q.DropPushSubscription(c, db.DropPushSubscriptionParams{Endpoint: c.Query("endpoint"), PersonID: c.Viewer.PersonID})
	})
}
