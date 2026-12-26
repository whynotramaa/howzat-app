package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/api"
	"github.com/whynotramaa/howzat-app/server/internal/config"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const contentPolicy = "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

func shell(mux *http.ServeMux, cfg config.Config, log *slog.Logger) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		web.JSON(w, http.StatusOK, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /readyz", readyz(cfg))
	mux.HandleFunc("GET /api/v1/app", appInfo(cfg))
	mux.Handle("/api/auth/", authProxy(cfg.AuthURL, log))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Nothing here.")
	})
	mux.HandleFunc("/", static(cfg.WebDir))
}

func appInfo(cfg config.Config) http.HandlerFunc {
	info := api.AppInfo{Name: cfg.AppName, Google: cfg.Has("google_sign_in"), Email: cfg.Has("email")}
	for _, id := range engine.Sports() {
		info.Sports = append(info.Sports, api.Sport{ID: string(id), Enabled: slices.Contains(cfg.EnabledSports, id), Formats: engine.Formats(id)})
	}
	return func(w http.ResponseWriter, _ *http.Request) { web.JSON(w, http.StatusOK, info) }
}

func readyz(cfg config.Config) http.HandlerFunc {
	client := &http.Client{Timeout: 2 * time.Second}
	return func(w http.ResponseWriter, r *http.Request) {
		res := api.Readiness{Ready: true, Checks: map[string]bool{
			"auth":   healthy(r.Context(), client, cfg.AuthURL),
			"speech": healthy(r.Context(), client, cfg.SpeechURL),
			"data":   writable(cfg.DataDir),
		}}
		status := http.StatusOK
		for _, ok := range res.Checks {
			if !ok {
				res.Ready = false
				status = http.StatusServiceUnavailable
			}
		}
		web.JSON(w, status, res)
	}
}

func healthy(ctx context.Context, client *http.Client, base *url.URL) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.JoinPath("healthz").String(), nil)
	if err != nil {
		return false
	}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == http.StatusOK
}

func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".ready-*")
	if err != nil {
		return false
	}
	defer os.Remove(f.Name())
	return f.Close() == nil
}

func authProxy(target *url.URL, log *slog.Logger) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
			r.Out.Host = r.In.Host
		},
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			log.Error("auth proxy failed", "error", err)
			writeError(w, http.StatusBadGateway, "auth_unavailable", "Sign-in isn't available right now. Try again soon.")
		},
	}
}

func static(dir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", contentPolicy)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		name := path.Clean("/" + r.URL.Path)
		file := filepath.Join(dir, filepath.FromSlash(name))
		if info, err := os.Stat(file); err == nil && !info.IsDir() {
			if strings.HasPrefix(name, "/assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			http.ServeFile(w, r, file)
			return
		}
		if path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	web.JSON(w, status, api.ErrorResponse{Error: api.ErrorBody{Code: code, Message: message, Details: map[string]any{}}})
}
