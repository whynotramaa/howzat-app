package httpapi

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/app"
	"github.com/whynotramaa/howzat-app/server/internal/lineup"
	"github.com/whynotramaa/howzat-app/server/internal/progress"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

func (c *club) register(day time.Time, marks map[string]string) {
	c.t.Helper()
	c.now = day
	s := into[db.Session](c.send("coach", "POST", c.at("/sessions"), obj{"title": "Nets", "batch_id": c.batchA, "starts_at": day, "ends_at": day.Add(time.Hour)}))
	c.send("coach", "PUT", c.at("/sessions/"+s.ID+"/attendance"), obj{"marks": marks}).want(200)
	c.Jobs.RunDue(c.t.Context())
}

func TestAbsenceAlertAppearsOnceAndReturnsAfterClearing(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	day := c.now
	next := func(status string) []db.ListAlertsRow {
		day = day.AddDate(0, 0, 1)
		c.register(day, map[string]string{c.asha: status})
		return into[[]db.ListAlertsRow](c.send("coach", "GET", c.at("/alerts"), nil))
	}
	next("absent")
	if got := next("absent"); len(got) != 0 {
		t.Fatalf("too early: %+v", got)
	}
	got := next("absent")
	if len(got) != 1 || got[0].Kind != "absence" || got[0].Name != "Asha Patil" {
		t.Fatalf("got %+v", got)
	}
	if other := into[[]db.ListAlertsRow](c.send("coachb", "GET", c.at("/alerts"), nil)); len(other) != 0 {
		t.Fatal("another batch's alert was shown")
	}
	c.send("coachb", "POST", c.at("/alerts/"+got[0].ID+"/dismiss"), nil).want(403)
	c.send("asha", "GET", c.at("/alerts"), nil).want(403)
	c.send("coach", "POST", c.at("/alerts/"+got[0].ID+"/dismiss"), nil).want(204)
	if again := next("absent"); len(again) != 0 {
		t.Fatalf("dismissed alert came back: %+v", again)
	}
	next("present")
	next("absent")
	next("absent")
	if again := next("absent"); len(again) != 1 || again[0].ID == got[0].ID {
		t.Fatalf("new spell of absence: %+v", again)
	}
}

func TestNoFeedbackAlertClearsAfterANote(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	c.register(c.now.AddDate(0, 0, 22), map[string]string{c.asha: "present"})
	alerts := func() []db.ListAlertsRow {
		return into[[]db.ListAlertsRow](c.send("coach", "GET", c.at("/alerts"), nil))
	}
	if got := alerts(); len(got) != 1 || got[0].Kind != "no_feedback" {
		t.Fatalf("got %+v", got)
	}
	*c.hearing = ears{heard: app.Heard{Text: "really good catching"}}
	id := c.record("coach", obj{"people": []string{c.asha}})
	c.send("coach", "POST", c.at("/notes/"+id+"/confirm"), obj{"skill": "catching", "direction": "good"}).want(200)
	c.now = c.now.Add(2 * time.Hour)
	c.Jobs.RunDue(t.Context())
	if got := alerts(); len(got) != 0 {
		t.Fatalf("got %+v", got)
	}
}

func TestGoalCountsOnlyWhatHappensAfterIt(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	c.cricketMatch("official", c.asha).play("coach", []int{4, 4, 0, 0, 2, 0}, []int{6, 6})
	c.now = c.now.Add(24 * time.Hour)
	path := c.at("/people/" + c.asha + "/goals")
	c.send("coachb", "POST", path, obj{"title": "Score 40 runs", "stat_key": "runs", "target": 40}).want(403)
	c.send("coach", "POST", path, obj{"title": "Score 40 runs", "stat_key": "height", "target": 40}).wantCode(422, "bad_target")
	goals := into[[]progress.Goal](c.send("coach", "POST", path, obj{"title": "Score 40 runs", "stat_key": "runs", "target": 40}))
	if *goals[0].Percent != 0 {
		t.Fatalf("got %d%%", *goals[0].Percent)
	}
	c.now = c.now.Add(24 * time.Hour)
	c.cricketMatch("official", c.asha).play("coach", []int{4, 4, 0, 0, 2, 0}, []int{6, 6})
	goals = into[[]progress.Goal](c.send("asha", "GET", "/me/goals", nil))
	if *goals[0].Percent != 25 || goals[0].CurrentText != "10" {
		t.Fatalf("got %+v", goals[0])
	}
	c.send("asha", "PUT", c.at("/goals/"+goals[0].ID), obj{"done": true}).want(403)
	c.send("coach", "PUT", c.at("/goals/"+goals[0].ID), obj{"done": true}).want(200)
}

func TestPlayersSeeOnlyThePublishedTeam(t *testing.T) {
	t.Parallel()
	c := newClub(t, "football")
	c.consent(c.asha)
	c.send("coach", "POST", c.at("/selections/suggest"), obj{"batches": []string{c.batchB}}).want(403)
	c.send("coach", "POST", c.at("/selections/suggest"), obj{"batches": []string{c.batchA}, "formation": "9-9"}).wantCode(422, "bad_formation")
	s := into[lineup.Suggestion](c.send("coach", "POST", c.at("/selections/suggest"), obj{"batches": []string{c.batchA}}))
	if s.Size != 11 || len(s.Gaps) != 4 {
		t.Fatalf("got %+v", s)
	}
	pick := lineup.Pick{PersonID: c.asha, Role: "forward", Score: 88, Reason: "Forward. 3 goals."}
	v := into[progress.Selection](c.send("coach", "POST", c.at("/selections"), obj{
		"title":   "Saturday",
		"batches": []string{c.batchA},
		"picks":   []lineup.Pick{pick},
	}))
	if list := into[[]progress.Selection](c.send("asha", "GET", c.at("/selections"), nil)); len(list) != 0 {
		t.Fatal("draft team was shown")
	}
	c.send("coach", "POST", c.at("/selections/"+v.ID+"/publish"), nil).want(200)
	list := into[[]progress.Selection](c.send("asha", "GET", c.at("/selections"), nil))
	if len(list) != 1 || list[0].Picks[0].Score != 0 || list[0].Picks[0].Reason != "" || list[0].Picks[0].Name != "Asha Patil" {
		t.Fatalf("got %+v", list)
	}
}

func TestReportIsFrozenWhenPublished(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	c.register(c.now, map[string]string{c.asha: "present"})
	c.cricketMatch("official", c.asha).play("coach", []int{4, 4, 0, 0, 2, 0}, []int{6, 6})
	note := func(text, skill string, private bool) {
		*c.hearing = ears{heard: app.Heard{Text: text}}
		id := c.record("coach", obj{"people": []string{c.asha}, "private": private})
		c.send("coach", "POST", c.at("/notes/"+id+"/confirm"), obj{"skill": skill, "direction": "needs_work", "private": private}).want(200)
	}
	note("late on the front foot", "footwork", false)
	note("late on the front foot", "footwork", false)
	note("attitude was poor", "effort", true)

	id := into[map[string][]string](c.send("coach", "POST", c.at("/reports"), obj{
		"batch_id": c.batchA,
		"from_day": "2026-12-01",
		"to_day":   "2026-12-31",
	}))["ids"][0]
	path := c.at("/reports/" + id)
	c.send("coachb", "GET", path, nil).want(403)
	c.send("asha", "GET", "/me/reports/"+id, nil).want(404)
	c.send("coach", "PUT", path, obj{"ratings": []obj{{"skill": "footwork", "score": 6}}}).wantCode(422, "bad_rating")
	edit := obj{
		"ratings": []obj{{"skill": "footwork", "score": 3}, {"skill": "catching", "score": 5}},
		"comment": "Good month. Keep working on moving forward to full balls.",
	}
	r := into[progress.Report](c.send("coach", "PUT", path, edit))
	if len(r.Content.Tags) != 1 || r.Content.Tags[0].Text != "needs work twice in December" || r.Content.Matches != 1 || *r.Content.Attendance.Percent != 100 {
		t.Fatalf("got %+v", r.Content)
	}
	c.send("coach", "POST", path+"/publish", nil).want(200)
	c.send("coach", "DELETE", path, nil).wantCode(409, "published")
	edit["comment"] = "Changed my mind."
	c.send("coach", "PUT", path, edit).want(200)
	seen := into[progress.Report](c.send("asha", "GET", "/me/reports/"+id, nil))
	if !strings.HasPrefix(seen.Content.Comment, "Good month") {
		t.Fatalf("published report changed: %q", seen.Content.Comment)
	}
	c.send("coach", "POST", path+"/publish", nil).want(200)
	if old := into[progress.Report](c.send("coach", "GET", path+"?version=1", nil)); !strings.HasPrefix(old.Content.Comment, "Good month") || len(old.Versions) != 2 {
		t.Fatalf("version 1 lost: %+v", old)
	}
	body := c.send("asha", "GET", "/me/reports/"+id+"/pdf", nil).want(200).Body.Bytes()
	if !bytes.HasPrefix(body, []byte("%PDF")) {
		t.Fatal("not a PDF")
	}
	if dir := os.Getenv("KEEP_PDF"); dir != "" {
		_ = os.WriteFile(dir+"/report.pdf", body, 0o600)
	}
	c.send("bo", "GET", "/me/reports/"+id+"/pdf", nil).want(404)
}

func TestCodeIsDrawn(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	if body := c.send("head", "POST", "/qr", obj{"text": "http://localhost/join/ABC234"}).want(200); !strings.HasPrefix(body.Body.String(), "<svg") {
		t.Fatal("not a drawing")
	}
}
