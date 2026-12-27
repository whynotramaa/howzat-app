package httpapi

import (
	"bytes"
	"fmt"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/whynotramaa/howzat-app/server/internal/bidding"
	"github.com/whynotramaa/howzat-app/server/internal/league"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/tournaments"
)

type cup struct {
	*club
	id     string
	ground string
}

type cupPlan struct {
	format string
	teams  int
	size   int
	days   int
	groups int
	method string
}

func (c *club) cup(p cupPlan) *cup {
	c.t.Helper()
	ground := into[db.Ground](c.send("head", "POST", c.at("/grounds"), obj{"name": "Main", "slots": 1, "opens": "08:00", "closes": "20:00"})).ID
	base := into[tournaments.Defaults](c.send("head", "GET", c.at("/tournaments/defaults"), nil))
	v := into[tournaments.View](c.send("head", "POST", c.at("/tournaments"), obj{
		"name": "Winter Cup", "format": p.format, "starts_on": "2026-12-26", "ends_on": fmt.Sprintf("2026-12-%d", 25+p.days), "team_count": p.teams, "squad_size": p.size,
		"settings": obj{
			"rules":         obj{"overs": 1, "players": 3, "max_overs_per_bowler": 1},
			"groups":        p.groups,
			"advance":       1,
			"points":        base.Points,
			"tiebreakers":   base.Tiebreakers,
			"match_minutes": 60,
			"rest_minutes":  30,
			"grounds":       []string{ground},
			"method":        p.method,
		},
	}))
	k := &cup{club: c, id: v.ID, ground: ground}
	var teams []obj
	for i := range p.teams {
		teams = append(teams, obj{"name": fmt.Sprintf("Team %d", i+1)})
	}
	k.do("PUT", "/teams", obj{"teams": teams})
	return k
}

func (k *cup) path(p string) string { return k.at("/tournaments/" + k.id + p) }

func (k *cup) do(method, path string, body any) tournaments.View {
	k.t.Helper()
	return into[tournaments.View](k.send("head", method, k.path(path), body))
}

func (k *cup) show() tournaments.View { return k.do("GET", "", nil) }

func (k *cup) enrol(n int) {
	k.t.Helper()
	var ids []string
	for i := range n {
		ids = append(ids, into[obj](k.send("head", "POST", k.at("/people"), obj{
			"name":       fmt.Sprintf("Player %c", 'A'+i),
			"birth_date": "2000-01-01",
			"batches":    []string{k.batchB},
		}))["id"].(string))
	}
	k.do("POST", "/players", obj{"people": ids})
}

func (k *cup) balanced(n int) {
	k.enrol(n)
	k.do("POST", "/balance", nil)
}

func (k *cup) win(f tournaments.Fixture, home bool) {
	k.t.Helper()
	if start, err := time.Parse(time.RFC3339, f.StartsAt); err == nil && start.After(k.now) {
		k.now = start
	}
	v := into[matches.View](k.send("head", "GET", "/matches/"+f.MatchID, nil))
	g := &game{club: k.club, id: f.MatchID, epoch: 1, home: v.Setup.Lineups[0], away: v.Setup.Lineups[1]}
	if home {
		g.play("head", []int{4, 4, 0, 0, 2, 0}, []int{0, 0, 2, 0, 0, 0})
	} else {
		g.play("head", []int{0, 0, 2, 0, 0, 0}, []int{6})
	}
}

func fixture(v tournaments.View, stage string, round, position int) tournaments.Fixture {
	return v.Fixtures[slices.IndexFunc(v.Fixtures, func(f tournaments.Fixture) bool {
		return f.Stage == stage && f.Round == round && f.Position == position
	})]
}

func TestLeagueRunsFromSquadsToAwards(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "league", teams: 3, size: 4, days: 2, method: "balance"})
	c.send("coach", "PUT", k.path("/teams"), obj{"teams": []obj{}}).want(403)
	c.send("head", "POST", k.path("/fixtures"), nil).wantCode(422, "small_squad")
	k.balanced(9)
	for _, team := range k.show().Teams {
		if team.Size != 3 || team.Total != 150 {
			t.Fatalf("got %+v", team)
		}
	}
	v := k.do("POST", "/fixtures", nil)
	if v.Status != tournaments.Scheduled || len(v.Fixtures) != 3 {
		t.Fatalf("got %s with %d fixtures", v.Status, len(v.Fixtures))
	}
	first := v.Fixtures[0]
	k.win(first, true)
	v = k.show()
	if v.Status != tournaments.Live || v.Standings[0].TeamID != first.Home || v.Standings[0].Points != 2 || v.Standings[0].Extra != "+8.000" {
		t.Fatalf("got %s %+v", v.Status, v.Standings)
	}
	if got := fixture(v, "league", first.Round, first.Position); got.Outcome != league.Played || got.HomeScore == "" {
		t.Fatalf("got %+v", got)
	}
	c.send("head", "PUT", k.path("/points"), obj{"points": v.Settings.Points, "tiebreakers": v.Settings.Tiebreakers}).wantCode(409, "started")
	c.send("head", "POST", k.path("/fixtures"), nil).wantCode(409, "wrong_stage")
	for _, f := range v.Fixtures[1:] {
		k.win(f, true)
	}
	v = k.show()
	if v.Status != tournaments.Finished || len(v.Boards) == 0 || v.Boards[0].Leaders[0].Value < 8 || len(v.Suggested) != 3 {
		t.Fatalf("got %s %+v %+v", v.Status, v.Boards, v.Suggested)
	}
	if v = k.do("PUT", "/award", obj{"player": v.Suggested[0].Player}); v.BestPlayer != v.Suggested[0].Player {
		t.Fatal("award not kept")
	}
	if diff, err := c.Stats.RebuildAndCompare(t.Context()); err != nil || len(diff) > 0 {
		t.Fatalf("rebuild differs: %v %v", diff, err)
	}

	public := into[tournaments.View](c.send("", "GET", "/public/tournaments/"+v.PublicToken, nil))
	if public.Manage || public.PublicToken != "" || public.Players[0].PersonID != "" || public.Fixtures[0].MatchToken == "" || public.Fixtures[0].MatchID != "" {
		t.Fatalf("public page leaks: %+v", public)
	}
	if b := c.send("head", "GET", k.path("/poster"), nil).want(200).Body.Bytes(); !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatal("not a PDF")
	}
	k.do("PUT", "/sharing", obj{"public": false})
	c.send("", "GET", "/public/tournaments/"+v.PublicToken, nil).want(404)
}

func TestLevelTeamsNeedADrawOfLots(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "league", teams: 3, size: 3, days: 2, method: "balance"})
	k.balanced(9)
	for _, f := range k.do("POST", "/fixtures", nil).Fixtures {
		c.send("head", "POST", "/matches/"+f.MatchID+"/status", obj{"status": "cancelled"}).want(200)
	}
	c.Jobs.RunDue(t.Context())
	v := k.show()
	if v.Status != tournaments.Finished || v.Standings[0].Points != 2 || !v.Standings[0].Tied {
		t.Fatalf("got %s %+v", v.Status, v.Standings)
	}
	last := v.Standings[2].TeamID
	k.send("head", "PUT", k.path("/lots"), obj{"teams": []string{last}}).wantCode(422, "not_level")
	v = k.do("PUT", "/lots", obj{"teams": []string{last, v.Standings[0].TeamID, v.Standings[1].TeamID}})
	if v.Standings[0].TeamID != last || v.Standings[0].Tied {
		t.Fatalf("lots ignored: %+v", v.Standings)
	}
}

func TestKnockoutAdvancesAndCorrectsWinners(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "knockout", teams: 3, size: 3, days: 2, method: "manual"})
	k.balanced(9)
	v := k.do("POST", "/fixtures", nil)
	seed, semi := v.Teams[0].ID, fixture(v, "knockout", 1, 2)
	final := fixture(v, "knockout", 2, 1)
	if fixture(v, "knockout", 1, 1).Winner != seed || final.Home != seed || final.Away != "" || final.MatchID != "" || final.StartsAt <= semi.EndsAt {
		t.Fatalf("got %+v", v.Fixtures)
	}
	k.win(semi, true)
	v = k.show()
	if final = fixture(v, "knockout", 2, 1); final.Away != semi.Home || final.MatchID == "" {
		t.Fatalf("winner did not advance: %+v", final)
	}
	c.send("head", "POST", "/matches/"+semi.MatchID+"/status", obj{"status": "confirmed"}).want(200)
	c.send("head", "POST", "/matches/"+semi.MatchID+"/status", obj{"status": "finished"}).want(200)
	view := into[matches.View](c.send("head", "GET", "/matches/"+semi.MatchID, nil))
	k.send("head", "POST", "/matches/"+semi.MatchID+"/status", obj{"status": "walkover", "winner": view.Setup.Lineups[1].ID}).wantCode(409, "bad_status")

	k.win(final, false)
	v = k.show()
	if v.Status != tournaments.Finished || fixture(v, "knockout", 2, 1).Winner != semi.Home {
		t.Fatalf("got %s", v.Status)
	}
}

func TestChangedResultReplacesTheNextMatch(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "knockout", teams: 3, size: 3, days: 2, method: "manual"})
	k.balanced(9)
	semi := fixture(k.do("POST", "/fixtures", nil), "knockout", 1, 2)
	v := into[matches.View](c.send("head", "GET", "/matches/"+semi.MatchID, nil))
	walkover := func(side int) tournaments.Fixture {
		c.send("head", "POST", "/matches/"+semi.MatchID+"/status", obj{"status": "walkover", "winner": v.Setup.Lineups[side].ID}).want(200)
		c.Jobs.RunDue(t.Context())
		return fixture(k.show(), "knockout", 2, 1)
	}
	one := walkover(0)
	c.send("head", "POST", "/matches/"+semi.MatchID+"/status", obj{"status": "live"}).want(200)
	c.Jobs.RunDue(t.Context())
	if f := fixture(k.show(), "knockout", 2, 1); f.Away != "" || f.MatchID != "" {
		t.Fatalf("final kept its team: %+v", f)
	}
	two := walkover(1)
	if one.Away != semi.Home || two.Away != semi.Away || one.MatchID == two.MatchID {
		t.Fatalf("got %+v then %+v", one, two)
	}
	c.send("head", "GET", "/matches/"+one.MatchID, nil).want(404)
}

func TestGroupsFeedTheKnockout(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "groups", teams: 4, size: 3, days: 2, groups: 2, method: "manual"})
	k.balanced(12)
	v := k.do("POST", "/fixtures", nil)
	for _, f := range v.Fixtures {
		if f.Stage == "group" {
			k.win(f, true)
		}
	}
	v = k.show()
	final := fixture(v, "knockout", 1, 1)
	if final.MatchID == "" || final.Home != v.Standings[0].TeamID || final.Away != v.Standings[2].TeamID {
		t.Fatalf("got %+v with %+v", final, v.Standings)
	}
}

func TestMovingAFixtureChecksClashesAndTellsBothTeams(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "league", teams: 3, size: 4, days: 2, method: "manual"})
	k.balanced(8)
	v := k.do("POST", "/players", obj{"people": []string{c.bo}})
	bo := v.Players[slices.IndexFunc(v.Players, func(p tournaments.Player) bool { return p.PersonID == c.bo })]
	small := v.Teams[slices.IndexFunc(v.Teams, func(o tournaments.Team) bool { return o.Size == 2 })].ID
	k.do("POST", "/moves", obj{"moves": []obj{{"player": bo.ID, "team_id": small}}})
	v = k.do("POST", "/fixtures", nil)
	i := slices.IndexFunc(v.Fixtures, func(f tournaments.Fixture) bool { return f.Home == small || f.Away == small })
	mine, other := v.Fixtures[i], v.Fixtures[(i+1)%3]
	move := func(at string) reply {
		return c.send("head", "PUT", k.path("/fixtures/"+mine.ID), obj{"starts_at": at, "ground_id": k.ground})
	}
	move(other.StartsAt).wantCode(409, "cannot_fit")
	move("2026-12-27T20:00:00Z").wantCode(409, "cannot_fit")
	v = into[tournaments.View](move("2026-12-27T10:00:00Z"))
	if f := v.Fixtures[i]; f.StartsAt[:16] != "2026-12-27T10:00" {
		t.Fatalf("got %+v", f)
	}
	c.Jobs.RunDue(t.Context())
	told := into[[]db.Notification](c.send("bo", "GET", "/me/notifications", nil))
	if !slices.ContainsFunc(told, func(n db.Notification) bool { return n.Link == "/matches/"+mine.MatchID }) {
		t.Fatalf("got %+v", told)
	}
}

func TestScheduleSaysWhatBlocksIt(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "league", teams: 6, size: 3, days: 1, method: "manual"})
	k.balanced(18)
	c.send("head", "POST", k.path("/fixtures"), nil).wantCode(409, "cannot_fit")
	if v := k.show(); v.Status != tournaments.Teams || len(v.Fixtures) != 0 {
		t.Fatalf("a failed schedule left %d fixtures", len(v.Fixtures))
	}
}

func TestCaptainsPickInSnakeOrder(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "league", teams: 2, size: 3, days: 1, method: "captains"})
	k.enrol(5)
	v := k.do("POST", "/players", obj{"people": []string{c.bo}})
	k.send("head", "POST", k.path("/picking"), nil).wantCode(422, "no_captain")
	bo := slices.IndexFunc(v.Players, func(p tournaments.Player) bool { return p.PersonID == c.bo })
	other := (bo + 1) % 6
	v = k.do("PUT", "/teams", obj{"teams": []obj{
		{"id": v.Teams[0].ID, "name": "One", "captain": v.Players[bo].ID},
		{"id": v.Teams[1].ID, "name": "Two", "captain": v.Players[other].ID},
	}})
	v = k.do("POST", "/picking", nil)
	want := []int{0, 1, 1, 0}
	for n, team := range want {
		if v.Turn == nil || v.Turn.TeamID != v.Teams[team].ID {
			t.Fatalf("pick %d: %+v", n+1, v.Turn)
		}
		open := v.Players[slices.IndexFunc(v.Players, func(p tournaments.Player) bool { return p.TeamID == "" })].ID
		if team == 1 {
			c.send("bo", "POST", k.path("/picks"), obj{"player": open}).wantCode(409, "not_your_turn")
			v = k.do("POST", "/picks", obj{"player": open})
		} else {
			c.send("bo", "POST", k.path("/picks"), obj{"player": open}).want(200)
			v = k.show()
		}
		if n == 1 {
			if back := k.do("DELETE", "/picks", nil); back.Turn.TeamID != v.Teams[1].ID {
				t.Fatalf("undo gave %+v", back.Turn)
			}
			v = k.do("POST", "/picks", obj{"player": open})
		}
	}
	if v.Turn != nil || v.Teams[0].Size != 3 || v.Teams[1].Size != 3 {
		t.Fatalf("got %+v %+v", v.Turn, v.Teams)
	}
}

func TestAuctionMovesSquadsIntoTheTournament(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "league", teams: 2, size: 3, days: 1, method: "auction"})
	k.enrol(6)
	settings := obj{"purse": 100, "base": 10, "increments": []int{5, 10}, "min_squad": 3, "max_squad": 3}
	a := into[tournaments.AuctionView](c.send("head", "POST", k.path("/auctions"), obj{"settings": settings}))
	at := c.at("/auctions/" + a.ID)
	c.send("head", "POST", at+"/start", nil).wantCode(409, "bad_increments")
	settings["increments"] = []int{5, 10, 20}
	c.send("head", "PUT", at, obj{"settings": settings}).want(200)
	a = into[tournaments.AuctionView](c.send("head", "POST", at+"/start", nil))
	queue := slices.Clone(a.State.Queue)
	c.send("head", "PUT", at, obj{"settings": settings}).wantCode(409, "locked")
	c.send("head", "PUT", k.path("/teams"), obj{"teams": []obj{}}).wantCode(409, "auction_running")
	send := func(kind, team string, amount int) reply {
		return c.send("head", "POST", at+"/events", obj{"id": uuid.NewV7().String(), "seq": a.State.Seq + 1, "type": kind, "team": team, "amount": amount})
	}
	do := func(kind, team string, amount int) {
		t.Helper()
		a = into[tournaments.AuctionView](send(kind, team, amount))
	}
	red, blue := a.Teams[0].ID, a.Teams[1].ID
	do(bidding.LotOpened, "", 0)
	do(bidding.Bid, red, 10)
	send(bidding.Bid, red, 15).wantCode(409, "already_leads")
	do(bidding.Bid, blue, 15)
	do(bidding.Voided, "", 0)
	if a.State.Leader != red || a.State.Player != queue[0] {
		t.Fatalf("got %+v", a.State)
	}
	do(bidding.Sold, "", 0)
	for i, team := range []string{blue, red, blue, red, blue} {
		do(bidding.LotOpened, "", 0)
		if a.State.Player != queue[i+1] {
			t.Fatal("the drawn order changed")
		}
		do(bidding.Bid, team, 10)
		do(bidding.Sold, "", 0)
	}
	screen := into[tournaments.AuctionView](c.send("", "GET", "/public/auctions/"+a.ScreenToken, nil))
	if screen.Control || screen.ScreenToken != "" || screen.State.Teams[0].Left != 70 || screen.Sport != "cricket" || screen.Players[0].PersonID != "" || a.Players[0].PersonID == "" {
		t.Fatalf("got %+v", screen)
	}
	do(bidding.Finished, "", 0)
	v := k.show()
	if v.Teams[0].Size != 3 || v.Teams[1].Size != 3 || v.Players[0].Price != 10 {
		t.Fatalf("got %+v", v.Teams)
	}
	k.do("POST", "/fixtures", nil)
}

func TestOnlyTheAuctioneerControlsTheAuction(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	k := c.cup(cupPlan{format: "league", teams: 2, size: 3, days: 1, method: "auction"})
	k.enrol(6)
	c.send("head", "PATCH", c.at("/coaches/"+c.coach), obj{"batches": []string{c.batchA}, "runs_tournaments": true}).want(200)
	settings := obj{"purse": 100, "base": 10, "increments": []int{5, 10, 20}, "min_squad": 3, "max_squad": 3}
	a := into[tournaments.AuctionView](c.send("coach", "POST", k.path("/auctions"), obj{"settings": settings}))
	at := c.at("/auctions/" + a.ID)
	c.send("bo", "GET", at, nil).want(404)
	c.send("coach", "POST", at+"/start", nil).want(200)
	event := obj{"id": uuid.NewV7().String(), "seq": 2, "type": bidding.LotOpened}
	c.send("head", "POST", at+"/events", event).wantCode(409, "not_auctioneer")
	c.send("head", "POST", at+"/control", nil).want(200)
	c.send("head", "POST", at+"/events", event).want(200)
	c.send("head", "POST", at+"/events", event).want(200)
	c.send("coach", "POST", at+"/events", obj{"id": uuid.NewV7().String(), "seq": 3, "type": bidding.Unsold}).wantCode(409, "not_auctioneer")
	c.send("head", "POST", at+"/events", obj{"id": uuid.NewV7().String(), "seq": 2, "type": bidding.Unsold}).wantCode(409, "seq_conflict")
	if v := into[tournaments.AuctionView](c.send("bo", "GET", at, nil)); v.State.Seq != 2 || v.Control || v.Players[0].Score != 0 {
		t.Fatalf("got %+v", v)
	}
}
