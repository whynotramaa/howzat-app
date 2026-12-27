package demo

import (
	"slices"
	"strings"
	"time"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/league"
	"github.com/whynotramaa/howzat-app/server/internal/matches"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/tournaments"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	side     = 11
	slump    = 5
	restMins = 30
)

var kickOffs = []string{"07:30", "07:30", "11:00", "11:00"}

func (g *garden) lastSunday() time.Time {
	return g.today.AddDate(0, 0, -(int(g.today.Weekday())+6)%7-1)
}

func (g *garden) season() error {
	sunday := g.lastSunday()
	var played []string
	for week := seasonWeeks; week >= 1; week-- {
		if week == cupWeek {
			continue
		}
		for i, b := range g.batches {
			m, err := g.fixture(b, week+i, g.clock(sunday.AddDate(0, 0, -7*(week-1)), kickOffs[i]))
			if err != nil {
				return err
			}
			if err := g.play(m, g.talents(week)); err != nil {
				return err
			}
			played = append(played, m.ID)
		}
	}
	for i, b := range g.batches {
		if _, err := g.fixture(b, i, g.clock(sunday.AddDate(0, 0, 14), kickOffs[i])); err != nil {
			return err
		}
	}
	return g.stats.Rebuild(g, g.q, played...)
}

func (g *garden) talents(weeksAgo int) map[string]float64 {
	out := map[string]float64{}
	for i, b := range g.batches {
		for j, p := range b.students {
			out[p.id] = p.talent
			if i == 2 && j == fading && weeksAgo <= slump+1 {
				out[p.id] = 0
			}
		}
	}
	return out
}

func (g *garden) fixture(b batch, turn int, at time.Time) (db.Match, error) {
	rival := g.story.rivals[turn%len(g.story.rivals)] + " " + b.name
	in := matches.Input{
		AcademyID: g.academy.ID, BatchID: b.id, GroundID: g.oval, Kind: matches.Official, Sport: g.academy.Sport, Rules: g.story.rules, StartsAt: store.Stamp(at),
		Teams: [2]matches.TeamInput{
			{Name: strings.Fields(g.academy.Name)[0] + " " + b.name, Crest: g.story.crest, Players: g.lineup(b.students, true)},
			{Name: rival, Crest: sideCrest(turn), Players: g.lineup(g.guests(), false)},
		},
	}
	in.Title = in.Teams[0].Name + " v " + in.Teams[1].Name
	return matches.Create(g, g.q, in, "", b.coach, at.AddDate(0, 0, -7))
}

func (g *garden) guests() []student {
	var out []student
	names := register{g.rng, map[string]bool{}}
	for _, r := range g.story.roles {
		for range r.count {
			out = append(out, student{name: names.name(), role: r.role})
		}
	}
	return out
}

func (g *garden) lineup(from []student, own bool) []matches.PlayerInput {
	keeper := slices.IndexFunc(from, func(p student) bool { return keeps(p.role) })
	if g.rng.IntN(4) == 0 {
		keeper++
	}
	order := g.rng.Perm(len(from))
	starting := map[int]bool{keeper: true, fading: true}
	for _, i := range order {
		if len(starting) < side && !keeps(from[i].role) {
			starting[i] = true
		}
	}
	var first, bench []matches.PlayerInput
	for i, p := range from {
		in := matches.PlayerInput{Name: p.name, Role: p.role, Starting: starting[i], Keeper: i == keeper}
		if own {
			in.PersonID = p.id
		}
		if in.Starting {
			first = append(first, in)
		} else {
			bench = append(bench, in)
		}
	}
	return append(first, bench...)
}

func keeps(role string) bool { return role == "keeper" || role == "goalkeeper" }

func (g *garden) play(m db.Match, talents map[string]float64) error {
	setup, err := matches.SetupOf(g, g.q, m, func(p db.ListMatchPlayersRow) string { return p.Name })
	if err != nil {
		return err
	}
	log, err := engine.NewMatch(setup)
	if err != nil {
		return err
	}
	at, err := store.ParseStamp(m.StartsAt)
	if err != nil {
		return err
	}
	players, err := g.q.ListMatchPlayers(g, m.ID)
	if err != nil {
		return err
	}
	inMatch := map[string]float64{}
	for _, p := range players {
		if p.PersonID != nil {
			inMatch[p.ID] = talents[*p.PersonID]
		}
	}
	live := &game{Match: log, rng: g.rng, at: at, id: m.ID, setup: setup, talents: inMatch}
	if err := g.story.play(live); err != nil {
		return err
	}
	return matches.Record(g, g.q, m, log, m.CreatedBy)
}

func (g *garden) deal(sides int) []tournaments.Side {
	out := make([]tournaments.Side, sides)
	for i := range out {
		out[i].Name = g.story.cupSides[i]
		out[i].Crest = sideCrest(i)
	}
	turn := 0
	for _, r := range g.story.roles {
		for _, b := range g.batches {
			for _, p := range b.students {
				if p.role == r.role {
					out[turn%sides].People = append(out[turn%sides].People, p.id)
					turn++
				}
			}
		}
	}
	return out
}

func (g *garden) cups() error {
	saturday := g.lastSunday().AddDate(0, 0, -7*(cupWeek-1)-1)
	sport := engine.SportID(g.academy.Sport)
	c := &web.Context{
		Context: g,
		Academy: g.academy,
		Viewer:  web.Viewer{PersonID: g.academy.CreatedBy},
		Roles:   web.Roles{Head: true, RunsTournaments: true},
		Now:     g.Now(),
	}
	in := tournaments.Input{
		Name: "Autumn Cup", Format: "groups", TeamCount: 6, SquadSize: 10,
		Settings: tournaments.Settings{
			Rules:        g.story.cup,
			Groups:       2,
			Advance:      2,
			Points:       league.DefaultPoints(sport),
			Tiebreakers:  league.DefaultTiebreakers(sport),
			MatchMinutes: g.story.minutes,
			RestMinutes:  restMins,
			Grounds:      []string{g.oval},
			Method:       "balance",
		},
	}
	in.StartsOn, in.EndsOn = saturday.Format(time.DateOnly), saturday.AddDate(0, 0, 1).Format(time.DateOnly)
	finished, err := g.tournaments.Stage(c, g.q, in, g.deal(in.TeamCount))
	if err != nil {
		return err
	}
	if err := g.playCup(finished); err != nil {
		return err
	}
	next := g.today.AddDate(0, 0, 6-int(g.today.Weekday()))
	if !next.After(g.today) {
		next = next.AddDate(0, 0, 7)
	}
	in.Name, in.Format, in.TeamCount, in.SquadSize, in.Settings.Groups, in.Settings.Advance = "Winter Cup", league.League, 4, 15, 0, 0
	in.StartsOn, in.EndsOn = next.Format(time.DateOnly), next.AddDate(0, 0, 1).Format(time.DateOnly)
	_, err = g.tournaments.Stage(c, g.q, in, g.deal(in.TeamCount))
	return err
}

func (g *garden) playCup(id string) error {
	talents := g.talents(cupWeek)
	for {
		fixtures, err := g.q.ListFixtures(g, id)
		if err != nil {
			return err
		}
		slices.SortStableFunc(fixtures, func(a, b db.ListFixturesRow) int { return strings.Compare(a.StartsAt, b.StartsAt) })
		var played []string
		for _, f := range fixtures {
			if f.MatchID == "" || f.Outcome != "" {
				continue
			}
			m, err := g.q.GetMatch(g, f.MatchID)
			if err != nil {
				return err
			}
			if err := g.play(m, talents); err != nil {
				return err
			}
			played = append(played, m.ID)
		}
		if len(played) == 0 {
			return nil
		}
		if err := g.stats.Rebuild(g, g.q, played...); err != nil {
			return err
		}
	}
}
