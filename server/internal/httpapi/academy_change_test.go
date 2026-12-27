package httpapi

import (
	"bytes"
	"image"
	"image/png"
	"slices"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/academy"
	"github.com/whynotramaa/howzat-app/server/internal/inbox"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/tournaments"
)

func TestAnnouncementsReachTheirAudienceAndCountReaders(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	say := func(user string, batches ...string) reply {
		return c.send(user, "POST", c.at("/announcements"), obj{"title": "Kit day", "body": "Wear whites", "batches": batches})
	}
	say("coach").wantCode(422, "choose_batch")
	say("coach", c.batchB).want(403)
	say("bo", c.batchB).want(403)
	c.send("coach", "POST", c.at("/announcements"), obj{"title": " "}).wantCode(422, "bad_announcement")
	say("head", c.batch("Empty")).wantCode(422, "no_audience")
	if got := into[[]db.ListAnnouncementsRow](say("coach", c.batchA)); len(got) != 1 || got[0].Sent != 1 || got[0].Seen != 0 {
		t.Fatalf("got %+v", got)
	}
	if got := into[[]db.ListAnnouncementsRow](say("head")); len(got) != 2 || got[0].Sent != 4 {
		t.Fatalf("got %+v", got)
	}
	if got := into[[]db.ListAnnouncementsRow](c.send("bo", "GET", c.at("/announcements"), nil)); len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
	c.send("bo", "POST", c.at("/announcements/seen"), nil).want(204)
	if got := into[[]db.ListAnnouncementsRow](c.send("head", "GET", c.at("/announcements"), nil)); got[0].Seen != 1 {
		t.Fatalf("got %+v", got)
	}
}

func TestInboxSettings(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.send("bo", "PUT", "/me/notification-settings", obj{"kind": "gossip", "muted": true}).wantCode(422, "bad_kind")
	if got := into[inbox.Settings](c.send("bo", "PUT", "/me/notification-settings", obj{"kind": "fee", "muted": true})); !slices.Equal(got.Muted, []string{"fee"}) {
		t.Fatalf("got %+v", got)
	}
	if got := into[inbox.Settings](c.send("bo", "PUT", "/me/notification-settings", obj{"kind": "fee", "muted": false})); len(got.Muted) != 0 {
		t.Fatalf("got %+v", got)
	}
	device := func(host string) obj {
		return obj{"endpoint": "https://" + host + "/x", "p256dh": "key", "auth": "secret"}
	}
	c.send("bo", "PUT", "/me/push", device("127.0.0.1")).wantCode(422, "bad_subscription")
	c.send("bo", "PUT", "/me/push", device("fcm.googleapis.com")).want(204)
	c.send("asha", "DELETE", "/me/push?endpoint=https://fcm.googleapis.com/x", nil)
	if n := c.count("SELECT count(*) FROM push_subscription"); n != 1 {
		t.Fatalf("%d devices", n)
	}
	c.send("bo", "DELETE", "/me/push?endpoint=https://fcm.googleapis.com/x", nil).want(204)
	if n := c.count("SELECT count(*) FROM push_subscription"); n != 0 {
		t.Fatalf("%d devices", n)
	}
	c.session(c.batchB, c.now.Add(time.Hour))
	c.tick(time.Minute)
	page := into[inbox.Page](c.send("bo", "GET", "/me/notifications", nil))
	c.send("bo", "POST", "/me/notifications/read", obj{"upto": page.Items[0].ID}).want(204)
	if page = into[inbox.Page](c.send("bo", "GET", "/me/notifications", nil)); page.Items[0].ReadAt == "" {
		t.Fatalf("got %+v", page.Items[0])
	}
}

func TestBrandingIsChecked(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	look := func(change obj) obj {
		in := obj{"name": "Tigers", "city": "Pune", "timezone": "Asia/Kolkata", "accent": "#ffff00", "crest": obj{}, "audio_days": 30, "fee_reminders": true}
		for k, v := range change {
			in[k] = v
		}
		return in
	}
	c.send("coach", "PATCH", c.at(""), look(nil)).want(403)
	c.send("head", "PATCH", c.at(""), look(obj{"accent": "yellow!"})).wantCode(422, "bad_accent")
	c.send("head", "PATCH", c.at(""), look(obj{"audio_days": 365})).wantCode(422, "bad_audio_days")
	c.send("head", "PATCH", c.at(""), look(obj{"timezone": "Mars/Base"})).want(422)
	if got := into[db.Academy](c.send("head", "PATCH", c.at(""), look(nil))); got.Accent >= "#808000" || got.AudioDays != 30 {
		t.Fatalf("got %+v", got)
	}
	var logo bytes.Buffer
	if err := png.Encode(&logo, image.NewGray(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	c.send("head", "GET", c.at("/logo"), nil).want(404)
	c.send("head", "PUT", c.at("/logo"), []byte("<svg onload=alert(1)>")).wantCode(422, "bad_image")
	c.send("head", "PUT", c.at("/logo"), logo.Bytes()).want(204)
	if got := c.send("bo", "GET", c.at("/logo"), nil).want(200); !bytes.Equal(got.Body.Bytes(), logo.Bytes()) || got.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("got %d bytes of %s", got.Body.Len(), got.Header().Get("Content-Type"))
	}
	c.send("outsider", "GET", c.at("/logo"), nil).want(403)
	old := into[db.Academy](c.send("head", "GET", c.at(""), nil)).JoinCode
	c.send("head", "POST", c.at("/join-code"), nil).want(200)
	c.send("outsider", "GET", "/join/"+old, nil).wantCode(422, "bad_code")
}

func TestStudentKeepsTheirJoiningDateWhenEdited(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	joined := func() string {
		_, rows, err := c.Store.Table(t.Context(), "SELECT joined_at FROM batch_member WHERE person_id = ? AND batch_id = ?", c.bo, c.batchB)
		if err != nil {
			t.Fatal(err)
		}
		return rows[0][0].(string)
	}
	before := joined()
	c.now = c.now.AddDate(0, 1, 0)
	edit := obj{"name": "Bo Iyer-Rao", "birth_date": "2000-02-01", "role": "bowler", "batches": []string{c.batchA, c.batchB}}
	if got := into[academy.StudentView](c.send("head", "PATCH", c.at("/people/"+c.bo), edit)); got.Name != "Bo Iyer-Rao" || got.Role != "bowler" || len(got.Batches) != 2 {
		t.Fatalf("got %+v", got)
	}
	if after := joined(); after != before {
		t.Fatalf("joined %s, was %s", after, before)
	}
	c.send("head", "PATCH", c.at("/people/"+c.outsider), edit).want(403)
	c.send("head", "PUT", c.at("/people/"+c.bo+"/status"), obj{"status": "gone"}).wantCode(422, "bad_status")
	c.send("head", "PUT", c.at("/people/"+c.bo+"/status"), obj{"status": "left"}).want(204)
	c.send("bo", "GET", c.at("/sessions?from=2026-12-22T00:00:00Z&to=2026-12-24T00:00:00Z"), nil).want(403)
	c.send("bo", "GET", "/me/attendance?month=2026-12", nil).want(200)
	c.send("head", "PUT", c.at("/people/"+c.bo+"/status"), obj{"status": "active"}).want(204)
	c.send("bo", "GET", c.at("/sessions?from=2026-12-22T00:00:00Z&to=2026-12-24T00:00:00Z"), nil).want(200)
}

func TestTournamentCanBeReworkedBeforeItStarts(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "league", teams: 3, size: 4, days: 2, method: "manual"})
	k.balanced(9)
	v := k.do("POST", "/fixtures", nil)
	c.send("head", "DELETE", k.path(""), nil).want(409)
	if v = k.do("DELETE", "/fixtures", nil); len(v.Fixtures) != 0 || v.Status != tournaments.Teams {
		t.Fatalf("got %+v", v)
	}
	player := v.Players[0]
	c.send("head", "PUT", k.path("/players/"+player.ID), obj{"role": "goalpost"}).wantCode(422, "bad_role")
	k.do("PUT", "/players/"+player.ID, obj{"role": "bowler"})
	if v = k.do("DELETE", "/players/"+player.ID, nil); len(v.Players) != 8 {
		t.Fatalf("%d players", len(v.Players))
	}
	c.send("head", "DELETE", k.path("/players/"+player.ID), nil).wantCode(422, "not_in_list")
	left := []obj{{"id": v.Teams[0].ID, "name": "First"}, {"id": v.Teams[1].ID, "name": "Second"}}
	if v = k.do("PUT", "/teams", obj{"teams": left}); len(v.Teams) != 2 || len(v.Players) != 8 {
		t.Fatalf("%d teams, %d players", len(v.Teams), len(v.Players))
	}
}
