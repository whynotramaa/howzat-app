package engine

import (
	"fmt"
	"slices"
	"strings"
)

const (
	chaseTalk  = 12
	dotRun     = 4
	bowlerHaul = 3
)

type Call struct {
	EventID string   `json:"event_id"`
	Innings int      `json:"innings"`
	Over    int      `json:"over"`
	Ball    string   `json:"ball"`
	Kind    string   `json:"kind"`
	Mark    string   `json:"mark"`
	Head    string   `json:"head"`
	Text    string   `json:"text"`
	Extra   string   `json:"extra"`
	End     *OverEnd `json:"end"`
}

type OverEnd struct {
	Runs    int    `json:"runs"`
	Wickets int    `json:"wickets"`
	Score   string `json:"score"`
	Bowler  string `json:"bowler"`
	Figures string `json:"figures"`
}

type stroke struct{ short, full, plain string }

var strokes = []stroke{
	{"pull", "flick", "turn"},
	{"pull", "flick", "turn"},
	{"pull", "whip", "work"},
	{"pull", "drive", "hit"},
	{"punch", "drive", "hit"},
	{"punch", "drive", "play"},
	{"cut", "squeeze", "play"},
	{"cut", "steer", "steer"},
}

var played = map[string]string{
	"pull": "pulled", "flick": "flicked", "turn": "turned", "whip": "whipped", "work": "worked", "drive": "driven",
	"hit": "hit", "punch": "punched", "play": "played", "cut": "cut", "squeeze": "squeezed", "steer": "steered", "lift": "lifted",
}

var lofted = []string{"pull", "drive", "flick", "whip", "hit"}

var places = []string{"fine leg", "square leg", "midwicket", "long on", "long off", "cover", "point", "third man"}

func (m *Match) Commentary() ([]Call, error) {
	out := []Call{}
	if m.setup.Config.Sport != Cricket {
		return out, nil
	}
	resolved, _, err := resolve(m.log)
	if err != nil {
		return nil, err
	}
	state, err := m.sport.Init(m.setup.Config, m.setup.Lineups)
	if err != nil {
		return nil, err
	}
	var talk talker
	for _, e := range resolved {
		before := state.(*CricketState)
		if state, err = m.sport.Apply(state, e); err != nil {
			return nil, err
		}
		after := state.(*CricketState)
		if e.Type != "cricket.ball" {
			if call, ok := aside(m, after, e); ok {
				out = append(out, call)
			}
			continue
		}
		b, err := decode[CricketBall](e)
		if err != nil {
			return nil, err
		}
		out = append(out, talk.ball(before, after, e.ID, b))
	}
	return out, nil
}

func aside(m *Match, s *CricketState, e Event) (Call, bool) {
	kinds := map[string]string{
		"cricket.miss": "miss", "cricket.bowler_change": "bowler", "cricket.batter_in": "batter", "cricket.innings_start": "start",
		"cricket.super_over_start": "start", "cricket.innings_end": "end", "cricket.retire": "batter", "cricket.substitution": "swap",
		"cricket.penalty_runs": "note", "cricket.revised_target": "note", "cricket.toss": "start",
	}
	kind, ok := kinds[e.Type]
	if !ok {
		return Call{}, false
	}
	call := Call{EventID: e.ID, Kind: kind, Text: m.Describe(e)}
	if n := len(s.Innings) - 1; n >= 0 {
		in := &s.Innings[n]
		call.Innings, call.Over = n, max(in.Balls-1, 0)/s.Rules.BallsPerOver
		if kind == "bowler" || kind == "batter" && in.Bowler == "" {
			call.Over = in.Balls / s.Rules.BallsPerOver
		}
		if kind == "start" {
			call.Text += ", " + s.Lineups[in.Batting].Name + " to bat"
		}
	}
	return call, true
}

type talker struct {
	taken   map[string]int
	dots    int
	at      int
	over    int
	runs    int
	wickets int
}

func (t *talker) ball(before, after *CricketState, id string, b CricketBall) Call {
	n := len(before.Innings) - 1
	in, next := &before.Innings[n], &after.Innings[n]
	name := before.Lineups.name
	legal := !b.Wide && !b.NoBall
	if t.taken == nil || t.at != n {
		*t = talker{taken: map[string]int{}, at: n, over: -1}
	}
	if over := in.Balls / before.Rules.BallsPerOver; over != t.over {
		t.over, t.runs, t.wickets = over, in.Runs, in.Wickets
	}
	ran := b.BatRuns + b.Byes + b.LegByes
	mark := markFor(id, b, next.Runs-in.Runs, ran, legal)
	call := Call{
		EventID: id, Innings: n, Over: in.Balls / before.Rules.BallsPerOver, Kind: mark.Kind, Mark: mark.Text,
		Ball: fmt.Sprintf("%d.%d", in.Balls/before.Rules.BallsPerOver, in.Balls%before.Rules.BallsPerOver+1),
		Head: name(b.Bowler) + " to " + name(b.Striker),
		Text: tell(b, before),
	}
	call.Extra = strings.Join(t.asides(before, in, next, b), " ")
	if legal && next.Balls%before.Rules.BallsPerOver == 0 {
		call.End = t.close(before, next, b)
	}
	return call
}

func tell(b CricketBall, s *CricketState) string {
	batter := first(s.Lineups.name(b.Striker))
	where, big := pitchedAt(b), b.Wicket != nil || b.Boundary
	var what string
	switch {
	case b.Wicket != nil:
		what = fallen(b, s)
	case b.Wide:
		what = "wide"
		if side := []string{"", " outside off", "", " down leg"}[b.Line]; side != "" {
			what += side
		}
		where = ""
		if b.Byes > 0 {
			what += fmt.Sprintf(", and they run %d", b.Byes)
		}
	case b.Byes > 0:
		what = "past the bat for " + plural(b.Byes, "bye")
	case b.LegByes > 0:
		what = "off the pads for " + plural(b.LegByes, "leg bye")
	case b.BatRuns == 0 && b.Length == 5:
		what = "dug out"
	case b.BatRuns == 0:
		what = "no run"
	case b.Boundary:
		what = fmt.Sprintf("%s %ss it %s for %s", batter, stroked(b), headed(b), counted(b.BatRuns))
	default:
		what = strings.TrimSpace(played[stroked(b)]+" "+headed(b)) + " for " + counted(b.BatRuns)
	}
	if where != "" && big {
		what = where + ", and " + what
	} else if where != "" {
		what = where + ", " + what
	}
	if b.NoBall {
		what = "no-ball! " + strings.ToUpper(what[:1]) + what[1:]
	}
	if big {
		return strings.TrimSuffix(sentence(what), ".") + "!"
	}
	return sentence(what)
}

func pitchedAt(b CricketBall) string {
	if b.Length == 0 {
		return ""
	}
	return PitchLengths[b.Length-1] + []string{"", " outside off", "", " down leg"}[b.Line]
}

func stroked(b CricketBall) string {
	if b.Zone == 0 || b.Zone > len(strokes) {
		return "hit"
	}
	shot := strokes[b.Zone-1]
	how := shot.plain
	switch {
	case b.Line == 3 && b.Zone >= 6 || b.Line == 1 && b.Zone == 1:
		how = "hit"
	case b.Length == 1 || b.Length == 2:
		how = shot.short
	case b.Length >= 4:
		how = shot.full
	}
	if b.Boundary && b.BatRuns == 6 && !slices.Contains(lofted, how) {
		return "lift"
	}
	return how
}

func headed(b CricketBall) string {
	if b.Zone == 0 || b.Zone > len(places) {
		return ""
	}
	link := "to "
	switch {
	case b.Boundary && b.BatRuns == 6:
		link = "over "
	case b.Boundary && (b.Zone == 4 || b.Zone == 5 || b.Zone == 8):
		link = "past "
	case b.Boundary:
		link = "through "
	}
	return link + places[b.Zone-1]
}

func counted(runs int) string {
	words := []string{"none", "one", "two", "three", "four", "five", "six"}
	if runs < len(words) {
		return words[runs]
	}
	return fmt.Sprint(runs)
}

func fallen(b CricketBall, s *CricketState) string {
	w := b.Wicket
	who, helper := first(s.Lineups.name(w.Batter)), s.Lineups.name(w.Fielder)
	by := func(text string) string {
		if helper == "" {
			return text
		}
		return text + " by " + helper
	}
	switch w.Kind {
	case "bowled":
		return who + " is bowled"
	case "lbw":
		return who + " is out lbw"
	case "caught":
		if w.Fielder != "" && w.Fielder == b.Bowler {
			return who + " is caught and bowled"
		}
		if b.Zone > 0 && b.Zone <= len(places) {
			return by(who + " is caught at " + places[b.Zone-1])
		}
		return by(who + " is caught")
	case "stumped":
		if b.Wide {
			return "wide, and " + by(who+" is stumped")
		}
		return by(who + " is stumped")
	case "run_out":
		text := by(who + " is run out")
		if n := b.BatRuns + b.Byes + b.LegByes; n > 0 {
			return plural(n, "run") + ", then " + text
		}
		return text
	case "hit_wicket":
		return who + " is out hit wicket"
	}
	return who + " is out, " + strings.ReplaceAll(w.Kind, "_", " ")
}

func (t *talker) asides(s *CricketState, in, next *CricketInnings, b CricketBall) []string {
	var out []string
	add := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }
	name := s.Lineups.name
	if w := b.Wicket; w != nil {
		gone := next.batter(w.Batter)
		add("%s out for %d off %d.", first(name(w.Batter)), gone.Runs, gone.Balls)
	}
	if was, now := in.batter(b.Striker), next.batter(b.Striker); was.Runs/50 < now.Runs/50 {
		add("%d up for %s off %s.", now.Runs/50*50, first(name(b.Striker)), plural(now.Balls, "ball"))
	}
	if in.Runs/50 < next.Runs/50 {
		add("%d up for %s.", next.Runs/50*50, s.Lineups[in.Batting].Name)
	}
	took := b.Wicket != nil && slices.Contains(bowlerWickets, b.Wicket.Kind)
	if took {
		t.taken[b.Bowler]++
		if t.taken[b.Bowler] == 3 {
			add("Hat-trick for %s!", first(name(b.Bowler)))
		} else if n := next.bowler(b.Bowler).Wickets; n >= bowlerHaul {
			add("%d wickets for %s.", n, first(name(b.Bowler)))
		}
	} else if !b.Wide || b.Wicket != nil {
		t.taken[b.Bowler] = 0
	}
	if next.Runs == in.Runs && b.Wicket == nil {
		if t.dots++; t.dots == dotRun {
			add("%d dots in a row.", dotRun)
		}
	} else {
		t.dots = 0
	}
	left := next.Overs*s.Rules.BallsPerOver - next.Balls
	switch need := next.Target - next.Runs; {
	case next.Target > 0 && need <= 0:
		add("%s win!", s.Lineups[in.Batting].Name)
	case next.Target > 0 && !next.Closed && left <= chaseTalk && left > 0:
		add("%d needed from %d.", need, left)
	}
	return out
}

func (t *talker) close(s *CricketState, in *CricketInnings, b CricketBall) *OverEnd {
	bowler := in.bowler(b.Bowler)
	return &OverEnd{
		Runs: in.Runs - t.runs, Wickets: in.Wickets - t.wickets,
		Score:   fmt.Sprintf("%s %d/%d", s.Lineups[in.Batting].Name, in.Runs, in.Wickets),
		Bowler:  s.Lineups.name(b.Bowler),
		Figures: fmt.Sprintf("%d for %d off %s", bowler.Wickets, bowler.Runs, plural(bowler.Balls/s.Rules.BallsPerOver, "over")),
	}
}

func first(name string) string {
	word, _, _ := strings.Cut(name, " ")
	if word == "Player" {
		return name
	}
	return word
}

func sentence(text string) string { return strings.ToUpper(text[:1]) + text[1:] + "." }
