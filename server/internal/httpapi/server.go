package httpapi

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/academy"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/admin"
	"github.com/whynotramaa/howzat-app/server/internal/analysis"
	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/backup"
	"github.com/whynotramaa/howzat-app/server/internal/config"
	"github.com/whynotramaa/howzat-app/server/internal/demo"
	"github.com/whynotramaa/howzat-app/server/internal/exports"
	"github.com/whynotramaa/howzat-app/server/internal/fees"
	"github.com/whynotramaa/howzat-app/server/internal/identity"
	"github.com/whynotramaa/howzat-app/server/internal/inbox"
	"github.com/whynotramaa/howzat-app/server/internal/jobs"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/notes"
	"github.com/whynotramaa/howzat-app/server/internal/notify"
	"github.com/whynotramaa/howzat-app/server/internal/privacy"
	"github.com/whynotramaa/howzat-app/server/internal/progress"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/stats"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/system"
	"github.com/whynotramaa/howzat-app/server/internal/tournaments"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

type Accounts interface {
	Email(ctx context.Context, userID string) (string, error)
	Delete(ctx context.Context, userID string) error
}

type Server struct {
	app.Deps
	Handler http.Handler
	Routes  []web.Route
	Stats   *stats.Service
	Demo    *demo.Service
}

func NewDeps(cfg config.Config, s *store.Store, log *slog.Logger, now func() time.Time) (app.Deps, error) {
	runner := jobs.New(s, log, now)
	var push *notify.Pusher
	if cfg.Has("push") {
		var err error
		if push, err = notify.NewPusher(cfg.Secrets["VAPID_PUBLIC_KEY"], cfg.Secrets["VAPID_PRIVATE_KEY"], cfg.Secrets["VAPID_SUBJECT"], now); err != nil {
			return app.Deps{}, err
		}
	}
	var mail *notify.Mailer
	if cfg.Has("email") {
		mail = notify.NewMailer(cfg.Secrets["RESEND_API_KEY"], cfg.Secrets["EMAIL_FROM"])
	}
	d := app.Deps{
		Config: cfg,
		Store:  s,
		Jobs:   runner,
		Notify: notify.New(s, runner, push, mail, log, now),
		Hub:    web.NewHub(),
		Speech: app.NewSpeechClient(cfg.SpeechURL),
		Log:    log,
		Now:    now,
	}
	return d, backup.Register(d)
}

func New(d app.Deps, tokens access.Verifier, accounts Accounts) *Server {
	mux := http.NewServeMux()
	r := web.NewRouter(mux, access.New(d.Store, tokens, d.Config.AdminUserIDs, d.Now), d.Store, d.Log, d.Now)
	identity.Register(r, d, accounts)
	academy.Register(r, d)
	schedule.Register(r, d)
	games := matches.Register(r, d)
	analysis.Register(r, d, games)
	notes.Register(r, d)
	figures := stats.Register(r, d)
	figures.OnRebuilt(progress.Register(r, d, accounts).Rebuilt)
	cups := tournaments.Register(r, d)
	figures.OnRebuilt(cups.Rebuilt)
	samples := demo.Register(r, d, figures, cups)
	fees.Register(r, d)
	exports.Register(r, d)
	inbox.Register(r, d)
	r.Handle("POST /qr", web.Ready, drawCode)
	privacy.Register(r, d, accounts)
	admin.Register(r, d)
	system.Register(mux, d)
	pages := &shared{cfg: d.Config, log: d.Log}
	pages.register(mux, "/m/", games.Card)
	pages.register(mux, "/t/", cups.Card)
	pages.register(mux, "/matches/", games.CardOf)
	pages.register(mux, "/join/", plain("/join/"))
	pages.home(mux)
	shell(mux, d.Config, d.Log)
	return &Server{Deps: d, Handler: realIP(d.Config.TrustProxy, d.Config.FrontSecret, squeezeAPI(mux)), Routes: r.Routes, Stats: figures, Demo: samples}
}

func squeezeAPI(next http.Handler) http.Handler {
	squeeze := web.Squeeze(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v1/") {
			squeeze.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

const frontHeader = "X-Howzat-Front"

func realIP(trust bool, front string, next http.Handler) http.Handler {
	if !trust {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hops := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		named := []string{hops[len(hops)-1]}
		if front != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get(frontHeader)), []byte(front)) == 1 {
			named = append([]string{r.Header.Get("X-Vercel-Forwarded-For"), r.Header.Get("X-Real-Ip")}, named...)
		}
		r.Header.Del(frontHeader)
		for _, name := range named {
			if ip := net.ParseIP(strings.TrimSpace(name)); ip != nil {
				r.RemoteAddr = net.JoinHostPort(ip.String(), "0")
				break
			}
		}
		next.ServeHTTP(w, r)
	})
}
