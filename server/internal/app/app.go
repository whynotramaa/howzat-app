package app

import (
	"log/slog"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/config"
	"github.com/whynotramaa/howzat-app/server/internal/jobs"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type Deps struct {
	Config config.Config
	Store  *store.Store
	Jobs   *jobs.Runner
	Notify *notify.Service
	Hub    *web.Hub
	Speech Speech
	Log    *slog.Logger
	Now    func() time.Time
}

func (d Deps) Link(path string) string { return d.Config.AppURL.JoinPath(path).String() }
