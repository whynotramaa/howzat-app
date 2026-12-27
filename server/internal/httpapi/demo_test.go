package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/server/internal/academy"
	"github.com/whynotramaa/howzat-app/server/internal/demo"
	"github.com/whynotramaa/howzat-app/server/internal/tournaments"
)

func (w *world) count(query string, args ...any) int {
	w.t.Helper()
	_, rows, err := w.Store.Table(w.t.Context(), query, args...)
	if err != nil {
		w.t.Fatal(err)
	}
	return int(rows[0][0].(int64))
}

func TestDemoAcademy(t *testing.T) {
	t.Parallel()
	for _, sport := range []string{"cricket", "football"} {
		t.Run(sport, func(t *testing.T) {
			w := newWorld(t)
			w.join("head", "Hari Head", "1980-01-01")
			w.join("other", "Omar Other", "1980-01-01")
			started := time.Now()
			made := into[demo.Made](w.send("head", "POST", "/demo", obj{"sport": sport, "timezone": "Asia/Kolkata"}))
			t.Logf("made in %s", time.Since(started))
			again := into[demo.Made](w.send("head", "POST", "/demo", obj{"sport": sport, "timezone": "Asia/Kolkata"}))
			if again != made {
				t.Fatal("a second tap made another demo")
			}
			at := func(path string) string { return "/academies/" + made.ID + path }
			students := into[[]academy.StudentRow](w.send("head", "GET", at("/people"), nil))
			if len(students) != 60 {
				t.Fatalf("%d students", len(students))
			}
			for what, want := range map[string][2]int{
				"SELECT count(*) FROM batch WHERE academy_id = ?":                                                  {4, 4},
				"SELECT count(*) FROM membership WHERE role = 'coach' AND academy_id = ?":                          {4, 4},
				"SELECT count(*) FROM match WHERE status = 'confirmed' AND academy_id = ?":                         {65, 65},
				"SELECT count(*) FROM match WHERE status = 'ready' AND academy_id = ?":                             {10, 10},
				"SELECT count(*) FROM voice_note WHERE status = 'needs_review' AND academy_id = ?":                 {5, 5},
				"SELECT count(*) FROM voice_note WHERE status = 'confirmed' AND academy_id = ?":                    {100, 140},
				"SELECT count(*) FROM voice_note WHERE status = 'confirmed' AND skill = '' AND academy_id = ?":     {0, 0},
				"SELECT count(*) FROM voice_note WHERE status = 'confirmed' AND direction = '' AND academy_id = ?": {0, 0},
				"SELECT count(*) FROM fee_entry WHERE academy_id = ?":                                              {150, 300},
				"SELECT count(*) FROM alert WHERE kind = 'form_dip' AND cleared_at = '' AND academy_id = ?":        {1, 30},
				"SELECT count(*) FROM alert WHERE kind = 'absence' AND cleared_at = '' AND academy_id = ?":         {4, 8},
				"SELECT count(*) FROM badge JOIN match ON match.id = match_id WHERE academy_id = ?":                {10, 600},
				"SELECT count(*) FROM email_queue WHERE academy_id = ?":                                            {0, 0},
			} {
				if n := w.count(what, made.ID); n < want[0] || n > want[1] {
					t.Errorf("%d for %s", n, what)
				}
			}
			cups := into[[]tournaments.Summary](w.send("head", "GET", at("/tournaments"), nil))
			status := map[string]string{}
			for _, c := range cups {
				status[c.Name] = c.Status
			}
			if status["Autumn Cup"] != tournaments.Finished || status["Winter Cup"] != tournaments.Scheduled {
				t.Fatalf("%v", status)
			}
			if changed, err := w.Stats.RebuildAndCompare(t.Context()); err != nil || len(changed) > 0 {
				t.Fatalf("rebuilding changed %d figures: %v", len(changed), err)
			}
			w.Jobs.RunDue(t.Context())
			if n := w.count("SELECT count(*) FROM job WHERE status = 'failed' OR attempts > 0"); n != 0 {
				t.Fatalf("%d jobs failed", n)
			}

			w.send("other", "POST", at("/demo/reset"), nil).want(403)
			fresh := into[demo.Made](w.send("head", "POST", at("/demo/reset"), nil))
			if fresh == made {
				t.Fatal("the reset kept the old academy")
			}
			w.send("head", "GET", at("/people"), nil).want(403)
			if n := w.count("SELECT count(*) FROM person"); n != 65 {
				t.Fatalf("%d people after a reset", n)
			}
			w.send("head", "DELETE", "/academies/"+fresh.ID+"/demo", nil).want(204)
			w.Jobs.RunDue(t.Context())
			for _, table := range []string{
				"academy",
				"match",
				"match_event",
				"match_player",
				"player_match_stats",
				"match_balls",
				"nets_spell",
				"player_totals",
				"fee_entry",
				"tournament",
				"squad_member",
				"voice_note",
				"attendance",
				"badge",
				"standing",
			} {
				if n := w.count("SELECT count(*) FROM " + table); n != 0 {
					t.Errorf("%d rows left in %s", n, table)
				}
			}
			if n := w.count("SELECT count(*) FROM person"); n != 2 {
				t.Errorf("%d people left", n)
			}
			if n := w.count("SELECT count(*) FROM pragma_foreign_key_check"); n != 0 {
				t.Errorf("%d broken links", n)
			}
			if n := w.count("SELECT count(*) FROM job WHERE status = 'failed' OR attempts > 0"); n != 0 {
				_, rows, _ := w.Store.Table(t.Context(), "SELECT kind, problem FROM job")
				t.Errorf("jobs failed: %v", rows)
			}
		})
	}
}

func TestDemoIsRepeatable(t *testing.T) {
	t.Parallel()
	results := func() string {
		w := newWorld(t)
		w.join("head", "Hari Head", "1980-01-01")
		made := into[demo.Made](w.send("head", "POST", "/demo", obj{"sport": "cricket", "timezone": "Asia/Kolkata"}))
		_, rows, err := w.Store.Table(t.Context(), "SELECT title, starts_at, summary, seq FROM match WHERE academy_id = ? ORDER BY starts_at, title", made.ID)
		if err != nil {
			t.Fatal(err)
		}
		out, _ := json.Marshal(rows)
		return string(out)
	}
	if results() != results() {
		t.Fatal("the same seed gave two different seasons")
	}
}

func TestOnlyDemosReset(t *testing.T) {
	t.Parallel()
	c := newClub(t, "cricket")
	c.send("head", "POST", c.at("/demo/reset"), nil).want(403)
	c.send("head", "DELETE", c.at("/demo"), nil).want(403)
	if err := c.Store.Exec(t.Context(), "INSERT INTO audit_log VALUES ('x', '"+c.id+"', 'a', 'b', 'c', '{}', 'd')"); err != nil {
		t.Fatal(err)
	}
	if err := c.Store.Exec(t.Context(), "DELETE FROM audit_log"); err == nil {
		t.Fatal("a real academy's log was deleted")
	}
}
