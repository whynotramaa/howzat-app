package httpapi

import (
	"bytes"
	"context"
	"html/template"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/whynotramaa/howzat-app/server/internal/config"
	"github.com/whynotramaa/howzat-app/server/internal/share"
	"github.com/whynotramaa/howzat-app/server/internal/store"
)

const titleTag = "<title>Howzat</title>"

var tags = template.Must(template.New("tags").Parse(`<title>{{.Title}}</title>
    <meta property="og:site_name" content="Howzat" />
    <meta property="og:type" content="website" />
    <meta property="og:title" content="{{.Title}}" />
    <meta property="og:description" content="{{.Words}}" />
    <meta property="og:url" content="{{.URL}}" />
    <meta property="og:image" content="{{.Image}}" />
    <meta property="og:image:type" content="image/png" />
    <meta property="og:image:width" content="{{.Wide}}" />
    <meta property="og:image:height" content="{{.High}}" />
    <meta property="og:image:alt" content="{{.Title}}. {{.Words}}" />
    <meta name="twitter:card" content="summary_large_image" />`))

type cards func(ctx context.Context, slug string) (share.Card, error)

type shared struct {
	cfg   config.Config
	log   *slog.Logger
	press share.Press
}

func (s *shared) register(mux *http.ServeMux, at string, find cards) {
	mux.HandleFunc("GET "+at+"{slug}", s.page(at, find))
	mux.HandleFunc("GET "+at+"{slug}/card.png", s.picture(at, find))
}

func (s *shared) home(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", s.page("/", plain("/")))
	mux.HandleFunc("GET /card.png", s.picture("/", plain("/")))
}

func plain(at string) cards {
	return func(_ context.Context, slug string) (share.Card, error) { return share.Plain(at + slug), nil }
}

func (s *shared) card(ctx context.Context, at, slug string, find cards) share.Card {
	card, err := find(ctx, slug)
	if err != nil {
		if !store.Missing(err) {
			s.log.Error("shared card failed", "path", at+slug, "error", err)
		}
		return share.Plain(at + slug)
	}
	return card
}

func (s *shared) page(at string, find cards) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		card := s.card(r.Context(), at, r.PathValue("slug"), find)
		page, err := os.ReadFile(filepath.Join(s.cfg.WebDir, "index.html"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		link := s.cfg.AppURL.JoinPath(card.Path)
		image := link.JoinPath("card.png")
		image.RawQuery = url.Values{"v": {card.Key}}.Encode()
		var head bytes.Buffer
		err = tags.Execute(&head, map[string]any{
			"Title": card.Title, "Words": card.Words, "URL": link.String(), "Image": image.String(), "Wide": share.Wide, "High": share.High,
		})
		if err != nil {
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		guard(w.Header())
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(bytes.Replace(page, []byte(titleTag), head.Bytes(), 1))
	}
}

func (s *shared) picture(at string, find cards) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		card := s.card(r.Context(), at, r.PathValue("slug"), find)
		body, err := s.press.PNG(card)
		if err != nil {
			http.Error(w, "", http.StatusInternalServerError)
			return
		}
		guard(w.Header())
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "public, max-age=60")
		_, _ = w.Write(body)
	}
}
