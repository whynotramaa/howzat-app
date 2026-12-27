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
	bigScore   = 30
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
	Stamp   string   `json:"stamp"`
	Aloud   string   `json:"aloud"`
	End     *OverEnd `json:"end"`
}

type OverEnd struct {
	Runs    int    `json:"runs"`
	Wickets int    `json:"wickets"`
	Score   string `json:"score"`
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
			if call, ok := talk.aside(after, e); ok {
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

func (t *talker) aside(s *CricketState, e Event) (Call, bool) {
	kind, stamp := cricketMoment(e)
	text := t.voice.event(s, e)
	if text == "" {
		return Call{}, false
	}
	call := Call{EventID: e.ID, Kind: kind, Stamp: stamp, Text: sentence(text)}
	call.Aloud = call.Text
	if n := len(s.Innings) - 1; n >= 0 {
		in := &s.Innings[n]
		call.Innings, call.Over = n, max(in.Balls-1, 0)/s.Rules.BallsPerOver
		if kind == "bowler" || kind == "batter" && in.Bowler == "" {
			call.Over = in.Balls / s.Rules.BallsPerOver
		}
		if kind == "end" {
			call.Stamp = fmt.Sprint(in.Runs)
		}
	}
	return call, true
}

func (v *voice) event(s *CricketState, e Event) string {
	name := s.Lineups.name
	switch e.Type {
	case "cricket.toss":
		if p, err := decode[CricketToss](e); err == nil {
			if side := s.Lineups.team(p.Winner); side >= 0 {
				return s.Lineups[side].Name + " win the toss and choose to " + p.Decision
			}
		}
	case "cricket.innings_start", "cricket.super_over_start":
		if len(s.Innings) == 0 {
			return ""
		}
		in := &s.Innings[len(s.Innings)-1]
		facts := []string{"{T}", s.Lineups[in.Batting].Name, "{N}", fmt.Sprint(in.Target)}
		if in.Target > 0 {
			return v.say(e.ID, "chase", chaseStarts, facts...)
		}
		return v.say(e.ID, "start", firstStarts, facts...)
	case "cricket.innings_end":
		if n := len(s.Innings) - 1; n >= 0 {
			in := &s.Innings[n]
			return v.say(e.ID, "end", ends, "{T}", s.Lineups[in.Batting].Name, "{N}", fmt.Sprintf("%d for %d", in.Runs, in.Wickets))
		}
	case "cricket.batter_in":
		if p, err := decode[CricketBatterIn](e); err == nil && !p.TimedOut {
			return v.say(e.ID, "batter", arrivals, "{X}", name(p.Batter))
		}
	case "cricket.bowler_change":
		if p, err := decode[CricketBowlerChange](e); err == nil {
			return v.say(e.ID, "bowler", spells, "{X}", name(p.Bowler))
		}
	case "cricket.retire":
		if p, err := decode[CricketRetire](e); err == nil && p.Hurt {
			return name(p.Batter) + " is hurt and has to leave the field"
		}
	case "cricket.substitution":
		if p, err := decode[CricketSwap](e); err == nil && p.Injury {
			return name(p.Off) + " is hurt. " + name(p.On) + " comes on"
		}
	case "cricket.miss":
		if p, err := decode[CricketMiss](e); err == nil && len(dropsBy[p.Kind]) > 0 {
			by := ""
			if p.Fielder != "" {
				by = " by " + name(p.Fielder)
			}
			return v.say(e.ID, p.Kind, dropsBy[p.Kind], "{by}", by, "{B}", first(name(p.Batter)))
		}
	case "cricket.revised_target":
		if p, err := decode[CricketTarget](e); err == nil {
			return fmt.Sprintf("New target: %d from %s", p.Target, plural(p.Overs, "over"))
		}
	}
	return cricket{}.Describe(s, e)
}

func cricketMoment(e Event) (kind, stamp string) {
	switch e.Type {
	case "cricket.ball":
		b, err := decode[CricketBall](e)
		if err != nil {
			return "", ""
		}
		ran := b.BatRuns + b.Byes + b.LegByes
		mark := markFor(e.ID, b, ran, ran, !b.Wide && !b.NoBall)
		return mark.Kind, stampOf(mark.Kind)
	case "cricket.miss":
		if p, err := decode[CricketMiss](e); err == nil && p.Kind == "catch" {
			return "miss", "DROP"
		}
		return "miss", ""
	case "cricket.retire":
		if p, err := decode[CricketRetire](e); err == nil && p.Hurt {
			return "injury", "INJ"
		}
		return "batter", ""
	case "cricket.substitution":
		if p, err := decode[CricketSwap](e); err == nil && p.Injury {
			return "injury", "INJ"
		}
		return "swap", "SUB"
	case "cricket.penalty_runs":
		if p, err := decode[CricketPenalty](e); err == nil {
			return "note", fmt.Sprintf("+%d", p.Runs)
		}
	case "cricket.revised_target":
		if p, err := decode[CricketTarget](e); err == nil {
			return "note", fmt.Sprint(p.Target)
		}
	case "cricket.batter_in":
		return "batter", ""
	case "cricket.bowler_change":
		return "bowler", ""
	case "cricket.innings_start", "cricket.super_over_start", "cricket.toss":
		return "start", ""
	case "cricket.innings_end":
		return "end", "END"
	}
	return "", ""
}

func stampOf(kind string) string {
	return map[string]string{"four": "4", "six": "6", "wicket": "W"}[kind]
}

type talker struct {
	voice   voice
	hits    int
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
		*t = talker{voice: t.voice, taken: map[string]int{}, at: n, over: -1}
	}
	if over := in.Balls / before.Rules.BallsPerOver; over != t.over {
		t.over, t.runs, t.wickets = over, in.Runs, in.Wickets
	}
	ran := b.BatRuns + b.Byes + b.LegByes
	mark := markFor(id, b, next.Runs-in.Runs, ran, legal)
	call := Call{
		EventID: id, Innings: n, Over: in.Balls / before.Rules.BallsPerOver, Kind: mark.Kind, Mark: mark.Text,
		Ball: ballNumber(in.Balls, before.Rules.BallsPerOver),
		Head: name(b.Bowler) + " to " + name(b.Striker),
		Text: t.voice.ball(id, b, before), Stamp: stampOf(mark.Kind),
	}
	if was, now := in.batter(b.Striker).Runs/50, next.batter(b.Striker).Runs/50; now > was && b.Wicket == nil {
		call.Stamp = fmt.Sprint(now * 50)
	}
	call.Extra = strings.Join(t.asides(before, in, next, id, b), " ")
	if legal && next.Balls%before.Rules.BallsPerOver == 0 {
		call.End = t.close(before, next)
	}
	call.Aloud = aloud(call)
	return call
}

func aloud(call Call) string {
	parts := []string{call.Head + ".", call.Text}
	if call.Extra != "" {
		parts = append(parts, call.Extra)
	}
	if call.End != nil {
		parts = append(parts, "End of the over. "+strings.Replace(call.End.Score, "/", " for ", 1)+".")
	}
	return strings.Join(parts, " ")
}

func (v *voice) ball(id string, b CricketBall, s *CricketState) string {
	names := s.Lineups.name
	runs := b.BatRuns
	extra := b.Byes + b.LegByes
	side, shot, out := "", stroked(b), ""
	if b.Line > 0 {
		side = []string{"", " outside off", "", " down leg"}[b.Line]
	}
	if b.Wicket != nil {
		out = first(names(b.Wicket.Batter))
	}
	facts := []string{
		"{P}", pitchedAt(b), "{L}", side, "{B}", first(names(b.Striker)), "{W}", first(names(b.Bowler)), "{O}", out,
		"{S}", present(shot), "{D}", played[shot], "{G}", headed(b), "{C}", fallen(b, s),
	}
	say := func(about string, lines []string, more ...string) string {
		return sentence(v.say(id, about, lines, append(more, facts...)...))
	}
	var text string
	switch {
	case b.Wicket != nil:
		about, lines := departure(b)
		text = strings.TrimSuffix(say(about, lines), ".") + "!"
		if b.Length > 0 {
			text = pitchedAt(b) + ". " + text
		}
		if b.Wide {
			text = "Off a wide. " + text
		}
	case b.Wide:
		text = say("wide", wides)
		if extra > 0 {
			text += fmt.Sprintf(" They run %d as well.", extra)
		}
	case b.Byes > 0:
		text = say("byes", byes, "{N}", plural(b.Byes, "bye"))
	case b.LegByes > 0:
		text = say("leg_byes", legByes, "{N}", plural(b.LegByes, "leg bye"))
	case runs == 0:
		text = say(fmt.Sprint("dot", b.Length), dots[b.Length])
	case b.Boundary:
		lines, about := fours, "four"
		if runs == 6 {
			lines, about = sixes, "six"
		}
		lead := ""
		if b.Length > 0 {
			lead = say(fmt.Sprint("lead", b.Length), invited[b.Length]) + " "
			if lead != pitchedAt(b)+". " {
				about, lines = about+"plain", lines[:1]
			}
		}
		text = lead + say(about, lines)
	default:
		lines := map[int][]string{1: singles, 2: twos, 3: threes}[runs]
		if lines == nil {
			lines = others
		}
		text = say(fmt.Sprint("run", min(runs, 4)), lines, "{N}", counted(runs))
		if b.Length > 0 {
			text = pitchedAt(b) + ". " + text
		}
	}
	if b.NoBall {
		return "No-ball! " + text
	}
	return text
}

func departure(b CricketBall) (string, []string) {
	switch b.Wicket.Kind {
	case "bowled":
		return "bowled", bowleds
	case "lbw":
		return "lbw", lbws
	case "caught":
		if b.Wicket.Fielder != "" && b.Wicket.Fielder == b.Bowler {
			return "returned", returned
		}
		return "caught", caughts
	case "stumped":
		return "stumped", stumpeds
	case "run_out":
		return "run_out", runOuts
	case "hit_wicket":
		return "hit_wicket", hitWickets
	}
	return "out", otherOuts
}

func present(shot string) string {
	if strings.HasSuffix(shot, "ch") {
		return shot + "es"
	}
	return shot + "s"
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
	link := " to "
	switch {
	case b.Boundary && b.BatRuns == 6:
		link = " over "
	case b.Boundary && (b.Zone == 4 || b.Zone == 5 || b.Zone == 8):
		link = " past "
	case b.Boundary:
		link = " through "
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
	if w == nil {
		return ""
	}
	who, helper := first(s.Lineups.name(w.Batter)), s.Lineups.name(w.Fielder)
	by := func(text string) string {
		if helper == "" {
			return text
		}
		return text + " by " + helper
	}
	switch w.Kind {
	case "caught":
		if b.Zone > 0 && b.Zone <= len(places) {
			return by(who + " is caught at " + places[b.Zone-1])
		}
		return by(who + " is caught")
	case "stumped":
		return by(who + " is stumped")
	case "run_out":
		return by(who + " is run out")
	}
	return who + " is out, " + strings.ReplaceAll(w.Kind, "_", " ")
}

func (t *talker) asides(s *CricketState, in, next *CricketInnings, id string, b CricketBall) []string {
	var out []string
	name, team := s.Lineups.name, s.Lineups[in.Batting].Name
	add := func(about string, lines []string, facts ...string) {
		out = append(out, t.voice.say(id, about, lines, facts...))
	}
	if w := b.Wicket; w != nil {
		gone := next.batter(w.Batter)
		facts := []string{"{O}", first(name(w.Batter)), "{R}", fmt.Sprint(gone.Runs), "{b}", plural(gone.Balls, "ball")}
		switch {
		case b.BatRuns+b.Byes+b.LegByes > 0:
			out = append(out, plural(b.BatRuns+b.Byes+b.LegByes, "run")+" completed first.")
			add("farewell", farewells, facts...)
		case gone.Runs == 0:
			add("duck", ducks, facts...)
		case gone.Runs >= bigScore:
			add("big", bigFarewells, facts...)
		default:
			add("farewell", farewells, facts...)
		}
	}
	if was, now := in.batter(b.Striker), next.batter(b.Striker); was.Runs/50 < now.Runs/50 {
		add("fifty", fifties, "{R}", fmt.Sprint(now.Runs/50*50), "{O}", first(name(b.Striker)), "{b}", plural(now.Balls, "ball"))
	}
	if in.Runs/50 < next.Runs/50 {
		add("team", teamFifties, "{R}", fmt.Sprint(next.Runs/50*50), "{T}", team)
	}
	took := b.Wicket != nil && slices.Contains(bowlerWickets, b.Wicket.Kind)
	if took {
		t.taken[b.Bowler]++
		if t.taken[b.Bowler] == 3 {
			add("hat_trick", hatTricks, "{O}", first(name(b.Bowler)))
		} else if n := next.bowler(b.Bowler).Wickets; n >= bowlerHaul {
			add("haul", hauls, "{N}", fmt.Sprint(n), "{O}", first(name(b.Bowler)))
		}
	} else if !b.Wide || b.Wicket != nil {
		t.taken[b.Bowler] = 0
	}
	if next.Runs == in.Runs && b.Wicket == nil {
		if t.dots++; t.dots == dotRun {
			add("quiet", quiets)
		}
	} else {
		t.dots = 0
	}
	if b.Boundary && b.Wicket == nil {
		if t.hits++; t.hits > 1 {
			add("streak", streaks, "{N}", counted(t.hits))
		}
	} else {
		t.hits = 0
	}
	left := next.Overs*s.Rules.BallsPerOver - next.Balls
	switch need := next.Target - next.Runs; {
	case next.Target > 0 && need <= 0:
		add("win", wins, "{T}", team)
	case next.Target > 0 && !next.Closed && left <= chaseTalk && left > 0:
		about, lines := "close", closeChases
		if need <= left/2 {
			about, lines = "easy", easyChases
		} else if need > left*3 {
			about, lines = "steep", steepChases
		}
		add(about, lines, "{N}", fmt.Sprint(need), "{b}", plural(left, "ball"))
	}
	for i, line := range out {
		out[i] = strings.ToUpper(line[:1]) + line[1:]
	}
	return out
}

func (t *talker) close(s *CricketState, in *CricketInnings) *OverEnd {
	return &OverEnd{
		Runs: in.Runs - t.runs, Wickets: in.Wickets - t.wickets,
		Score: fmt.Sprintf("%s %d/%d", s.Lineups[in.Batting].Name, in.Runs, in.Wickets),
	}
}

func first(name string) string {
	word, _, _ := strings.Cut(name, " ")
	if word == "Player" {
		return name
	}
	return word
}

func sentence(text string) string {
	text = strings.ToUpper(text[:1]) + text[1:]
	if strings.HasSuffix(text, "!") {
		return text
	}
	return text + "."
}
