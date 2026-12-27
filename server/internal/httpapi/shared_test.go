package httpapi

import (
	"bytes"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func (c *club) fetch(path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	c.Handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}

func TestLinksMadeBeforeShortCodesStillOpen(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	g := c.cricketMatch("official", c.asha)
	c.send("coach", "PUT", "/matches/"+g.id+"/sharing", obj{"public": true}).want(200)
	old := "J-_3SHHkuHylIcr_S06WEcs0jaCa4cbx"
	if err := c.Store.Exec(t.Context(), "UPDATE match SET old_token = ? WHERE id = ?", old, g.id); err != nil {
		t.Fatal(err)
	}
	plain := c.fetch("/card.png").Body.Bytes()
	for _, slug := range []string{old, "tigers-v-lions-" + old, g.show("coach").PublicToken} {
		c.send("", "GET", "/public/matches/"+slug, nil).want(200)
		if picture := c.fetch("/m/" + slug + "/card.png").Body.Bytes(); bytes.Equal(picture, plain) {
			t.Errorf("%s shows the cover, not the match", slug)
		}
	}
}

func TestSharedLinksCarryTheScoreOnlyOncePublic(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	g := c.cricketMatch("official", c.asha)
	g.claim("coach", "d")
	g.post("coach", "d", g.firstInnings(4)...).want(200)
	slug := g.show("coach").PublicToken
	if len(slug) != 8 {
		t.Fatalf("link %q isn't short", slug)
	}
	hidden := c.fetch("/m/" + slug)
	if body := hidden.Body.String(); hidden.Code != 200 || !strings.Contains(body, `og:title" content="Howzat"`) {
		t.Fatalf("a private match should show the plain card: %s", body)
	}
	c.send("coach", "PUT", "/matches/"+g.id+"/sharing", obj{"public": true}).want(200)
	body := c.fetch("/m/" + slug).Body.String()
	for _, want := range []string{"/m/" + slug + "/card.png?v=", "4/0", "Live now on Howzat", "summary_large_image"} {
		if !strings.Contains(body, want) {
			t.Errorf("%q missing from %s", want, body)
		}
	}
	for _, name := range []string{"Asha", "Patil"} {
		if strings.Contains(body, name) {
			t.Errorf("%s is named", name)
		}
	}
	if page := c.fetch("/matches/" + g.id).Body.String(); !strings.Contains(page, "/m/"+slug+"/card.png?v=") {
		t.Errorf("the address bar link has no match picture: %s", page)
	}
	picture := c.fetch("/m/" + slug + "/card.png")
	if got, err := png.DecodeConfig(bytes.NewReader(picture.Body.Bytes())); err != nil || got.Width != 1200 {
		t.Fatalf("got %+v %v", got, err)
	}
	if home := c.fetch("/").Body.String(); !strings.Contains(home, "og:image") {
		t.Fatal("the front page has no picture")
	}
}
