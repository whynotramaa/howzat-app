package httpapi

import (
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/analysis"
	"github.com/whynotramaa/howzat-app/server/internal/demo"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
)

func TestNetsAreCheckedAndCounted(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.consent(c.asha)
	today := c.now.Format(time.DateOnly)
	spell := func(person, day string, balls int, pitch ...obj) obj {
		return obj{"id": "", "person_id": person, "day": day, "balls": balls, "pitch": pitch}
	}
	c.send("coach", "POST", c.at("/nets"), spell(c.bo, today, 30)).want(403)
	c.send("asha", "POST", c.at("/nets"), spell(c.asha, today, 30)).want(403)
	c.send("coach", "POST", c.at("/nets"), spell(c.asha, today, 0)).wantCode(422, "bad_balls")
	c.send("coach", "POST", c.at("/nets"), spell(c.asha, "2090-01-01", 30)).wantCode(422, "bad_day")
	c.send("coach", "POST", c.at("/nets"), spell(c.asha, today, 30, obj{"length": 7, "line": 2})).wantCode(422, "bad_pitch")
	made := into[analysis.NetsSpell](c.send("coach", "POST", c.at("/nets"), spell(c.asha, today, 30, obj{"length": 3, "line": 2, "x": 40, "y": 50}, obj{"length": 4, "line": 1, "x": 0, "y": 0})))

	see := func(user string) analysis.Person {
		return into[analysis.Person](c.send(user, "GET", c.at("/people/"+c.asha+"/analysis"), nil))
	}
	view := see("coach")
	if view.Workload == nil || view.Workload.Week != 30 || view.Bowling == nil || view.Bowling.Pitch.Nets != 2 || view.Group == nil {
		t.Fatalf("got %+v", view)
	}
	if own := see("asha"); own.Group != nil {
		t.Error("a player can read their rank in the group")
	}
	c.send("bo", "GET", c.at("/people/"+c.asha+"/analysis"), nil).want(403)
	c.send("head", "DELETE", c.at("/nets/"+made.ID), nil).want(204)
	if view := see("coach"); view.Workload != nil {
		t.Errorf("a removed spell still counts: %+v", view.Workload)
	}
}

func TestDemoAnalysisIsFullAndQuick(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.join("head", "Hari Head", "1980-01-01")
	w.join("other", "Omar Other", "1980-01-01")
	made := into[demo.Made](w.send("head", "POST", "/demo", obj{"sport": "cricket", "timezone": "Asia/Kolkata"}))
	at := func(path string) string { return "/academies/" + made.ID + path }
	timed := func(what string, run func()) {
		started := time.Now()
		run()
		t.Logf("%s took %s", what, time.Since(started))
	}
	var squad analysis.Squad
	timed("squad", func() { squad = into[analysis.Squad](w.send("head", "GET", at("/analysis"), nil)) })
	if squad.Matches == 0 || len(squad.Loads) == 0 || len(squad.Pairs) == 0 || len(squad.Focus) == 0 || len(squad.Next) != 3 || len(squad.Squad) != 60 {
		t.Fatalf("matches %d, loads %d, pairs %d, focus %d, next %d, squad %d", squad.Matches, len(squad.Loads), len(squad.Pairs), len(squad.Focus), len(squad.Next), len(squad.Squad))
	}
	if squad.Loads[0].Status != engine.LoadRise {
		t.Errorf("the busiest bowler reads %+v", squad.Loads[0])
	}
	var one analysis.Person
	timed("person", func() {
		one = into[analysis.Person](w.send("head", "GET", at("/people/"+squad.Loads[0].ID+"/analysis"), nil))
	})
	if one.Bowling == nil || one.Bowling.Pitch.Balls == 0 || len(one.Bowling.Duels) == 0 || one.Group == nil || len(one.People) == 0 {
		t.Fatalf("got %+v", one)
	}
	timed("plan", func() {
		plan := into[analysis.MatchPlan](w.send("head", "GET", "/matches/"+squad.Next[0].ID+"/plan", nil))
		if len(plan.Batting) == 0 || len(plan.Bowling) == 0 {
			t.Errorf("got %+v", plan)
		}
	})
	w.send("other", "GET", "/matches/"+squad.Next[0].ID+"/plan", nil).want(403)
	w.send("other", "GET", "/matches/"+squad.Next[0].ID+"/story", nil).want(403)
	w.send("other", "GET", "/matches/"+squad.Next[0].ID+"/commentary", nil).want(403)
	rows, err := w.Store.Q().AcademyBalls(t.Context(), db.AcademyBallsParams{AcademyID: &made.ID, Before: "2099", Most: 5})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		timed("story", func() {
			story := into[engine.Story](w.send("head", "GET", "/matches/"+r.MatchID+"/story", nil))
			if len(story.Points) < 20 || !story.Over || len(story.Turns) == 0 || len(story.Movers) == 0 {
				t.Errorf("got %d points, over %v, %d turns, %d movers", len(story.Points), story.Over, len(story.Turns), len(story.Movers))
			}
			t.Logf("%s | %+v | %+v", story.Lead, story.Turns, story.Movers)
		})
		timed("commentary", func() {
			calls := into[[]engine.Call](w.send("head", "GET", "/matches/"+r.MatchID+"/commentary", nil))
			if len(calls) < 40 {
				t.Errorf("got %d calls", len(calls))
			}
			for _, call := range calls[:min(len(calls), 60)] {
				t.Logf("%s [%s %s] %s | %s | %s | %+v", call.Ball, call.Kind, call.Mark, call.Head, call.Text, call.Extra, call.End)
			}
		})
	}
}
