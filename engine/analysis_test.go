package engine

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

type innings struct {
	stage   int
	calm    float64
	tight   float64
	wickets bool
}

func spell(rng *rand.Rand, in innings, balls int) []Delivery {
	var out []Delivery
	for i := range balls {
		gone := in.wickets && i%16 == 0
		d := Delivery{Stage: in.stage, Batter: "a", Partner: "b", Bowler: "z", Legal: true, Ball: i, Faced: 20 + i, BallsLeft: 60, WicketsLeft: 8}
		if gone {
			d.Batter, d.Partner, d.Out, d.OutID = "b", "a", "bowled", "b"
			out = append(out, d)
			continue
		}
		rate := in.calm
		if in.wickets && i%16 <= lookBack {
			rate = in.tight
		}
		if rng.Float64() < rate/4 {
			d.Runs, d.Conceded, d.Total, d.Boundary = 4, 4, 4, true
		}
		out = append(out, d)
	}
	return out
}

func row(p Pressure, key string) PressureRow {
	for _, r := range p.Rows {
		if r.Key == key {
			return r
		}
	}
	return PressureRow{}
}

func TestPressureIgnoresWhenSomeoneBats(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	wrong := 0
	const tries = 200
	for range tries {
		var games [][]Delivery
		for range 8 {
			games = append(games, spell(rng, innings{stage: 2, calm: 1.5, tight: 1.5, wickets: true}, 48), spell(rng, innings{stage: 1, calm: 1.1, tight: 1.1}, 40))
		}
		if v := row(PressureOf(games, "a", false, Par{}), "all").Verdict; v != Even {
			wrong++
		}
	}
	if share := float64(wrong) / tries; share > 0.15 {
		t.Errorf("called %.0f%% of steady players better or worse", share*100)
	}
}

func TestPressureFindsARealDrop(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	found, backwards := 0, 0
	const tries = 100
	for range tries {
		var games [][]Delivery
		for range 20 {
			games = append(games, spell(rng, innings{stage: 1, calm: 1.6, tight: 0.7, wickets: true}, 64))
		}
		switch row(PressureOf(games, "a", false, Par{}), "wicket").Verdict {
		case Behind:
			found++
		case Ahead:
			backwards++
		}
	}
	if found < 85 || backwards > 0 {
		t.Errorf("found the drop %d times in %d, read it backwards %d times", found, tries, backwards)
	}
}

func TestPressureSaysWhenItIsTooEarly(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 6))
	p := PressureOf([][]Delivery{spell(rng, innings{stage: 1, calm: 1, tight: 1, wickets: true}, 30)}, "a", false, Par{})
	if r := row(p, "all"); r.Verdict != Early || r.Change != 0 {
		t.Errorf("a short innings gave %+v", r)
	}
}

func TestDuelsWaitForEnoughBalls(t *testing.T) {
	face := func(bowler string, balls, runs int, out bool) []Delivery {
		var list []Delivery
		for i := range balls {
			list = append(list, Delivery{Stage: 1, Batter: "a", Partner: "b", Bowler: bowler, Legal: true, Faced: i, Runs: runs, Boundary: runs == 4})
		}
		if out {
			last := &list[len(list)-1]
			last.Runs, last.Boundary, last.Out, last.OutID = 0, false, "bowled", "a"
		}
		return list
	}
	games := [][]Delivery{face("kind", 20, 4, false), face("hard", 24, 0, true), face("new", 5, 4, false)}
	want := map[string]Verdict{"kind": Ahead, "hard": Behind, "new": Early}
	for _, d := range Duels(games, "a", false, Par{}) {
		if d.Verdict != want[d.Rival] {
			t.Errorf("against %s: %s, want %s", d.Rival, d.Verdict, want[d.Rival])
		}
	}
	if d := Duels(games, "hard", true, Par{})[0]; d.Verdict != Ahead || d.Text != "1 wicket for 0 runs in 24 balls" {
		t.Errorf("the bowler's side reads %+v", d)
	}
}

func TestPlanRestsATiredBowlerAndSplitsTheNewBallFromTheClose(t *testing.T) {
	var game []Delivery
	for _, bowler := range []string{"a", "b", "c"} {
		for _, stage := range []int{0, 2} {
			for range 24 {
				game = append(game, Delivery{Batter: "x", Bowler: bowler, Stage: stage, Legal: true})
			}
		}
	}
	own := []Player{{ID: "a", Name: "Asha"}, {ID: "b", Name: "Bo"}, {ID: "c", Name: "Cy"}}
	plan := Planner{Own: own, Games: [][]Delivery{game}, Loads: map[string]Workload{"a": {Status: LoadRise, Lead: "Busy"}}, Par: ParOf(nil)}.Plan()
	picked := map[string]string{}
	for _, note := range plan.Bowling {
		picked[note.Key] = note.People[0]
	}
	if picked["new_ball"] != "b" || picked["closing"] != "c" || picked["load"] != "a" {
		t.Errorf("got %v", picked)
	}
}

func TestPairsCountEachStandOnce(t *testing.T) {
	ball := func(striker, other string, stand, runs int, out string) Delivery {
		d := Delivery{Batter: striker, Partner: other, Stand: stand, Total: runs, Runs: runs}
		if out != "" {
			d.Out, d.OutID = "bowled", out
		}
		return d
	}
	games := [][]Delivery{
		{ball("a", "b", 0, 3, ""), ball("b", "a", 0, 1, ""), ball("a", "b", 0, 0, "a")},
		{ball("b", "a", 0, 6, ""), ball("b", "a", 0, 0, "b"), ball("a", "c", 1, 2, "")},
		{ball("b", "a", 0, 5, "")},
	}
	pairs := Pairs(games, "a")
	if p := pairs[0]; p.Partner != "b" || p.Stands != 3 || p.Broken != 2 || p.Runs != 15 || p.Best != 6 || p.Average != 5 || !p.Enough {
		t.Errorf("got %+v", p)
	}
	if p := pairs[1]; p.Partner != "c" || p.Enough {
		t.Errorf("one stand is not enough: %+v", p)
	}
}

func TestWorkload(t *testing.T) {
	week := func(perWeek ...int) []LoadDay {
		var days []LoadDay
		for i, balls := range perWeek {
			days = append(days, LoadDay{Day: fmt.Sprintf("2026-%02d-%02d", 11+(i*7+2)/30, (i*7+2)%30+1), Nets: balls})
		}
		return days
	}
	for _, c := range []struct {
		name   string
		days   []LoadDay
		today  string
		status LoadStatus
	}{
		{"nothing", nil, "2026-12-10", LoadNone},
		{"first week", week(60), "2026-11-05", LoadBuilding},
		{"even weeks", week(60, 60, 60, 60, 60), "2026-12-02", LoadSteady},
		{"doubled", week(60, 60, 60, 60, 130), "2026-12-02", LoadRise},
		{"rest", week(60, 60, 60, 60, 10), "2026-12-02", LoadLight},
		{"small rise", week(6, 6, 6, 6, 18), "2026-12-02", LoadSteady},
	} {
		got, err := WorkloadOf(c.days, c.today)
		if err != nil || got.Status != c.status {
			t.Errorf("%s: %s (%d against %d) %v, want %s", c.name, got.Status, got.Week, got.Usual, err, c.status)
		}
	}
}

func TestSkillsNeedAGroupAndEnoughBalls(t *testing.T) {
	group := map[string]map[string]int{"few": {"runs": 20, "balls": 5}}
	for i := range 6 {
		group[fmt.Sprint(i)] = map[string]int{"runs": 60 + 20*i, "balls": 100, "dots_faced": 50 - 5*i, "matches": 5}
	}
	level := func(w SkillWeb, key string) SkillLevel {
		for _, l := range w.Levels {
			if l.Key == key {
				return l
			}
		}
		return SkillLevel{}
	}
	best, worst := SkillsInGroup(Cricket, "5", group, nil), SkillsInGroup(Cricket, "0", group, nil)
	if b, w := level(best, "scoring"), level(worst, "scoring"); b.Level != 92 || w.Level != 8 || !b.Enough {
		t.Errorf("best %v, worst %v", b.Level, w.Level)
	}
	if b := level(best, "rotating"); b.Level != 92 {
		t.Errorf("fewest dots should lead, got %v", b.Level)
	}
	if l := level(SkillsInGroup(Cricket, "few", group, nil), "scoring"); l.Enough {
		t.Errorf("5 balls ranked at %v", l.Level)
	}
	if w := SkillsInGroup(Cricket, "0", map[string]map[string]int{"0": group["0"], "1": group["1"]}, nil); level(w, "scoring").Enough {
		t.Error("ranked in a group of two")
	}
}

func TestDeliveriesAndStoryFollowTheMatch(t *testing.T) {
	eachGolden(t, func(t *testing.T, g golden) {
		if g.Setup.Config.Sport != Cricket {
			t.Skip()
		}
		game := play(t, g)
		balls, err := game.Deliveries()
		if err != nil {
			t.Fatal(err)
		}
		state := game.State().(*CricketState)
		runs, legal := [2]int{}, [2]int{}
		for _, d := range balls {
			runs[d.Innings] += d.Total
			if d.Legal {
				legal[d.Innings]++
			}
		}
		for i, in := range state.mainInnings() {
			if runs[i] != in.Runs-in.Extras.Penalty || legal[i] != in.Balls {
				t.Errorf("innings %d has %d runs off %d in its balls, %d off %d on the board", i, runs[i], legal[i], in.Runs, in.Balls)
			}
		}
		story, err := game.Story(Par{})
		if err != nil {
			t.Fatal(err)
		}
		if len(balls) > 0 && len(story.Points) != len(balls)+1 {
			t.Errorf("%d points for %d balls", len(story.Points), len(balls))
		}
		if r := game.Result(); r.Finished && r.Winner != "" {
			want := 0.0
			if r.Winner == story.TeamID {
				want = 100
			}
			if last := story.Points[len(story.Points)-1].Chance; last != want {
				t.Errorf("the story ends on %v, want %v", last, want)
			}
		}
	})
}

func TestMissesReachTheBall(t *testing.T) {
	balls, err := play(t, load(t, "cricket_misses")).Deliveries()
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range balls {
		if d.Missed == "catch" {
			return
		}
	}
	t.Error("the dropped catch was lost")
}

func TestPitchMapReadsBothWays(t *testing.T) {
	var balls []Delivery
	for i := range 20 {
		good := Delivery{Batter: "a", Bowler: "z", Legal: true, Length: 3, Line: 2}
		if i == 0 {
			good.Out, good.OutID = "bowled", "a"
		}
		balls = append(balls, good, Delivery{Batter: "a", Bowler: "z", Legal: true, Length: 1, Line: 3, Runs: 4, Conceded: 4})
	}
	nets := slices.Repeat([]PitchSpot{{Length: 5, Line: 2, X: 40, Y: 60}}, 12)
	m := PitchOf([][]Delivery{balls}, "z", true, nets)
	if m.Balls != 40 || m.Nets != 12 || len(m.Cells) != 3 {
		t.Errorf("got %+v", m)
	}
	if want := "Best: good length, on the stumps (20 balls, 0 runs, 1 wicket). Costs most: short, down leg (20 balls, 80 runs)"; m.Lead != want {
		t.Errorf("lead %q", m.Lead)
	}
	if CheckPitch(nets, 11) == nil || CheckPitch(nets, 12) != nil {
		t.Error("the pitch must not hold more balls than were bowled")
	}
}
