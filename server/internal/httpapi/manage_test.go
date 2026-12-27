package httpapi

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/academy"
	"github.com/whynotramaa/howzat-app/server/internal/fees"
	"github.com/whynotramaa/howzat-app/server/internal/lineup"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/progress"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

func (c *club) squad(user, query string) (names []string) {
	c.t.Helper()
	for _, s := range into[[]academy.StudentRow](c.send(user, "GET", c.at("/people"+query), nil)) {
		names = append(names, s.Name)
	}
	return names
}

func TestArchivedStudentsAreListedApart(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.send("head", "PUT", c.at("/people/"+c.asha+"/status"), obj{"status": "archived"}).want(204)
	if got := c.squad("head", "?status=archived"); len(got) != 1 || got[0] != "Asha Patil" {
		t.Fatalf("archived list shows %v", got)
	}
	if got := c.squad("head", ""); len(got) != 1 || got[0] != "Bo Iyer" {
		t.Fatalf("head sees %v", got)
	}
}

func TestArchivingABatchStopsItsSessionsAndFees(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.send("head", "POST", c.at("/series"), obj{
		"batch_id":   c.batchA,
		"title":      "Nets",
		"weekdays":   []int{1, 4},
		"start_time": "17:00",
		"end_time":   "18:00",
		"starts_on":  "2026-12-01",
	}).want(200)
	if due := c.charge("monthly", 28, obj{"batch_id": c.batchA, "starts_on": "2026-12-01"}); len(due) == 0 {
		t.Fatal("no fee was raised")
	}
	c.send("coach", "DELETE", c.at("/batches/"+c.batchA), nil).want(403)
	c.send("head", "DELETE", c.at("/batches/"+c.batchA), nil).want(204)
	c.send("head", "DELETE", c.at("/batches/nowhere"), nil).want(404)
	c.tick(24 * time.Hour)
	c.Jobs.RunDue(t.Context())
	span := "/sessions?from=" + c.now.UTC().Format(time.RFC3339) + "&to=" + c.now.AddDate(0, 0, 21).UTC().Format(time.RFC3339)
	if left := into[[]schedule.SessionView](c.send("head", "GET", c.at(span), nil)); len(left) != 0 {
		t.Fatalf("%d sessions still planned", len(left))
	}
	if owed := into[[]fees.Item](c.send("head", "GET", c.at("/fees"), nil)); len(owed) != 0 {
		t.Fatalf("still charged: %+v", owed)
	}
	if got := c.squad("head", ""); len(got) != 2 {
		t.Fatalf("students were lost: %v", got)
	}
	if got := c.squad("coach", ""); len(got) != 0 {
		t.Fatalf("coach still sees %v", got)
	}
}

func TestGroundsAndBatchesAreChecked(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	good := obj{"name": "Main", "slots": 2, "opens": "06:00", "closes": "20:00"}
	c.send("head", "POST", c.at("/grounds"), obj{"name": "Main", "slots": 0, "opens": "06:00", "closes": "20:00"}).wantCode(422, "bad_ground")
	c.send("head", "POST", c.at("/grounds"), obj{"name": "Main", "slots": 1, "opens": "20:00", "closes": "06:00"}).wantCode(422, "bad_hours")
	id := into[db.Ground](c.send("head", "POST", c.at("/grounds"), good)).ID
	good["name"] = "Oval"
	c.send("head", "PATCH", c.at("/grounds/"+id), good).want(200)
	c.send("head", "PATCH", c.at("/grounds/nowhere"), good).want(404)
	c.send("coach", "DELETE", c.at("/grounds/"+id), nil).want(403)
	if all := into[[]db.Ground](c.send("bo", "GET", c.at("/grounds"), nil)); len(all) != 1 || all[0].Name != "Oval" {
		t.Fatalf("got %+v", all)
	}
	c.send("head", "DELETE", c.at("/grounds/"+id), nil).want(204)
	if all := into[[]db.Ground](c.send("head", "GET", c.at("/grounds"), nil)); len(all) != 0 {
		t.Fatalf("got %+v", all)
	}
	c.send("head", "PATCH", c.at("/batches/"+c.batchA), obj{"name": "Under 15", "coaches": []string{c.asha}}).wantCode(422, "not_a_coach")
}

func TestInvitesCanBeSeenAndWithdrawn(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	link := into[academy.InviteLink](c.send("head", "POST", c.at("/invites"), obj{"batches": []string{c.batchA}})).Link
	token := link[strings.LastIndex(link, "/")+1:]
	if info := into[academy.InviteInfo](c.send("outsider", "GET", "/invites/"+token, nil)); !info.Valid || info.Academy != "Tigers" {
		t.Fatalf("got %+v", info)
	}
	waiting := into[[]obj](c.send("head", "GET", c.at("/invites"), nil))
	c.send("coach", "GET", c.at("/invites"), nil).want(403)
	c.send("head", "DELETE", c.at("/invites/"+waiting[0]["id"].(string)), nil).want(204)
	if info := into[academy.InviteInfo](c.send("outsider", "GET", "/invites/"+token, nil)); info.Valid {
		t.Fatal("a withdrawn invite still works")
	}
	if all := into[[]academy.CoachView](c.send("coach", "GET", c.at("/coaches"), nil)); len(all) != 3 {
		t.Fatalf("got %+v", all)
	}
}

func TestSelectionsCanBeReworkedUntilPublished(t *testing.T) {
	t.Parallel()
	c := newClub(t, "football")
	in := obj{"title": "Saturday", "batches": []string{c.batchA}, "picks": []lineup.Pick{{PersonID: c.asha, Role: "forward"}}}
	v := into[progress.Selection](c.send("coach", "POST", c.at("/selections"), in))
	path := c.at("/selections/" + v.ID)
	in["title"] = "Sunday"
	c.send("coachb", "PUT", path, in).want(403)
	if got := into[progress.Selection](c.send("coach", "PUT", path, in)); got.Title != "Sunday" {
		t.Fatalf("got %+v", got)
	}
	c.send("coachb", "DELETE", path, nil).want(403)
	c.send("coach", "DELETE", path, nil).want(204)
	v = into[progress.Selection](c.send("coach", "POST", c.at("/selections"), in))
	c.send("coach", "POST", c.at("/selections/"+v.ID+"/publish"), nil).want(200)
	c.send("coach", "DELETE", c.at("/selections/"+v.ID), nil).wantCode(409, "published")
}

func TestGoalsAndReportsStayWithTheirCoaches(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	path := c.at("/people/" + c.asha + "/goals")
	goals := into[[]progress.Goal](c.send("coach", "POST", path, obj{"title": "Score 40 runs", "stat_key": "runs", "target": 40}))
	c.send("coachb", "DELETE", c.at("/goals/"+goals[0].ID), nil).want(403)
	c.send("coach", "DELETE", c.at("/goals/"+goals[0].ID), nil).want(200)
	if left := into[[]progress.Goal](c.send("coach", "GET", path, nil)); len(left) != 0 {
		t.Fatalf("got %+v", left)
	}
	id := into[map[string][]string](c.send("coach", "POST", c.at("/reports"), obj{
		"batch_id": c.batchA,
		"from_day": "2026-12-01",
		"to_day":   "2026-12-31",
	}))["ids"][0]
	c.send("coach", "GET", c.at("/reports/"+id+"/pdf"), nil).want(200)
	if mine, others := into[[]obj](c.send("coach", "GET", c.at("/reports"), nil)), into[[]obj](c.send("coachb", "GET", c.at("/reports"), nil)); len(mine) != 1 || len(others) != 0 {
		t.Fatalf("coach sees %d, the other %d", len(mine), len(others))
	}
}

func TestScorerIsAskedAndPlayersAnswer(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	g := c.cricketMatch("official", c.asha)
	lock := "/matches/" + g.id + "/lock"
	c.send("coach", "POST", lock, obj{"action": "assign", "person_id": c.outsider}).wantCode(422, "not_a_member")
	c.send("coach", "POST", lock, obj{"action": "assign", "person_id": c.bo}).want(200)
	if told := c.told(c.bo, "change"); len(told) != 1 {
		t.Fatalf("scorer was told %v", told)
	}
	c.send("asha", "PUT", "/matches/"+g.id+"/availability", obj{"answer": "maybe"}).want(422)
	c.send("asha", "PUT", "/matches/"+g.id+"/availability", obj{"answer": "out"}).want(200)
	for _, m := range into[[]db.ListMyMatchesRow](c.send("asha", "GET", "/matches", nil)) {
		if m.Answer != "out" {
			t.Fatalf("got %q", m.Answer)
		}
	}
	g.claim("bo", "phone")
	c.send("coach", "POST", lock, obj{"action": "assign", "person_id": c.coach}).wantCode(409, "locked")
	if v := into[matches.View](c.send("coach", "GET", "/matches/"+g.id, nil)); v.Live.Status != matches.Ready {
		t.Fatalf("got %s", v.Live.Status)
	}
}

func TestOverviewAndImportTemplate(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.send("coach", "GET", c.at("/overview"), nil).want(403)
	c.send("head", "GET", c.at("/overview"), nil).want(200)
	if b := c.send("head", "GET", c.at("/imports/template"), nil).want(200).Body.Bytes(); !bytes.HasPrefix(b, []byte("PK")) {
		t.Fatal("not an Excel file")
	}
}
