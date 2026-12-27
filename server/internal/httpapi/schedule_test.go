package httpapi

import (
	"slices"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/schedule"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

func (c *club) told(person, kind string) (titles []string) {
	c.t.Helper()
	rows, err := c.Store.Q().ListNotifications(c.t.Context(), db.ListNotificationsParams{PersonID: person, Most: 100})
	if err != nil {
		c.t.Fatal(err)
	}
	for _, r := range rows {
		if r.Kind == kind {
			titles = append(titles, r.Title+", "+r.Body)
		}
	}
	slices.Reverse(titles)
	return titles
}

func (c *club) tick(d time.Duration) {
	c.now = c.now.Add(d)
	c.Jobs.RunDue(c.t.Context())
}

func TestEveryMoveOfASessionIsAnnounced(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	four, six := c.now.Add(6*time.Hour), c.now.Add(8*time.Hour)
	id := c.session(c.batchB, four)
	move := func(user string, to time.Time) reply {
		c.now = c.now.Add(time.Minute)
		return c.send(user, "PATCH", c.at("/sessions/"+id), obj{"title": "Nets", "starts_at": to, "ends_at": to.Add(time.Hour)})
	}
	move("coach", six).want(403)
	move("coachb", six).want(200)
	move("coachb", four).want(200)
	move("coachb", six).want(200)
	move("coachb", six).want(200)
	want := []string{"Nets has moved, Tue 22 Dec, 23:30", "Nets has moved, Tue 22 Dec, 21:30", "Nets has moved, Tue 22 Dec, 23:30"}
	if got := c.told(c.bo, "change"); !slices.Equal(got, want) {
		t.Fatalf("got %q", got)
	}
	cancel := c.at("/sessions/" + id + "/cancel")
	c.send("coachb", "POST", cancel, obj{"reason": "Rain"}).want(200)
	c.send("coachb", "POST", cancel, obj{"reason": "Rain"}).want(200)
	if got := c.told(c.bo, "change"); len(got) != 4 || got[3] != "Nets is cancelled, Tue 22 Dec, 23:30. Rain" {
		t.Fatalf("got %q", got)
	}
	move("coachb", four).wantCode(409, "cancelled")
}

func TestPostponedSessionsAndMatchesAreRemindedAgain(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	soon := c.now.Add(time.Hour)
	session := c.session(c.batchB, soon)
	setup := func(at time.Time) obj {
		return obj{
			"academy_id": c.id, "batch_id": c.batchB, "kind": "practice", "sport": "cricket", "starts_at": at, "title": "Final",
			"teams": []obj{{"name": "Us", "players": []obj{{"person_id": c.bo, "starting": true}}}, {"name": "Them", "players": []obj{}}},
		}
	}
	match := into[matches.View](c.send("coachb", "POST", "/matches", setup(soon))).Live.ID
	c.tick(time.Minute)
	if got := c.told(c.bo, "reminder"); len(got) != 2 {
		t.Fatalf("got %q", got)
	}
	later := soon.AddDate(0, 0, 1)
	c.send("coachb", "PATCH", c.at("/sessions/"+session), obj{"title": "Nets", "starts_at": later, "ends_at": later.Add(time.Hour)}).want(200)
	c.send("coachb", "PUT", "/matches/"+match, setup(later)).want(200)
	c.tick(time.Minute)
	c.tick(24*time.Hour - 2*time.Minute)
	if got := c.told(c.bo, "reminder"); len(got) != 4 {
		t.Fatalf("got %q", got)
	}
}

func TestSessionsStayInsideTheAcademy(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	other := into[db.Academy](c.send("outsider", "POST", "/academies", obj{
		"name":     "Rivals",
		"city":     "Pune",
		"sport":    "cricket",
		"timezone": "Asia/Kolkata",
		"currency": "INR",
	})).ID
	ground := into[db.Ground](c.send("outsider", "POST", "/academies/"+other+"/grounds", obj{
		"name":   "Secret ground",
		"slots":  1,
		"opens":  "06:00",
		"closes": "20:00",
	})).ID
	plan := into[[]schedule.PlanView](c.send("outsider", "POST", "/academies/"+other+"/plans", obj{"title": "Secret plan", "drills": []obj{}}))[0].ID
	at := func(extra obj) obj {
		in := obj{"batch_id": c.batchA, "starts_at": c.now, "ends_at": c.now.Add(time.Hour)}
		for k, v := range extra {
			in[k] = v
		}
		return in
	}
	c.send("coach", "POST", c.at("/sessions"), at(obj{"ground_id": ground})).want(404)
	c.send("coach", "POST", c.at("/sessions"), at(obj{"plan_id": plan})).want(404)
	c.send("head", "PATCH", c.at("/batches/"+c.batchA), obj{"name": "Under 14", "ground_id": ground}).want(404)
	c.send("head", "POST", c.at("/series"), obj{
		"batch_id":   c.batchA,
		"ground_id":  ground,
		"weekdays":   []int{5},
		"start_time": "06:30",
		"end_time":   "08:00",
		"starts_on":  "2026-12-22",
	}).want(404)
}

func TestEndingASeriesAndAHoliday(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	series := into[[]db.SessionSeries](c.send("head", "POST", c.at("/series"), obj{
		"batch_id":   c.batchA,
		"weekdays":   []int{5},
		"start_time": "06:30",
		"end_time":   "08:00",
		"starts_on":  "2026-12-22",
	}))
	days := into[[]db.Holiday](c.send("head", "POST", c.at("/holidays"), obj{"day": "2027-01-01", "name": "New Year"}))
	if left := into[[]db.Holiday](c.send("head", "DELETE", c.at("/holidays/"+days[0].ID), nil)); len(left) != 0 {
		t.Fatalf("got %+v", left)
	}
	c.send("coach", "DELETE", c.at("/series/"+series[0].ID), nil).want(403)
	c.send("head", "DELETE", c.at("/series/"+series[0].ID), nil).want(200)
	coming := into[[]schedule.SessionView](c.send("head", "GET", c.at("/sessions?from=2026-12-22T00:00:00Z&to=2027-02-10T00:00:00Z"), nil))
	if slices.ContainsFunc(coming, func(s schedule.SessionView) bool { return s.Status == "scheduled" }) {
		t.Fatalf("got %+v", coming)
	}
}

func TestPlansBelongToTheirAuthor(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	drills := []obj{{"title": "Catching", "minutes": 20, "skill": "catching"}, {"title": "Nets", "minutes": 40}}
	c.send("coach", "POST", c.at("/plans"), obj{"title": " ", "drills": drills}).wantCode(422, "bad_title")
	c.send("coach", "POST", c.at("/plans"), obj{"title": "Monday", "drills": []obj{{"title": "Nets"}}}).wantCode(422, "bad_drill")
	plan := into[[]schedule.PlanView](c.send("coach", "POST", c.at("/plans"), obj{"title": "Monday", "drills": drills}))[0]
	if plan.Minutes != 60 || plan.Drills[0].Skill != "catching" {
		t.Fatalf("got %+v", plan)
	}
	path := c.at("/plans/" + plan.ID)
	c.send("coachb", "PUT", path, obj{"title": "Mine", "drills": drills}).want(403)
	c.send("coachb", "DELETE", path, nil).want(403)
	if saved := into[[]schedule.PlanView](c.send("coach", "PUT", path, obj{"title": "Tuesday", "drills": drills[1:]}))[0]; saved.Title != "Tuesday" || saved.Minutes != 40 {
		t.Fatalf("got %+v", saved)
	}
	if left := into[[]schedule.PlanView](c.send("head", "DELETE", path, nil)); len(left) != 0 {
		t.Fatalf("got %+v", left)
	}
}

func TestPlayersAnswerForThemselves(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	id := c.session(c.batchB, c.now.Add(time.Hour))
	path := c.at("/sessions/" + id + "/availability")
	c.send("bo", "PUT", path, obj{"answer": "maybe"}).want(422)
	c.send("bo", "PUT", path, obj{"answer": "out"}).want(200)
	c.send("outsider", "PUT", path, obj{"answer": "in"}).want(403)
	rng := "?from=2026-12-22T00:00:00Z&to=2026-12-24T00:00:00Z"
	if got := into[[]schedule.SessionView](c.send("bo", "GET", c.at("/sessions"+rng), nil)); got[0].Answer != "out" {
		t.Fatalf("got %+v", got)
	}
	c.now = c.now.Add(3 * time.Hour)
	c.send("bo", "PUT", path, obj{"answer": "in"}).want(409)
}
