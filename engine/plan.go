package engine

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

const (
	planBalls  = 18
	planPull   = 30
	planZone   = 24
	planCatch  = 3
	planSlow   = 0.35
	planEach   = 3
	planRivals = 6
)

type PlanNote struct {
	Key    string   `json:"key"`
	Title  string   `json:"title"`
	Text   string   `json:"text"`
	People []string `json:"people"`
	Zone   int      `json:"zone"`
}

type Plan struct {
	Batting []PlanNote `json:"batting"`
	Bowling []PlanNote `json:"bowling"`
	Field   []PlanNote `json:"field"`
	Rivals  []PlanNote `json:"rivals"`
}

type Planner struct {
	Own, Rivals []Player
	Games       [][]Delivery
	Counts      map[string]map[string]int
	Loads       map[string]Workload
	Par         Par
}

type phaseLine struct {
	id                         string
	balls, runs, outs, wickets int
	value                      float64
}

func (l phaseLine) score() float64 { return l.value / float64(l.balls+planPull) }

func (p Planner) Plan() Plan {
	return Plan{Batting: p.batting(), Bowling: p.bowling(), Field: p.field(), Rivals: p.rivals()}
}

func (p Planner) name(id string) string {
	for _, side := range [][]Player{p.Own, p.Rivals} {
		if i := slices.IndexFunc(side, func(x Player) bool { return x.ID == id }); i >= 0 {
			return side[i].Name
		}
	}
	return "Unknown"
}

func has(side []Player, id string) bool {
	return slices.ContainsFunc(side, func(x Player) bool { return x.ID == id })
}

func (p Planner) tired(id string) bool { return p.Loads[id].Status == LoadRise }

func (p Planner) best(stage int, bowling bool, taken string) (phaseLine, bool) {
	lines := map[string]*phaseLine{}
	for _, x := range p.Own {
		if x.ID != taken && !(bowling && p.tired(x.ID)) {
			lines[x.ID] = &phaseLine{id: x.ID}
		}
	}
	for _, balls := range p.Games {
		for _, d := range balls {
			if d.Stage != stage {
				continue
			}
			if l := lines[d.Bowler]; bowling && l != nil {
				if d.Legal {
					l.balls++
				}
				l.runs += d.Conceded
				l.value += p.Par.held(d)
				if d.BowlerWicket() {
					l.wickets++
				}
			}
			if l := lines[d.Batter]; !bowling && l != nil && !d.Wide {
				l.balls++
				l.runs += d.Runs
				l.value += p.Par.over(d)
				if d.BatterOut() {
					l.outs++
				}
			}
		}
	}
	var able []phaseLine
	for _, l := range lines {
		if l.balls >= planBalls && l.value > 0 {
			able = append(able, *l)
		}
	}
	if len(able) == 0 {
		return phaseLine{}, false
	}
	return slices.MaxFunc(able, func(a, b phaseLine) int {
		return cmp.Or(cmp.Compare(a.score(), b.score()), cmp.Compare(b.id, a.id))
	}), true
}

func (p Planner) batting() []PlanNote {
	notes := []PlanNote{}
	if pair, who, ok := p.bestPair(); ok {
		notes = append(notes, PlanNote{Key: "pair", Title: fmt.Sprintf("Put %s and %s together", p.name(who), p.name(pair.Partner)), Text: fmt.Sprintf("%s: %.0f a stand", pair.Text, pair.Average), People: []string{who, pair.Partner}})
	}
	if l, ok := p.best(2, false, ""); ok {
		notes = append(notes, PlanNote{Key: "finish", Title: fmt.Sprintf("Save %s for the closing overs", p.name(l.id)), Text: fmt.Sprintf("%d off %d there, %s", l.runs, l.balls, outs(l.outs)), People: []string{l.id}})
	}
	return append(notes, p.duels(false)...)
}

func outs(n int) string {
	if n == 0 {
		return "never out"
	}
	return "out " + times(n)
}

func (p Planner) bestPair() (Pair, string, bool) {
	var best Pair
	who := ""
	for _, x := range p.Own {
		for _, pair := range Pairs(p.Games, x.ID) {
			if pair.Enough && has(p.Own, pair.Partner) && (pair.Average > best.Average || pair.Average == best.Average && x.ID < who) {
				best, who = pair, x.ID
			}
		}
	}
	return best, who, who != ""
}

func (p Planner) duels(bowling bool) []PlanNote {
	type found struct {
		Duel
		me string
	}
	var rows []found
	for _, x := range p.Own {
		for _, d := range Duels(p.Games, x.ID, bowling, p.Par) {
			if has(p.Rivals, d.Rival) && !(bowling && p.tired(x.ID)) && (d.Verdict == Ahead || d.Verdict == Behind && !bowling) {
				rows = append(rows, found{d, x.ID})
			}
		}
	}
	slices.SortFunc(rows, func(a, b found) int { return cmp.Or(b.Balls-a.Balls, cmp.Compare(a.me, b.me)) })
	notes := []PlanNote{}
	for _, d := range rows[:min(len(rows), planEach)] {
		title := fmt.Sprintf("%s can take on %s", p.name(d.me), p.name(d.Rival))
		switch {
		case bowling:
			title = fmt.Sprintf("Bowl %s at %s", p.name(d.me), p.name(d.Rival))
		case d.Verdict == Behind:
			title = fmt.Sprintf("Keep %s away from %s", p.name(d.me), p.name(d.Rival))
		}
		notes = append(notes, PlanNote{Key: "duel", Title: title, Text: d.Text, People: []string{d.me, d.Rival}})
	}
	return notes
}

func (p Planner) bowling() []PlanNote {
	notes, starter := []PlanNote{}, ""
	for _, slot := range []struct {
		stage      int
		key, title string
	}{{0, "new_ball", "Start with %s"}, {2, "closing", "Keep %s for the closing overs"}} {
		if l, ok := p.best(slot.stage, true, starter); ok {
			starter = l.id
			notes = append(notes, PlanNote{Key: slot.key, Title: fmt.Sprintf(slot.title, p.name(l.id)), Text: fmt.Sprintf("%s for %d off %d balls there", plural(l.wickets, "wicket"), l.runs, l.balls), People: []string{l.id}})
		}
	}
	notes = append(notes, p.duels(true)...)
	for _, x := range p.Own {
		if p.tired(x.ID) {
			notes = append(notes, PlanNote{Key: "load", Title: "Go easy on " + x.Name, Text: p.Loads[x.ID].Lead, People: []string{x.ID}})
		}
	}
	return notes
}

func (p Planner) field() []PlanNote {
	var able []Player
	rate := func(x Player) float64 {
		held, all := chances(p.Counts[x.ID])
		return toward(held, all, 0.7, planCatch)
	}
	for _, x := range p.Own {
		if _, all := chances(p.Counts[x.ID]); all >= planCatch && !x.Keeper {
			able = append(able, x)
		}
	}
	slices.SortStableFunc(able, func(a, b Player) int { return cmp.Compare(rate(b), rate(a)) })
	notes := []PlanNote{}
	for _, x := range able[:min(len(able), 2)] {
		held, all := chances(p.Counts[x.ID])
		notes = append(notes, PlanNote{Key: "hands", Title: "Put " + x.Name + " where the ball goes most", Text: fmt.Sprintf("Took %d of %d chances", held, all), People: []string{x.ID}})
	}
	return notes
}

func (p Planner) rivals() []PlanNote {
	notes := []PlanNote{}
	for _, x := range p.Rivals {
		if note, ok := p.rival(x); ok {
			notes = append(notes, note)
		}
	}
	return notes[:min(len(notes), planRivals)]
}

func (p Planner) rival(x Player) (PlanNote, bool) {
	zones, total := [8]int{}, 0
	first, later := sample{}, sample{}
	for _, balls := range p.Games {
		for _, d := range balls {
			if d.Batter != x.ID || d.Wide {
				continue
			}
			if settled(d.Faced) == 0 {
				first.add(float64(d.Runs))
			} else {
				later.add(float64(d.Runs))
			}
			if d.Zone > 0 && d.Zone <= len(zones) {
				zones[d.Zone-1] += d.Runs
				total += d.Runs
			}
		}
	}
	var text []string
	note := PlanNote{Key: "rival", Title: x.Name, People: []string{x.ID}}
	if total >= planZone {
		best := 0
		for i, runs := range zones {
			if runs > zones[best] {
				best = i
			}
		}
		if zones[best]*3 >= total {
			note.Zone = best + 1
			note.Title = fmt.Sprintf("Guard %s to %s", strings.ToLower(CricketZones[best]), x.Name)
			text = append(text, fmt.Sprintf("%d of %d runs go there", zones[best], total))
		}
	}
	if first.n >= planBalls && later.n >= planBalls && later.mean()-first.mean() >= planSlow {
		text = append(text, fmt.Sprintf("Starts slowly: %.0f a 100 balls in the first 10", first.mean()*100))
	}
	note.Text = strings.Join(text, ". ")
	return note, len(text) > 0
}
