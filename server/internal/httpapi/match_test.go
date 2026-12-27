package httpapi

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/stats"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

type game struct {
	*club
	id     string
	seq    int
	epoch  int
	home   engine.Team
	away   engine.Team
	events []engine.Event
}

func (c *club) cricketMatch(kind string, person string) *game {
	c.t.Helper()
	guests := func(names ...string) (out []obj) {
		for _, n := range names {
			out = append(out, obj{"name": n, "starting": true})
		}
		return out
	}
	home := append([]obj{{"person_id": person, "starting": true}}, guests("Dev Rao", "Gopal Nair")...)
	v := into[matches.View](c.send("head", "POST", "/matches", obj{
		"academy_id": c.id, "batch_id": c.batchA, "kind": kind, "sport": "cricket", "starts_at": c.now,
		"rules": obj{"overs": 1, "players": 3, "max_overs_per_bowler": 1},
		"teams": []obj{{"name": "Tigers", "players": home}, {"name": "Lions", "players": guests("Lal One", "Lee Two", "Leo Three")}},
	}))
	if v.Live.Status != matches.Ready {
		c.t.Fatalf("status %s", v.Live.Status)
	}
	return &game{club: c, id: v.Live.ID, epoch: 1, home: v.Setup.Lineups[0], away: v.Setup.Lineups[1]}
}

func (g *game) event(kind string, payload any) engine.Event {
	g.seq++
	raw, _ := json.Marshal(payload)
	g.now = g.now.Add(20 * time.Second)
	e := engine.Event{ID: uuid.NewV7().String(), MatchID: g.id, Seq: g.seq, Epoch: g.epoch, Type: kind, Version: 1, Payload: raw, OccurredAt: g.now}
	g.events = append(g.events, e)
	return e
}

func (g *game) post(user, device string, events ...engine.Event) reply {
	g.t.Helper()
	return g.send(user, "POST", "/matches/"+g.id+"/events", obj{"device_id": device, "events": events})
}

func (g *game) claim(user, device string) {
	g.t.Helper()
	g.send(user, "POST", "/matches/"+g.id+"/lock", obj{"action": "claim", "device_id": device}).want(200)
}

func (g *game) ball(striker, other, bowler engine.Player, runs int) engine.Event {
	return g.event("cricket.ball", engine.CricketBall{
		Striker:    striker.ID,
		NonStriker: other.ID,
		Bowler:     bowler.ID,
		BatRuns:    runs,
		Boundary:   runs == 4 || runs == 6,
	})
}

func (g *game) firstInnings(runs ...int) []engine.Event {
	h, a := g.home.Players, g.away.Players
	out := []engine.Event{
		g.event("cricket.toss", engine.CricketToss{Winner: g.home.ID, Decision: "bat"}),
		g.event("cricket.innings_start", engine.CricketOpen{Batting: g.home.ID, Striker: h[0].ID, NonStriker: h[1].ID, Bowler: a[0].ID}),
	}
	for _, r := range runs {
		out = append(out, g.ball(h[0], h[1], a[0], r))
	}
	return out
}

func (g *game) secondInnings(runs ...int) []engine.Event {
	h, a := g.home.Players, g.away.Players
	out := []engine.Event{g.event("cricket.innings_start", engine.CricketOpen{Batting: g.away.ID, Striker: a[0].ID, NonStriker: a[1].ID, Bowler: h[0].ID})}
	for _, r := range runs {
		out = append(out, g.ball(a[0], a[1], h[0], r))
	}
	return out
}

func (g *game) show(user string) matches.View {
	g.t.Helper()
	return into[matches.View](g.send(user, "GET", "/matches/"+g.id, nil))
}

func (g *game) play(user string, first, second []int) {
	g.t.Helper()
	g.claim(user, "d")
	out := into[matches.EventsResult](g.post(user, "d", append(g.firstInnings(first...), g.secondInnings(second...)...)...))
	if out.Stopped != nil {
		g.t.Fatalf("stopped: %+v", out.Stopped)
	}
	g.now = g.now.Add(3 * time.Minute)
	g.Jobs.RunDue(g.t.Context())
}

func TestScoringStoresGoodEventsAndExplainsTheFirstBadOne(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	g := c.cricketMatch("official", c.asha)
	events := g.firstInnings(4, 0)
	g.post("coach", "d1", events...).wantCode(409, "not_scorer")
	g.post("bo", "d1", events...).want(403)
	g.claim("coach", "d1")
	if out := into[matches.EventsResult](g.post("coach", "d1", events...)); out.Seq != 4 || out.Stored != 4 || out.Status != matches.Live {
		t.Fatalf("got %+v", out)
	}
	if out := into[matches.EventsResult](g.post("coach", "d1", events...)); out.Seq != 4 || out.Stored != 0 {
		t.Fatalf("repeat got %+v", out)
	}
	good := g.ball(g.home.Players[0], g.home.Players[1], g.away.Players[0], 2)
	bad := g.event("cricket.ball", engine.CricketBall{Striker: "nobody", NonStriker: g.home.Players[1].ID, Bowler: g.away.Players[0].ID})
	out := into[matches.EventsResult](g.post("coach", "d1", good, bad))
	if out.Seq != 5 || out.Stored != 1 || out.Stopped == nil || out.Stopped.EventID != bad.ID {
		t.Fatalf("got %+v", out)
	}
	bad.ID, bad.Seq = uuid.NewV7().String(), 9
	g.post("coach", "d1", bad).wantCode(409, "seq_conflict")
}

func TestHandoverTakeoverAndLateEvents(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	g := c.cricketMatch("official", c.asha)
	lock := "/matches/" + g.id + "/lock"
	g.claim("coach", "d1")
	g.post("coach", "d1", g.firstInnings(1)...).want(200)
	c.send("coach", "POST", lock, obj{"action": "offer", "device_id": "d1", "seq": 2}).wantCode(409, "sync_first")
	code := into[matches.LockResult](c.send("coach", "POST", lock, obj{"action": "offer", "device_id": "d1", "seq": 3})).Code
	c.send("outsider", "POST", lock, obj{"action": "accept", "device_id": "d2", "code": "wrong"}).wantCode(409, "handover_expired")
	if got := into[matches.LockResult](c.send("outsider", "POST", lock, obj{"action": "accept", "device_id": "d2", "code": code})); got.Epoch != 2 || got.Seq != 3 {
		t.Fatalf("got %+v", got)
	}
	c.send("bo", "POST", lock, obj{"action": "accept", "device_id": "d3", "code": code}).wantCode(409, "handover_expired")

	late := g.ball(g.home.Players[1], g.home.Players[0], g.away.Players[0], 6)
	g.epoch = 2
	g.seq--
	fresh := g.ball(g.home.Players[1], g.home.Players[0], g.away.Players[0], 0)
	g.post("outsider", "d2", fresh).want(200)
	c.send("outsider", "POST", lock, obj{"action": "takeover", "device_id": "d2"}).want(403)
	c.send("head", "POST", lock, obj{"action": "takeover", "device_id": "d9"}).want(200)

	out := into[matches.EventsResult](g.post("coach", "d1", late))
	if out.Reviewed != 1 || out.Stored != 0 || out.Epoch != 3 {
		t.Fatalf("got %+v", out)
	}
	if again := into[matches.EventsResult](g.post("coach", "d1", late)); again.Reviewed != 0 {
		t.Fatalf("got %+v", again)
	}
	if v := g.show("coach"); v.Reviews != 1 || v.Live.Seq != 4 {
		t.Fatalf("reviews %d seq %d", v.Reviews, v.Live.Seq)
	}
	c.send("coach", "POST", "/matches/"+g.id+"/reviews/"+late.ID+"/add", nil).want(200)
	if v := g.show("coach"); v.Reviews != 0 || v.Live.Seq != 5 {
		t.Fatalf("reviews %d seq %d", v.Reviews, v.Live.Seq)
	}
}

func TestFinishedMatchRebuildsStatsAndCanBeCorrected(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	g := c.cricketMatch("official", c.asha)
	g.play("coach", []int{4, 4, 0, 0, 2, 0}, []int{1})
	v := g.show("coach")
	if v.Live.Status != matches.Live {
		t.Fatalf("status %s", v.Live.Status)
	}
	h, a := g.home.Players, g.away.Players
	g.post("coach", "d", g.ball(a[1], a[0], h[0], 0), g.ball(a[1], a[0], h[0], 0), g.ball(a[1], a[0], h[0], 0), g.ball(a[1], a[0], h[0], 0), g.ball(a[1], a[0], h[0], 0)).want(200)
	if v = g.show("coach"); v.Live.Status != matches.Finished || v.Live.Winner != g.home.ID {
		t.Fatalf("got %+v", v.Live)
	}
	g.now = g.now.Add(3 * time.Minute)
	g.Jobs.RunDue(t.Context())
	runs := func() string {
		s := into[stats.PersonStats](c.send("asha", "GET", "/me/stats/cricket", nil))
		if s.Card.Matches != 1 || s.Card.Unlocked {
			t.Fatalf("card %+v", s.Card)
		}
		return s.Stats[2].Text
	}
	if runs() != "10" {
		t.Fatalf("runs %s", runs())
	}
	fix, _ := json.Marshal(engine.CricketBall{Striker: h[0].ID, NonStriker: h[1].ID, Bowler: a[0].ID, BatRuns: 6, Boundary: true})
	amend := g.event(engine.Amend, obj{"target": g.events[3].ID, "type": "cricket.ball", "payload": json.RawMessage(fix)})
	g.post("asha", "x", amend).want(403)
	g.post("coach", "laptop", amend).want(200)
	g.Jobs.RunDue(t.Context())
	if runs() != "12" {
		t.Fatalf("runs after correction %s", runs())
	}
	breaks := g.event(engine.Amend, obj{
		"target":  g.events[1].ID,
		"type":    "cricket.innings_start",
		"payload": engine.CricketOpen{Batting: g.home.ID, Striker: h[2].ID, NonStriker: h[1].ID, Bowler: a[0].ID},
	})
	if out := into[matches.EventsResult](g.post("coach", "laptop", breaks)); out.Stopped == nil || out.Stopped.Code != "breaks_later_event" || out.Stopped.Breaks == "" {
		t.Fatalf("got %+v", out.Stopped)
	}
	c.send("coach", "POST", "/matches/"+g.id+"/status", obj{"status": "confirmed"}).want(200)
	g.seq--
	g.post("coach", "laptop", g.event(engine.Void, obj{"target": amend.ID})).wantCode(409, "match_closed")

	history := into[[]matches.HistoryRow](c.send("coach", "GET", "/matches/"+g.id+"/history", nil))
	if len(history) != 16 || history[0].By != "Chitra Coach" || !history[3].Amended {
		t.Fatalf("history %d %+v", len(history), history[3])
	}
	ghost := into[stats.Ghost](c.send("asha", "GET", "/me/ghost/cricket", nil))
	if ghost.Current == nil || ghost.Current.Total != 12 || ghost.Past != nil {
		t.Fatalf("ghost %+v", ghost)
	}
	changed, err := c.Stats.RebuildAndCompare(t.Context())
	if err != nil || len(changed) != 0 {
		t.Fatalf("rebuild changed %v %v", changed, err)
	}
}

func TestPracticeStaysSeparateUntilTheTypeChanges(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	g := c.cricketMatch("practice", c.asha)
	g.play("coach", []int{4, 4, 0, 0, 2, 0}, []int{6, 6})
	if s := into[stats.PersonStats](c.send("asha", "GET", "/me/stats/cricket", nil)); s.Card.Matches != 0 || len(s.Scopes) != 1 || s.Scopes[0].Key != "practice" {
		t.Fatalf("got %+v", s.Scopes)
	}
	c.send("asha", "PUT", "/matches/"+g.id+"/kind", obj{"kind": "official"}).want(403)
	c.send("coach", "PUT", "/matches/"+g.id+"/kind", obj{"kind": "official"}).want(204)
	c.Jobs.RunDue(t.Context())
	if s := into[stats.PersonStats](c.send("asha", "GET", "/me/stats/cricket", nil)); s.Card.Matches != 1 {
		t.Fatalf("got %+v", s.Card)
	}
}

func TestGuestCanBeLinkedLater(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	g := c.cricketMatch("official", c.asha)
	g.play("coach", []int{4, 4, 0, 0, 2, 0}, []int{6, 6})
	path := "/matches/" + g.id + "/players/" + g.away.Players[0].ID + "/person"
	c.send("coach", "PUT", path, obj{"person_id": c.bo}).wantCode(422, "not_a_student")
	c.send("head", "PUT", path, obj{"person_id": c.asha}).wantCode(409, "listed_twice")
	c.send("head", "PUT", path, obj{"person_id": c.bo}).want(200)
	c.Jobs.RunDue(t.Context())
	if s := into[stats.PersonStats](c.send("bo", "GET", "/me/stats/cricket", nil)); s.Card.Matches != 1 || s.Bests[0].Value != 12 {
		t.Fatalf("got %+v", s)
	}
}

func TestPublicPageHidesChildrensNamesAndStreams(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	g := c.cricketMatch("official", c.asha)
	g.claim("coach", "d")
	g.post("coach", "d", g.firstInnings(4)...).want(200)
	token := g.show("coach").PublicToken
	c.send("", "GET", "/public/matches/"+token, nil).want(404)
	c.send("coach", "PUT", "/matches/"+g.id+"/sharing", obj{"public": true}).want(200)
	body := c.send("", "GET", "/public/matches/"+token, nil).want(200).Body.String()
	if strings.Contains(body, "Asha") || strings.Contains(body, "Rao") || !strings.Contains(body, "Dev R") || !strings.Contains(body, "Player 1") {
		t.Fatalf("names leaked: %s", body)
	}
	c.consent(c.asha)
	if body := c.send("", "GET", "/public/matches/"+token, nil).Body.String(); !strings.Contains(body, "Asha P") || strings.Contains(body, "Patil") {
		t.Fatal("consented player should show as Asha P")
	}

	srv := httptest.NewServer(c.Handler)
	defer srv.Close()
	res, err := http.Get(srv.URL + "/api/v1/public/matches/" + token + "/stream")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	lines := bufio.NewScanner(res.Body)
	lines.Buffer(nil, 1<<20)
	next := func() (m matches.LiveMatch) {
		for lines.Scan() {
			if data, ok := strings.CutPrefix(lines.Text(), "data: "); ok {
				if err := json.Unmarshal([]byte(data), &m); err != nil {
					t.Fatal(err)
				}
				return m
			}
		}
		t.Fatal("stream ended")
		return m
	}
	if m := next(); m.Seq != 3 {
		t.Fatalf("first message seq %d", m.Seq)
	}
	g.post("coach", "d", g.ball(g.home.Players[0], g.home.Players[1], g.away.Players[0], 6)).want(200)
	if m := next(); m.Seq != 4 {
		t.Fatalf("second message seq %d", m.Seq)
	}
}

func TestSoloPlayerScoresTheirOwnMatch(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	body := func(second string) obj {
		return obj{"kind": "official", "sport": "cricket", "starts_at": c.now, "teams": []obj{
			{"name": "Us", "players": []obj{{"person_id": c.outsider, "starting": true}, {"person_id": second, "name": "Friend", "starting": true}}},
			{"name": "Them", "players": []obj{{"name": "A", "starting": true}, {"name": "B", "starting": true}}},
		}}
	}
	c.send("outsider", "POST", "/matches", body(c.bo)).wantCode(422, "not_allowed")
	v := into[matches.View](c.send("outsider", "POST", "/matches", body("")))
	c.send("outsider", "POST", "/matches/"+v.Live.ID+"/lock", obj{"action": "claim", "device_id": "p"}).want(200)
	c.send("head", "GET", "/matches/"+v.Live.ID, nil).want(403)
	if list := into[[]db.ListMyMatchesRow](c.send("outsider", "GET", "/matches", nil)); len(list) != 1 || list[0].Home != "Us" {
		t.Fatalf("got %+v", list)
	}
}

func TestWalkoverAndResultNotice(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	g := c.cricketMatch("official", c.asha)
	c.send("coach", "POST", "/matches/"+g.id+"/status", obj{"status": "walkover"}).wantCode(422, "no_winner")
	c.send("coach", "POST", "/matches/"+g.id+"/status", obj{"status": "walkover", "winner": g.away.ID}).want(200)
	if v := g.show("coach"); v.Live.Summary != "Lions won by walkover" {
		t.Fatalf("got %+v", v.Live)
	}
	c.send("coach", "POST", "/matches/"+g.id+"/status", obj{"status": "live"}).want(200)
	if v := g.show("coach"); v.Live.Status != matches.Ready || v.Live.Winner != "" {
		t.Fatalf("got %+v", v.Live)
	}
}

func TestMatchListsShowTheNearestAndPageThroughTies(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	today := c.now
	for i := range 52 {
		c.now = today.AddDate(0, 0, 52-i/2)
		c.cricketMatch("official", c.asha)
	}
	at := "/academies/" + c.id + "/matches"
	coming := into[[]db.ListAcademyMatchesRow](c.send("head", "GET", at, nil))
	if len(coming) != 50 || coming[0].StartsAt != store.Stamp(today.AddDate(0, 0, 27)) {
		t.Fatalf("%d matches from %s", len(coming), coming[0].StartsAt)
	}
	if err := c.Store.Exec(t.Context(), "UPDATE match SET status = 'finished'"); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	query := "?past=1"
	for pages := range 3 {
		page := into[[]db.ListAcademyMatchesRow](c.send("head", "GET", at+query, nil))
		for _, m := range page {
			seen[m.ID] = true
		}
		if len(page) < 50 {
			break
		}
		if pages == 0 {
			page = page[:49]
		}
		last := page[len(page)-1]
		query = "?past=1&before=" + last.StartsAt + "&before_id=" + last.ID
	}
	if len(seen) != 52 {
		t.Fatalf("paging showed %d of 52 matches", len(seen))
	}
}
