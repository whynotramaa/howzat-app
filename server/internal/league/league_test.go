package league

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
)

func names(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("t%d", i+1)
	}
	return out
}

func draw(t *testing.T, p Plan, n int) []Fixture {
	t.Helper()
	f, _, err := Draw(p, names(n))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestEveryLeagueSizeMeetsOnceAndPlaysOncePerRound(t *testing.T) {
	for n := 2; n <= 16; n++ {
		for _, double := range []bool{false, true} {
			met, busy := map[[2]string]int{}, map[string]bool{}
			for _, f := range draw(t, Plan{Format: League, Double: double}, n) {
				met[[2]string{f.Home, f.Away}]++
				for _, team := range []string{f.Home, f.Away} {
					key := fmt.Sprint(f.Round, team)
					if busy[key] {
						t.Fatalf("%d teams: %s plays twice in round %d", n, team, f.Round)
					}
					busy[key] = true
				}
			}
			for i, a := range names(n) {
				for _, b := range names(n)[i+1:] {
					home, away := met[[2]string{a, b}], met[[2]string{b, a}]
					if !double && home+away != 1 || double && (home != 1 || away != 1) {
						t.Fatalf("%d teams double=%v: %s and %s met %d and %d times", n, double, a, b, home, away)
					}
				}
			}
		}
	}
}

func TestKnockoutByesGoToTopSeeds(t *testing.T) {
	for n := 2; n <= 16; n++ {
		size := 1
		for size < n {
			size *= 2
		}
		byes, played := map[string]bool{}, 0
		seen := map[string]bool{}
		for _, f := range draw(t, Plan{Format: Knockout}, n) {
			if f.Bye {
				byes[f.Home] = true
			} else {
				played++
			}
			if f.Round == 1 {
				seen[f.Home], seen[f.Away] = true, true
			}
		}
		if played != n-1 || len(byes) != size-n {
			t.Fatalf("%d teams: %d matches, %d byes", n, played, len(byes))
		}
		for i, team := range names(n) {
			if !seen[team] || byes[team] != (i < size-n) {
				t.Fatalf("%d teams: %s seen=%v bye=%v", n, team, seen[team], byes[team])
			}
		}
	}
}

func TestGroupsKeepRivalsApartInTheFirstKnockoutRound(t *testing.T) {
	for groups := 2; groups <= 4; groups++ {
		fixtures := draw(t, Plan{Format: "groups", Groups: groups, Advance: 2}, groups*4)
		for _, f := range fixtures {
			var a, b, rank int
			if f.Stage != Knockout || f.Bye || f.Round != 1 {
				continue
			}
			if n, _ := fmt.Sscanf(f.HomeFrom, "rank:%d:%d", &a, &rank); n != 2 {
				t.Fatalf("bad source %q", f.HomeFrom)
			}
			_, _ = fmt.Sscanf(f.AwayFrom, "rank:%d:%d", &b, &rank)
			if a == b {
				t.Errorf("%d groups: group %d meets itself", groups, a)
			}
		}
	}
	if _, _, err := Draw(Plan{Format: "groups", Groups: 3, Advance: 2}, names(5)); !errors.Is(err, ErrShape) {
		t.Fatalf("got %v", err)
	}
}

func calendar(days, slots int) *Calendar {
	first := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	return &Calendar{
		Grounds: []Ground{{ID: "g", Name: "Main ground", Slots: slots, Opens: 9 * time.Hour, Closes: 18 * time.Hour}},
		First:   first,
		Last:    first.AddDate(0, 0, days-1),
		Length:  2 * time.Hour,
		Rest:    time.Hour,
	}
}

func games(fixtures []Fixture) []Game {
	var out []Game
	for i, f := range fixtures {
		out = append(out, Game{ID: fmt.Sprint(i), Teams: []string{f.Home, f.Away}})
	}
	return out
}

func TestSchedulesHaveNoClashes(t *testing.T) {
	for n := 5; n <= 16; n++ {
		c := calendar(30, 2)
		got, err := c.Fit(games(draw(t, Plan{Format: League}, n)))
		if err != nil {
			t.Fatalf("%d teams: %v", n, err)
		}
		all := []Booking{}
		for _, b := range got {
			all = append(all, b)
		}
		for i, a := range all {
			for _, b := range all[i+1:] {
				overlap := a.From.Before(b.To) && b.From.Before(a.To)
				if overlap && a.Slot == b.Slot {
					t.Fatalf("%d teams: slot %d double booked at %s", n, a.Slot, a.From)
				}
				if slices.ContainsFunc(a.Teams, func(x string) bool { return slices.Contains(b.Teams, x) }) && a.From.Before(b.To.Add(c.Rest)) && b.From.Before(a.To.Add(c.Rest)) {
					t.Fatalf("%d teams: no rest between %s and %s", n, a.From, b.From)
				}
			}
		}
	}
}

func TestImpossibleSchedulesNameTheLimit(t *testing.T) {
	limit := func(c *Calendar, n int) string {
		var b *Blocked
		if _, err := c.Fit(games(draw(t, Plan{Format: League}, n))); !errors.As(err, &b) {
			t.Fatalf("got %v", err)
		}
		return b.Limit
	}
	if got := limit(calendar(1, 1), 6); got != "grounds" {
		t.Errorf("one day: %s", got)
	}
	long := calendar(5, 1)
	long.Length = 10 * time.Hour
	if got := limit(long, 4); got != "hours" {
		t.Errorf("long match: %s", got)
	}
	if got := limit(calendar(1, 9), 6); got != "rest" {
		t.Errorf("many slots: %s", got)
	}
}

func TestMovingAMatchChecksTheSameRules(t *testing.T) {
	day := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC)
	at := func(h int) time.Time { return day.Add(time.Duration(h) * time.Hour) }
	c := calendar(3, 1)
	c.People = map[string][]string{"a": {"asha"}, "x": {"asha"}}
	c.Busy = []Booking{
		{ID: "1", Ground: "g", Slot: 1, From: at(9), To: at(11), Teams: []string{"a", "b"}},
		{ID: "2", Ground: "other", Slot: 1, From: at(14), To: at(16), Teams: []string{"a", "c"}},
	}
	for _, tc := range []struct {
		hour  int
		teams []string
		want  string
	}{
		{8, []string{"p", "q"}, "hours"},
		{17, []string{"p", "q"}, "hours"},
		{10, []string{"p", "q"}, "grounds"},
		{11, []string{"b", "q"}, "rest"},
		{12, []string{"b", "q"}, ""},
		{14, []string{"x", "q"}, "rest"},
	} {
		_, err := c.Check(Booking{ID: "9", Ground: "g", From: at(tc.hour), Teams: tc.teams})
		var b *Blocked
		got := ""
		if errors.As(err, &b) {
			got = b.Limit
		}
		if got != tc.want {
			t.Errorf("%02d:00 %v: %q, want %q", tc.hour, tc.teams, got, tc.want)
		}
	}
	if _, err := c.Check(Booking{ID: "1", Ground: "g", From: at(10), Teams: []string{"a", "b"}}); err != nil {
		t.Errorf("a match clashed with itself: %v", err)
	}
}

func goals(home, away string, h, a int) Result {
	r := Result{Home: home, Away: away, Outcome: Played, Metrics: map[string]map[string]int{home: {"for": h, "against": a}, away: {"for": a, "against": h}}}
	if h > a {
		r.Winner = home
	} else if a > h {
		r.Winner = away
	}
	return r
}

func order(rows []Row) (out []string) {
	for _, r := range rows {
		out = append(out, r.TeamID)
	}
	return out
}

func football(results ...Result) []Row {
	return Table([]string{"a", "b", "c", "d"}, results, DefaultPoints(engine.Football), DefaultTiebreakers(engine.Football), nil)
}

func TestFootballTiebreakers(t *testing.T) {
	if got := order(football(goals("a", "c", 1, 0), goals("b", "c", 3, 0), goals("a", "b", 0, 0))); !slices.Equal(got, []string{"b", "a", "d", "c"}) {
		t.Errorf("goal difference: %v", got)
	}
	if got := order(football(goals("a", "c", 1, 0), goals("b", "d", 3, 2))); !slices.Equal(got[:2], []string{"b", "a"}) {
		t.Errorf("goals scored: %v", got)
	}
	if got := order(football(goals("b", "a", 1, 0), goals("a", "d", 1, 0), goals("c", "b", 1, 0))); !slices.Equal(got, []string{"c", "b", "a", "d"}) {
		t.Errorf("head to head: %v", got)
	}
}

func cricketResult(home, away string, winner string, h, hBalls, a, aBalls int) Result {
	side := func(f, fb, g, gb int) map[string]int {
		return map[string]int{"for": f, "balls_faced": fb, "against": g, "balls_bowled": gb, "balls_per_over": 6}
	}
	return Result{
		Home:    home,
		Away:    away,
		Winner:  winner,
		Outcome: Played,
		Metrics: map[string]map[string]int{home: side(h, hBalls, a, aBalls), away: side(a, aBalls, h, hBalls)},
	}
}

func TestCricketNetRunRate(t *testing.T) {
	results := []Result{
		cricketResult("a", "b", "a", 160, 120, 100, 120),
		cricketResult("c", "d", "c", 121, 60, 120, 120),
		{Home: "a", Away: "c", Outcome: Abandoned, Metrics: map[string]map[string]int{"a": {"for": 500, "balls_faced": 6}}},
	}
	rows := Table([]string{"a", "b", "c", "d"}, results, DefaultPoints(engine.Cricket), DefaultTiebreakers(engine.Cricket), nil)
	if got := order(rows); !slices.Equal(got, []string{"c", "a", "b", "d"}) {
		t.Fatalf("got %v", got)
	}
	if rows[1].Extra != "+3.000" || rows[0].Extra != "+6.100" || rows[0].Points != 3 || rows[1].Played != 2 {
		t.Fatalf("got %+v", rows)
	}
}

func TestVolleyballPointsDependOnSets(t *testing.T) {
	sets := func(home, away string, h, a int) Result {
		r := goals(home, away, h, a)
		r.Metrics = map[string]map[string]int{home: {"sets_for": h, "sets_against": a}, away: {"sets_for": a, "sets_against": h}}
		return r
	}
	rows := Table([]string{"a", "b", "c"}, []Result{sets("a", "b", 3, 2), sets("b", "c", 3, 1)}, DefaultPoints(engine.Volleyball), DefaultTiebreakers(engine.Volleyball), nil)
	if rows[0].TeamID != "b" || rows[0].Points != 4 || rows[1].Points != 2 || rows[2].Points != 0 {
		t.Fatalf("got %+v", rows)
	}
}

func TestBasketballForfeitAndHeadToHead(t *testing.T) {
	forfeit := Result{Home: "a", Away: "b", Winner: "a", Outcome: Walkover}
	rows := Table([]string{"a", "b"}, []Result{forfeit}, DefaultPoints(engine.Basketball), DefaultTiebreakers(engine.Basketball), nil)
	if rows[0].Points != 2 || rows[1].Points != 0 {
		t.Fatalf("got %+v", rows)
	}
	rows = Table([]string{"a", "b", "c", "d"}, []Result{
		goals("a", "b", 60, 59),
		goals("b", "c", 90, 50),
		goals("d", "a", 80, 50),
	}, DefaultPoints(engine.Basketball), DefaultTiebreakers(engine.Basketball), nil)
	if got := order(rows); !slices.Equal(got[:2], []string{"a", "b"}) {
		t.Fatalf("head to head: %v", got)
	}
}

func TestDrawingLots(t *testing.T) {
	results := []Result{goals("a", "b", 1, 1)}
	rows := Table([]string{"a", "b"}, results, DefaultPoints(engine.Football), DefaultTiebreakers(engine.Football), nil)
	if !rows[0].Tied || !rows[1].Tied {
		t.Fatalf("tie not marked: %+v", rows)
	}
	rows = Table([]string{"a", "b"}, results, DefaultPoints(engine.Football), DefaultTiebreakers(engine.Football), map[string]int{"a": 2, "b": 1})
	if rows[0].TeamID != "b" || rows[0].Tied {
		t.Fatalf("lots ignored: %+v", rows)
	}
}

func TestBalanceSpreadsKeepersThenStrength(t *testing.T) {
	var members []Member
	for i := range 22 {
		role := "batter"
		if i < 2 {
			role = "keeper"
		}
		members = append(members, Member{ID: fmt.Sprintf("m%02d", i), Role: role, Score: i * 4})
	}
	placed, totals := Balance([]string{"x", "y"}, nil, members, [][]string{{"keeper"}})
	sizes := map[string]int{}
	for _, team := range placed {
		sizes[team]++
	}
	if placed["m00"] == placed["m01"] || sizes["x"] != 11 || sizes["y"] != 11 || max(totals["x"], totals["y"])-min(totals["x"], totals["y"]) > 8 {
		t.Fatalf("sizes %v totals %v", sizes, totals)
	}
}

func TestSnakeOrder(t *testing.T) {
	var got []string
	for i := range 6 {
		got = append(got, SnakeTurn([]string{"1", "2", "3"}, i))
	}
	if !slices.Equal(got, []string{"1", "2", "3", "3", "2", "1"}) {
		t.Fatalf("got %v", got)
	}
}
