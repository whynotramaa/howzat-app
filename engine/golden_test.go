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
		Log      []string                  `json:"log"`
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
		for i, want := range g.Expect.Log {
			if got := m.History()[i].Text; got != want {
				t.Errorf("entry %d reads %q, want %q", i+1, got, want)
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
	const tie, red, hoops, sets = "cricket_tie", "football_red_card", "basketball_timeout", "volleyball_changes"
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
		"bowled on a free hit":      {tie, 4, "cricket.ball", ball(`,"wicket":{"kind":"bowled","batter":"a2"}`), "bad_wicket"},
		"caught on a no-ball":       {tie, 3, "cricket.ball", ball(`,"no_ball":true,"wicket":{"kind":"caught","batter":"a2"}`), "bad_wicket"},
		"bowled on a wide":          {tie, 3, "cricket.ball", ball(`,"wide":true,"wicket":{"kind":"bowled","batter":"a2"}`), "bad_wicket"},
		"same bowler twice":         {tie, 12, "cricket.bowler_change", `{"bowler":"b1"}`, "consecutive_overs"},
		"ball without a bowler":     {tie, 12, "cricket.ball", `{"striker":"a3","non_striker":"a1","bowler":"b1","bat_runs":0}`, "need_bowler"},
		"wrong striker":             {tie, 2, "cricket.ball", ball(``), "wrong_batter"},
		"declaration not allowed":   {tie, 3, "cricket.innings_end", `{"reason":"declared"}`, "no_declaration"},
		"pitched off the pitch":     {tie, 3, "cricket.ball", ball(`,"length":7,"line":1`), "bad_pitch"},
		"spot outside its box":      {tie, 3, "cricket.ball", ball(`,"length":2,"line":1,"spot_x":100,"spot_y":4`), "bad_pitch"},
		"spot without a length":     {tie, 3, "cricket.ball", ball(`,"spot_x":10,"spot_y":4`), "bad_pitch"},
		"length without a line":     {tie, 3, "cricket.ball", ball(`,"length":2`), "bad_pitch"},
		"unknown field":             {tie, 2, "cricket.ball", `{"speed":1}`, "bad_payload"},
		"sent off player returns":   {"football_shootout", 7, "football.substitution", `{"team":"B","off":"u1","on":"u2"}`, "sent_off"},
		"player off comes back":     {"football_shootout", 8, "football.substitution", `{"team":"A","off":"r4","on":"r3"}`, "no_reentry"},
		"foul-out needs a sub":      {"basketball_overtime", 7, "basketball.shot", `{"team":"B","player":"l1","points":2,"made":true}`, "must_replace"},
		"assist on a missed shot":   {"basketball_overtime", 12, "basketball.assist", `{"team":"A","player":"h2","shot":"e12"}`, "bad_assist"},
		"libero block":              {"volleyball_deciding", 7, "volleyball.rally", `{"winner":"A","how":"block","player":"sl"}`, "libero_block"},
		"libero in the front row":   {"volleyball_deciding", 6, "volleyball.libero_swap", `{"team":"A","libero":"sl","player":"s3"}`, "bad_swap"},
		"sub before the toss":       {"cricket_substitutes", 0, "cricket.substitution", `{"team":"A","off":"a1","on":"a4"}`, "before_toss"},
		"sub in the middle of over": {"cricket_substitutes", 3, "cricket.substitution", `{"team":"B","off":"b2","on":"b4"}`, "mid_over"},
		"injured in the middle":     {"cricket_substitutes", 3, "cricket.substitution", `{"team":"B","off":"b1","on":"b4","injury":true}`, "bowling_now"},
		"sub for a batter in":       {"cricket_substitutes", 4, "cricket.substitution", `{"team":"A","off":"a2","on":"a4"}`, "at_crease"},
		"second planned sub":        {"cricket_substitutes", 5, "cricket.substitution", `{"team":"B","off":"b2","on":"b5"}`, "no_subs"},
		"replaced player returns":   {"cricket_substitutes", 5, "cricket.substitution", `{"team":"B","off":"b2","on":"b1","injury":true}`, "no_reentry"},
		"replaced player bowls":     {"cricket_substitutes", 7, "cricket.bowler_change", `{"bowler":"b1"}`, "unknown_player"},
		"sub who is already on":     {"cricket_substitutes", 5, "cricket.substitution", `{"team":"B","off":"b2","on":"b3"}`, "already_on"},
		"extra batter after a sub":  {"cricket_substitutes", 14, "cricket.batter_in", `{"batter":"b1"}`, "unknown_player"},
		"sub after the end":         {"cricket_substitutes", 16, "cricket.substitution", `{"team":"A","off":"a2","on":"a1","injury":true}`, "match_over"},
		"sub for the wrong starter": {"volleyball_pairs", 2, "volleyball.substitution", `{"team":"A","off":"s7","on":"s8"}`, "paired_sub"},
		"starter in another place":  {"volleyball_pairs", 2, "volleyball.substitution", `{"team":"A","off":"s4","on":"s2"}`, "paired_sub"},
		"third swap of a pair":      {"volleyball_pairs", 4, "volleyball.substitution", `{"team":"A","off":"s2","on":"s7"}`, "paired_sub"},
		"miss with no reason":       {"cricket_misses", 3, "cricket.miss", `{"kind":"","batter":"a1","bowler":"b1"}`, "bad_miss"},
		"miss before the innings":   {"cricket_misses", 1, "cricket.miss", `{"kind":"catch","batter":"a1","bowler":"b1"}`, "no_innings"},
		"miss by the batting side":  {"cricket_misses", 3, "cricket.miss", `{"kind":"catch","batter":"a1","bowler":"b1","fielder":"a2"}`, "unknown_player"},
		"miss off someone waiting":  {"cricket_misses", 3, "cricket.miss", `{"kind":"catch","batter":"a3","bowler":"b1"}`, "unknown_player"},
		"undo something older":      {tie, 5, Void, `{"target":"e3"}`, "bad_undo"},
		"correction breaks a ball": {
			tie,
			5,
			Amend,
			`{"target":"e3","type":"cricket.ball","payload":{"striker":"a1","non_striker":"a2","bowler":"b1","bat_runs":2}}`,
			"breaks_later_event",
		},
		"ball before the innings":  {tie, 1, "cricket.ball", ball(``), "no_innings"},
		"second toss":              {tie, 1, "cricket.toss", `{"winner":"A","decision":"bat"}`, "toss_done"},
		"toss without a choice":    {tie, 0, "cricket.toss", `{"winner":"A"}`, "bad_toss"},
		"innings inside another":   {tie, 3, "cricket.innings_start", `{"batting":"B","striker":"b1","non_striker":"b2","bowler":"a1"}`, "innings_open"},
		"same side bats again":     {tie, 16, "cricket.innings_start", `{"batting":"A","striker":"a1","non_striker":"a2","bowler":"b1"}`, "wrong_side"},
		"innings after the end":    {tie, 31, "cricket.innings_start", `{"batting":"A","striker":"a1","non_striker":"a2","bowler":"b1"}`, "innings_done"},
		"one batter at both ends":  {tie, 1, "cricket.innings_start", `{"batting":"A","striker":"a1","non_striker":"a1","bowler":"b1"}`, "same_batter"},
		"bowler from own side":     {tie, 1, "cricket.innings_start", `{"batting":"A","striker":"a1","non_striker":"a2","bowler":"a3"}`, "unknown_player"},
		"ball without a batter":    {tie, 7, "cricket.ball", ball(``), "need_batter"},
		"someone else bowls":       {tie, 3, "cricket.ball", `{"striker":"a2","non_striker":"a1","bowler":"b2","bat_runs":0}`, "wrong_bowler"},
		"thirteen runs":            {tie, 3, "cricket.ball", ball(`,"byes":13`), "bad_runs"},
		"wide and no-ball":         {tie, 3, "cricket.ball", ball(`,"wide":true,"no_ball":true`), "bad_extra"},
		"leg byes on a wide":       {tie, 3, "cricket.ball", ball(`,"wide":true,"leg_byes":1`), "bad_extra"},
		"byes and leg byes":        {tie, 3, "cricket.ball", ball(`,"byes":1,"leg_byes":1`), "bad_extra"},
		"boundary worth three":     {tie, 3, "cricket.ball", ball(`,"byes":3,"boundary":true`), "bad_runs"},
		"timed out on a ball":      {tie, 3, "cricket.ball", ball(`,"wicket":{"kind":"timed_out","batter":"a2"}`), "bad_wicket"},
		"non-striker bowled":       {tie, 3, "cricket.ball", ball(`,"wicket":{"kind":"bowled","batter":"a1"}`), "bad_wicket"},
		"runs with a catch":        {tie, 3, "cricket.ball", ball(`,"byes":1,"wicket":{"kind":"caught","batter":"a2"}`), "bad_wicket"},
		"caught by a team-mate":    {tie, 3, "cricket.ball", ball(`,"wicket":{"kind":"caught","batter":"a2","fielder":"a3"}`), "unknown_player"},
		"bowler swapped mid-over":  {tie, 3, "cricket.bowler_change", `{"bowler":"b2"}`, "mid_over"},
		"retiring from the bench":  {tie, 3, "cricket.retire", `{"batter":"a3"}`, "not_batting"},
		"third batter":             {tie, 3, "cricket.batter_in", `{"batter":"a3"}`, "crease_full"},
		"dismissed batter returns": {tie, 7, "cricket.batter_in", `{"batter":"a2"}`, "unknown_player"},
		"eleven penalty runs":      {tie, 3, "cricket.penalty_runs", `{"team":"A","runs":11}`, "bad_penalty"},
		"penalty after the end":    {tie, 31, "cricket.penalty_runs", `{"team":"A","runs":5}`, "match_over"},
		"no overs left":            {tie, 3, "cricket.revised_target", `{"target":0,"overs":0}`, "bad_target"},
		"target in first innings":  {tie, 3, "cricket.revised_target", `{"target":9,"overs":1}`, "bad_target"},
		"chase without a target":   {tie, 17, "cricket.revised_target", `{"target":0,"overs":1}`, "bad_target"},
		"shorter super over":       {"cricket_super_over", 33, "cricket.revised_target", `{"target":0,"overs":1}`, "bad_target"},
		"all out with one to come": {tie, 3, "cricket.innings_end", `{"reason":"all_out"}`, "not_all_out"},
		"innings ends for tea":     {tie, 3, "cricket.innings_end", `{"reason":"tea"}`, "bad_reason"},
		"unknown cricket entry":    {tie, 3, "cricket.streaker", `{}`, "unknown_event"},
		"goal before kick-off":     {red, 0, "football.goal", `{"team":"A","scorer":"r1","kind":"open_play"}`, "not_playing"},
		"kick-off twice":           {red, 1, "football.period_start", `{}`, "half_open"},
		"third half":               {red, 12, "football.period_start", `{}`, "match_over"},
		"resume a running clock":   {red, 1, "football.clock_resume", `{}`, "clock"},
		"pause a paused clock":     {"football_shootout", 9, "football.clock_pause", `{}`, "clock"},
		"shot after a red card":    {red, 4, "football.shot", `{"team":"B","player":"u3"}`, "not_on_field"},
		"goal for nobody":          {red, 1, "football.goal", `{"team":"C","scorer":"r1","kind":"open_play"}`, "unknown_team"},
		"goal of no kind":          {red, 1, "football.goal", `{"team":"A","scorer":"r1"}`, "bad_goal"},
		"assist to yourself":       {red, 1, "football.goal", `{"team":"A","scorer":"r1","assist":"r1","kind":"open_play"}`, "bad_assist"},
		"penalty with no outcome":  {red, 1, "football.penalty_kick", `{"team":"A","player":"r1"}`, "bad_penalty"},
		"green card":               {red, 1, "football.card", `{"team":"A","player":"r1","color":"green"}`, "bad_card"},
		"booked after a red":       {red, 4, "football.card", `{"team":"B","player":"u3","color":"yellow"}`, "bad_card"},
		"corner for nobody":        {red, 1, "football.corner", `{}`, "unknown_team"},
		"kicks in open play":       {red, 1, "football.shootout_kick", `{"team":"A","player":"r1","scored":true}`, "no_shootout"},
		"both kicks to one side":   {"football_shootout", 18, "football.shootout_kick", `{"team":"A","player":"r2","scored":true}`, "wrong_team"},
		"kicking twice in a round": {"football_shootout", 19, "football.shootout_kick", `{"team":"A","player":"r1","scored":true}`, "already_kicked"},
		"unknown football entry":   {red, 1, "football.streaker", `{}`, "unknown_event"},
		"shot between quarters":    {hoops, 12, "basketball.shot", `{"team":"A","player":"h1","points":2,"made":true}`, "not_playing"},
		"quarter inside another":   {hoops, 1, "basketball.period_start", `{}`, "quarter_open"},
		"resume in play":           {hoops, 1, "basketball.clock_resume", `{}`, "clock"},
		"pause in a pause":         {hoops, 3, "basketball.clock_pause", `{}`, "clock"},
		"rebound of no kind":       {hoops, 1, "basketball.rebound", `{"team":"A","player":"h1"}`, "bad_rebound"},
		"shot from the bench":      {hoops, 1, "basketball.shot", `{"team":"B","player":"l3","points":2,"made":true}`, "not_on_court"},
		"four-point shot":          {hoops, 1, "basketball.shot", `{"team":"A","player":"h1","points":4,"made":true}`, "bad_shot"},
		"timeout for nobody":       {hoops, 1, "basketball.timeout", `{}`, "unknown_team"},
		"wrong player replaced":    {"basketball_overtime", 7, "basketball.substitution", `{"team":"A","off":"h2","on":"h3"}`, "must_replace"},
		"fouled out player back":   {"basketball_overtime", 8, "basketball.substitution", `{"team":"A","off":"h3","on":"h1"}`, "fouled_out"},
		"already on court":         {hoops, 1, "basketball.substitution", `{"team":"A","off":"h1","on":"h2"}`, "already_on"},
		"change after the end":     {hoops, 15, "basketball.substitution", `{"team":"B","off":"l3","on":"l1"}`, "match_over"},
		"unknown basketball entry": {hoops, 1, "basketball.streaker", `{}`, "unknown_event"},
		"rally between sets":       {sets, 7, "volleyball.rally", `{"winner":"A"}`, "not_playing"},
		"set ended early":          {sets, 1, "volleyball.set_end", `{}`, "set_open"},
		"set inside another":       {sets, 1, "volleyball.set_start", `{"serving":"A"}`, "set_open"},
		"nobody serves":            {sets, 0, "volleyball.set_start", `{}`, "unknown_team"},
		"rally won by nobody":      {sets, 1, "volleyball.rally", `{}`, "unknown_team"},
		"kill from the bench":      {sets, 1, "volleyball.rally", `{"winner":"A","how":"kill","player":"s7"}`, "not_on_court"},
		"ace by a receiver":        {sets, 1, "volleyball.rally", `{"winner":"B","how":"ace","player":"t1"}`, "bad_ace"},
		"player without a reason":  {sets, 1, "volleyball.rally", `{"winner":"A","player":"s1"}`, "bad_rally"},
		"rally won by luck":        {sets, 1, "volleyball.rally", `{"winner":"A","how":"luck"}`, "bad_rally"},
		"error from the bench":     {sets, 2, "volleyball.rally", `{"winner":"B","error":{"player":"s2","kind":"attack"}}`, "not_on_court"},
		"serve error by receiver":  {sets, 1, "volleyball.rally", `{"winner":"A","error":{"player":"t1","kind":"serve"}}`, "bad_error"},
		"error of no kind":         {sets, 1, "volleyball.rally", `{"winner":"A","error":{"player":"t1"}}`, "bad_error"},
		"dig from the bench":       {sets, 1, "volleyball.rally", `{"winner":"A","touches":[{"player":"s7","kind":"dig"}]}`, "not_on_court"},
		"touch of no kind":         {sets, 1, "volleyball.rally", `{"winner":"A","touches":[{"player":"s1"}]}`, "bad_touch"},
		"sub for someone off":      {sets, 1, "volleyball.substitution", `{"team":"A","off":"s7","on":"s7"}`, "not_on_court"},
		"sub already on":           {sets, 1, "volleyball.substitution", `{"team":"A","off":"s1","on":"s2"}`, "already_on"},
		"libero as a sub":          {sets, 1, "volleyball.substitution", `{"team":"A","off":"s1","on":"sl"}`, "libero_sub"},
		"too many subs":            {sets, 2, "volleyball.substitution", `{"team":"A","off":"s1","on":"s2"}`, "no_subs"},
		"libero who isn't one":     {sets, 1, "volleyball.libero_swap", `{"team":"A","libero":"s7","player":"s6"}`, "not_libero"},
		"wrong return for libero":  {sets, 9, "volleyball.libero_swap", `{"team":"A","libero":"sl","player":"s1"}`, "bad_swap"},
		"unknown volleyball entry": {sets, 1, "volleyball.streaker", `{}`, "unknown_event"},
		"correcting nothing":       {tie, 3, Amend, `{"target":"e99","type":"cricket.ball","payload":{}}`, "bad_correction"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			g := load(t, c.match)
			g.Events = g.Events[:c.after]
			m := play(t, g)
			before := snapshotJSON(t, m)
			err := m.Append(Event{
				ID:         "new",
				Seq:        m.Seq() + 1,
				Type:       c.kind,
				Payload:    json.RawMessage(c.body),
				OccurredAt: time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC),
			})
			if err == nil || ErrorCode(err) != c.code {
				t.Fatalf("got %v (%s), want %s", err, ErrorCode(err), c.code)
			}
			if snapshotJSON(t, m) != before || m.Seq() != c.after {
				t.Error("a rejected entry changed the match")
			}
		})
	}
}

func TestBadSetupsAreRefused(t *testing.T) {
	lineups := func(sport SportID, change func(l *Lineups)) Setup {
		g := load(t, map[SportID]string{
			Cricket:    "cricket_tie",
			Football:   "football_red_card",
			Basketball: "basketball_timeout",
			Volleyball: "volleyball_changes",
		}[sport])
		change(&g.Setup.Lineups)
		return g.Setup
	}
	rules := func(sport SportID, rules string) Setup {
		s := lineups(sport, func(*Lineups) {})
		s.Config.Rules = json.RawMessage(rules)
		return s
	}
	for name, setup := range map[string]Setup{
		"unknown sport":       {Config: Config{Sport: "kabaddi"}},
		"cricket of no overs": rules(Cricket, `{"overs":0}`),
		"football of no time": rules(Football, `{"half_minutes":0}`),
		"unreadable rules":    rules(Basketball, `{"quarters":"four"}`),
		"basketball no fouls": rules(Basketball, `{"foul_limit":0}`),
		"even number of sets": rules(Volleyball, `{"sets":4}`),
		"team against itself": lineups(Cricket, func(l *Lineups) { l[1].ID = l[0].ID }),
		"player listed twice": lineups(Football, func(l *Lineups) { l[1].Players[0].ID = l[0].Players[0].ID }),
		"one starter":         lineups(Basketball, func(l *Lineups) { l[0].Players[1].Starting = false }),
		"too many starters":   lineups(Basketball, func(l *Lineups) { l[1].Players[2].Starting = true }),
		"libero in the six":   lineups(Volleyball, func(l *Lineups) { l[0].Players[0].Libero = true }),
	} {
		if _, err := NewMatch(setup); err == nil {
			t.Errorf("%s was accepted", name)
		}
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
