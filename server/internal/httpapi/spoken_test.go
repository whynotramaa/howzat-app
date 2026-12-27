package httpapi

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
)

func TestCommentaryIsSpokenOnceForEveryone(t *testing.T) {
	c := newClub(t, "cricket")
	c.Config.Voice = true
	c.Server = New(c.Deps, c.world, c.world)
	g := c.cricketMatch("official", c.asha)
	g.claim("coach", "phone-a")
	balls := g.firstInnings(4)
	g.post("coach", "phone-a", balls...).want(200)

	calls := into[[]engine.Call](c.send("coach", "GET", "/matches/"+g.id+"/commentary", nil))
	line := calls[slices.IndexFunc(calls, func(call engine.Call) bool { return call.Kind == "four" })]
	at := "/matches/" + g.id + "/commentary/" + line.EventID + "/voice"
	if !strings.Contains(line.Aloud, line.Text) || !strings.HasPrefix(line.Aloud, line.Head+". ") {
		t.Fatalf("aloud reads %q", line.Aloud)
	}
	for range 2 {
		r := c.send("coach", "GET", at, nil)
		if r.want(200); r.Body.String() != "ID3 "+line.Aloud || r.Header().Get("Content-Type") != "audio/mpeg" {
			t.Fatalf("got %q as %s", r.Body, r.Header().Get("Content-Type"))
		}
	}
	if len(c.hearing.said) != 1 {
		t.Errorf("made %d clips", len(c.hearing.said))
	}
	c.send("other", "GET", at, nil).want(403)
	c.send("coach", "GET", "/matches/"+g.id+"/commentary/nothing/voice", nil).want(404)

	token := into[matches.View](c.send("coach", "GET", "/matches/"+g.id, nil)).PublicToken
	shared := "/public/matches/" + token + "/commentary/" + line.EventID + "/voice"
	c.send("", "GET", shared, nil).want(404)
	c.send("coach", "PUT", "/matches/"+g.id+"/sharing", obj{"public": true}).want(200)
	c.send("", "GET", shared, nil).want(200)

	made, err := os.ReadDir(filepath.Join(c.Config.DataDir, "commentary"))
	if err != nil {
		t.Fatal(err)
	}
	for _, clip := range made {
		if err := os.Remove(filepath.Join(c.Config.DataDir, "commentary", clip.Name())); err != nil {
			t.Fatal(err)
		}
	}
	c.hearing.err = errors.New("no speaker")
	c.send("coach", "GET", at, nil).wantCode(409, "no_voice")
}
