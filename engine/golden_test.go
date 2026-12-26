package engine

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

type golden struct {
	Setup  Setup   `json:"setup"`
	Events []Event `json:"events"`
	Expect struct {
		Scores   [2]string                 `json:"scores"`
		Finished bool                      `json:"finished"`
		Drawn    bool                      `json:"drawn"`
		Winner   string                    `json:"winner"`
		Summary  string                    `json:"summary"`
		Stats    map[string]map[string]int `json:"stats"`
		Metrics  map[string]map[string]int `json:"metrics"`
		Clocks   []string                  `json:"clocks"`
	} `json:"expect"`
}

func eachGolden(t *testing.T, run func(t *testing.T, g golden)) {
	t.Helper()
	files, err := filepath.Glob("testdata/*.json")
	if err != nil || len(files) == 0 {
		t.Fatal("no golden matches", err)
	}
	for _, file := range files {
		t.Run(strings.TrimSuffix(filepath.Base(file), ".json"), func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var g golden
			if err := json.Unmarshal(raw, &g); err != nil {
				t.Fatal(err)
			}
			run(t, g)
		})
	}
}

func play(t testing.TB, g golden) *Match {
	t.Helper()
	m, err := NewMatch(g.Setup)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range g.Events {
		if err := m.Append(e); err != nil {
			t.Fatalf("%s %s: %v", e.ID, e.Type, err)
		}
	}
	return m
}

func snapshotJSON(t testing.TB, m *Match) string {
	t.Helper()
	b, err := json.Marshal([]any{m.State(), m.Result(), m.Stats()})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestGoldenMatches(t *testing.T) {
	eachGolden(t, func(t *testing.T, g golden) {
		m := play(t, g)
		board, result := m.State().Board(), m.Result()
		if got := [2]string{board.Teams[0].Score, board.Teams[1].Score}; got != g.Expect.Scores {
			t.Errorf("scores %v, want %v", got, g.Expect.Scores)
		}
		if result.Finished != g.Expect.Finished || result.Drawn != g.Expect.Drawn || result.Winner != g.Expect.Winner || result.Summary != g.Expect.Summary {
			t.Errorf("result %+v, want %+v", result, g.Expect)
		}
		lines := map[string]map[string]int{}
		for _, l := range m.Stats() {
			lines[l.PlayerID] = l.Values
		}
		for id, want := range g.Expect.Stats {
			for key, n := range want {
				if got := lines[id][key]; got != n {
					t.Errorf("%s %s = %d, want %d", id, key, got, n)
				}
			}
		}
		for id, want := range g.Expect.Metrics {
			for key, n := range want {
				if got := result.Metrics[id][key]; got != n {
					t.Errorf("metric %s %s = %d, want %d", id, key, got, n)
				}
			}
		}
		if s, ok := m.State().(*FootballState); ok {
			for i, want := range g.Expect.Clocks {
				if got := s.Moments[i].Clock; got != want {
					t.Errorf("moment %d at %s, want %s", i, got, want)
				}
			}
		}
	})
}

func TestSnapshotsHaveNoMissingLists(t *testing.T) {
	eachGolden(t, func(t *testing.T, g golden) {
		m, err := NewMatch(g.Setup)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range g.Events {
			if err := m.Append(e); err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(m.State())
			if err != nil {
				t.Fatal(err)
			}
			for _, field := range []string{"innings", "batters", "bowlers", "fielders", "this_over", "falls", "partnerships", "shots", "moments", "kicks", "sets"} {
				if strings.Contains(string(raw), `"`+field+`":null`) {
					t.Fatalf("%s is null after %s", field, e.ID)
				}
			}
		}
	})
}

func TestReplayIsStable(t *testing.T) {
	eachGolden(t, func(t *testing.T, g golden) {
		want := snapshotJSON(t, play(t, g))
		m, err := Replay(g.Setup, g.Events)
		if err != nil {
			t.Fatal(err)
		}
		if got := snapshotJSON(t, m); got != want {
			t.Errorf("replay differs\n%s\n%s", got, want)
		}
	})
}

func TestUndoRestoresPreviousState(t *testing.T) {
	eachGolden(t, func(t *testing.T, g golden) {
		m, err := NewMatch(g.Setup)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range g.Events {
			before := snapshotJSON(t, m)
			probe, err := Replay(g.Setup, m.Log())
			if err != nil {
				t.Fatal(err)
			}
			if err := probe.Append(e); err != nil {
				t.Fatal(err)
			}
			if snapshotJSON(t, m) != before {
				t.Fatalf("%s changed an earlier state", e.ID)
			}
			if e.Type != Void {
				undo := Event{ID: "undo-" + e.ID, Seq: probe.Seq() + 1, Type: Void, Payload: json.RawMessage(`{"target":"` + e.ID + `"}`)}
				if err := probe.Append(undo); err != nil {
					t.Fatal(err)
				}
				if got := snapshotJSON(t, probe); got != before {
					t.Fatalf("undoing %s left\n%s\nwant\n%s", e.ID, got, before)
				}
			}
			if err := m.Append(e); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func load(t testing.TB, name string) golden {
	t.Helper()
	raw, err := os.ReadFile("testdata/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var g golden
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

func TestRejections(t *testing.T) {
	tie := "cricket_tie"
	ball := func(rest string) string {
		return `{"striker":"a2","non_striker":"a1","bowler":"b1","bat_runs":0` + rest + `}`
	}
	cases := map[string]struct {
		match string
		after int
		kind  string
		body  string
		code  string
	}{
		"bowled on a free hit":     {tie, 4, "cricket.ball", ball(`,"wicket":{"kind":"bowled","batter":"a2"}`), "bad_wicket"},
		"caught on a no-ball":      {tie, 3, "cricket.ball", ball(`,"no_ball":true,"wicket":{"kind":"caught","batter":"a2"}`), "bad_wicket"},
		"bowled on a wide":         {tie, 3, "cricket.ball", ball(`,"wide":true,"wicket":{"kind":"bowled","batter":"a2"}`), "bad_wicket"},
		"same bowler twice":        {tie, 12, "cricket.bowler_change", `{"bowler":"b1"}`, "consecutive_overs"},
		"ball without a bowler":    {tie, 12, "cricket.ball", `{"striker":"a3","non_striker":"a1","bowler":"b1","bat_runs":0}`, "need_bowler"},
		"wrong striker":            {tie, 2, "cricket.ball", ball(``), "wrong_batter"},
		"declaration not allowed":  {tie, 3, "cricket.innings_end", `{"reason":"declared"}`, "no_declaration"},
		"unknown field":            {tie, 2, "cricket.ball", `{"speed":1}`, "bad_payload"},
		"sent off player returns":  {"football_shootout", 7, "football.substitution", `{"team":"B","off":"u1","on":"u2"}`, "sent_off"},
		"player off comes back":    {"football_shootout", 8, "football.substitution", `{"team":"A","off":"r4","on":"r3"}`, "no_reentry"},
		"foul-out needs a sub":     {"basketball_overtime", 7, "basketball.shot", `{"team":"B","player":"l1","points":2,"made":true}`, "must_replace"},
		"assist on a missed shot":  {"basketball_overtime", 12, "basketball.assist", `{"team":"A","player":"h2","shot":"e12"}`, "bad_assist"},
		"libero block":             {"volleyball_deciding", 7, "volleyball.rally", `{"winner":"A","how":"block","player":"sl"}`, "libero_block"},
		"libero in the front row":  {"volleyball_deciding", 6, "volleyball.libero_swap", `{"team":"A","libero":"sl","player":"s3"}`, "bad_swap"},
		"undo something older":     {tie, 5, Void, `{"target":"e3"}`, "bad_undo"},
		"correction breaks a ball": {tie, 5, Amend, `{"target":"e3","type":"cricket.ball","payload":{"striker":"a1","non_striker":"a2","bowler":"b1","bat_runs":2}}`, "breaks_later_event"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			g := load(t, c.match)
			g.Events = g.Events[:c.after]
			m := play(t, g)
			before := snapshotJSON(t, m)
			err := m.Append(Event{ID: "new", Seq: m.Seq() + 1, Type: c.kind, Payload: json.RawMessage(c.body), OccurredAt: time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)})
			if err == nil || ErrorCode(err) != c.code {
				t.Fatalf("got %v (%s), want %s", err, ErrorCode(err), c.code)
			}
			if snapshotJSON(t, m) != before || m.Seq() != c.after {
				t.Error("a rejected entry changed the match")
			}
		})
	}
}

func TestLiberoLeavesTheFrontRow(t *testing.T) {
	g := load(t, "volleyball_deciding")
	g.Events = g.Events[:9]
	set := play(t, g).State().(*VolleyballState).Sets[1]
	if set.Libero[0] != "" || !reflect.DeepEqual(set.Court[0], []string{"s2", "s3", "s4", "s5", "s6", "s1"}) {
		t.Errorf("got %+v", set)
	}
}

func TestDerivedStats(t *testing.T) {
	text := map[string]string{}
	for _, s := range Derive(Cricket, map[string]int{"runs": 46, "balls": 40, "conceded": 20, "balls_bowled": 22}) {
		text[s.Key] = s.Text
	}
	for key, want := range map[string]string{"batting_average": "-", "strike_rate": "115.0", "economy": "5.45"} {
		if text[key] != want {
			t.Errorf("%s = %s, want %s", key, text[key], want)
		}
	}
}

func BenchmarkReplayFortyOvers(b *testing.B) {
	setup, events := longMatch()
	for b.Loop() {
		if _, err := Replay(setup, events); err != nil {
			b.Fatal(err)
		}
	}
}

func longMatch() (Setup, []Event) {
	var l Lineups
	for side, id := range []string{"A", "B"} {
		l[side] = Team{ID: id, Name: id}
		for i := range 11 {
			l[side].Players = append(l[side].Players, Player{ID: id + string(rune('a'+i)), Name: "P", Starting: true})
		}
	}
	setup := Setup{Config: Config{Sport: Cricket}, Lineups: l}
	m, _ := NewMatch(setup)
	push := func(kind string, payload any) {
		body, _ := json.Marshal(payload)
		if err := m.Append(Event{ID: kind + time.Duration(m.Seq()).String(), Seq: m.Seq() + 1, Type: kind, Payload: body}); err != nil {
			panic(err)
		}
	}
	push("cricket.toss", CricketToss{Winner: "A", Decision: "bat"})
	for side, id := range []string{"A", "B"} {
		other := []string{"B", "A"}[side]
		push("cricket.innings_start", CricketOpen{Batting: id, Striker: id + "a", NonStriker: id + "b", Bowler: other + "a"})
		for over := range 20 {
			if over > 0 {
				push("cricket.bowler_change", CricketBowlerChange{Bowler: other + string(rune('a'+over%5))})
			}
			for range 6 {
				in := m.State().(*CricketState).Innings[side]
				push("cricket.ball", CricketBall{Striker: in.Striker, NonStriker: in.NonStriker, Bowler: in.Bowler, BatRuns: 1 - side})
			}
		}
	}
	return setup, m.Log()
}
