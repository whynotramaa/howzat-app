package demo

import (
	"encoding/json"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/api"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
)

type squadRole struct {
	role  string
	count int
}

type group struct {
	name     string
	from, to int
	days     []int
	start    string
	end      string
}

type story struct {
	name     string
	crest    raw.JSON
	roles    []squadRole
	rules    json.RawMessage
	cup      json.RawMessage
	cupSize  int
	minutes  int
	rivals   []string
	cupSides []string
	remarks  []string
	waiting  []string
	drills   []drill
	goals    []aim
	play     func(*game) error
}

type drill struct {
	title   string
	minutes int
	skill   string
}

type aim struct {
	title  string
	key    string
	target float64
}

var groups = []group{
	{"Under 12", 10, 11, []int{1, 3}, "16:00", "17:15"},
	{"Under 14", 12, 13, []int{2, 4}, "16:00", "17:30"},
	{"Under 16", 14, 15, []int{1, 3}, "17:30", "19:00"},
	{"Seniors", 18, 24, []int{2, 4}, "18:00", "19:30"},
}

var stories = map[engine.SportID]story{
	engine.Cricket: {
		name:     "Maidan Cricket Academy",
		crest:    raw.Of(api.Crest{Shape: "shield", Pattern: "chevron", Motif: "stumps", A: "#17418F", B: "#0E2C66", C: "#F6E7C1"}),
		roles:    []squadRole{{"batter", 5}, {"keeper", 2}, {"all_rounder", 4}, {"bowler", 4}},
		rules:    json.RawMessage(`{"overs":12}`),
		cup:      json.RawMessage(`{"overs":6,"players":8,"max_overs_per_bowler":2}`),
		cupSize:  8,
		minutes:  60,
		rivals:   []string{"Lakeside", "Hilltop", "Old Town", "Riverbank", "Northfield", "Harbour"},
		cupSides: []string{"Falcons", "Royals", "Strikers", "Titans", "Comets", "Wolves"},
		remarks: []string{
			"Good footwork today, right to the pitch of the ball", "Footwork is improving, getting to the pitch of the ball", "Head falling over when playing off the pads", "Playing across the line too early, needs to work on shot selection",
			"Excellent length from the first over", "Bowling too short, needs to pitch it up", "Yorkers are improving, landing three out of six", "Dropped catches in the deep, needs to work on catching",
			"Great ground fielding, attacking the ball well", "Running between wickets needs work, slow to call", "Good timing on the drives", "Backlift is much better this week",
		},
		waiting: []string{
			"Good balance at the crease but the feet are late",
			"Overstepping again, needs to fix the run up",
			"Lovely flight on the off spin",
			"Throwing from the deep is improving",
			"Needs to work on playing the short ball",
		},
		drills: []drill{
			{"Warm-up and throwing pairs", 10, "throwing"},
			{"Front foot drives off a tee", 15, "footwork"},
			{"Target bowling at one stump", 20, "line"},
			{"High catches", 10, "catching"},
			{"Match scenario: 20 off 12", 20, "running"},
		},
		goals: []aim{{"Score 250 runs this season", "runs", 250}, {"Take 15 wickets this season", "wickets", 15}, {"Hold 6 catches", "catches", 6}},
		play:  playCricket,
	},
	engine.Football: {
		name:     "Harbour Football Academy",
		crest:    raw.Of(api.Crest{Shape: "round", Pattern: "half", Motif: "ball", A: "#7C1730", B: "#560D20", C: "#F2C96B"}),
		roles:    []squadRole{{"goalkeeper", 2}, {"defender", 5}, {"midfielder", 5}, {"forward", 3}},
		rules:    json.RawMessage(`{"half_minutes":30}`),
		cup:      json.RawMessage(`{"players":7,"half_minutes":15,"rolling":true,"max_subs":0,"extra_half_minutes":5}`),
		cupSize:  7,
		minutes:  45,
		rivals:   []string{"Lakeside", "Hilltop", "Old Town", "Riverbank", "Northfield", "Eastgate"},
		cupSides: []string{"Falcons", "Royals", "Strikers", "Titans", "Comets", "Wolves"},
		remarks: []string{
			"Great passing out from the back today", "First touch is improving under pressure", "Needs to work on finishing in the box", "Good positioning, always goal side",
			"Weak foot needs work, avoids using it", "Dribbling is much better this week", "Losing the man at set pieces, needs to work on marking", "Excellent crossing from the right",
			"Tackling is improving, staying on the feet", "Needs to work on fitness, tired after an hour", "Good communication with the back line", "Shooting needs work, leaning back",
		},
		waiting: []string{
			"Good movement off the ball but the first touch let it down",
			"Passing needs work under pressure",
			"Great shot stopping today",
			"Heading is improving",
			"Needs to work on positioning at corners",
		},
		drills: []drill{
			{"Rondo, five against two", 10, "passing"},
			{"First touch in pairs", 15, "first_touch"},
			{"Finishing from cut-backs", 20, "shooting"},
			{"Small-sided game", 25, ""},
		},
		goals: []aim{{"Score 8 goals this season", "goals", 8}, {"Make 6 assists", "assists", 6}, {"Play 400 minutes", "minutes", 400}},
		play:  playFootball,
	},
}

func sideCrest(i int) raw.JSON {
	looks := []api.Crest{
		{Shape: "round", Pattern: "chevron", Motif: "star", A: "#17418F", B: "#0E2C66", C: "#F6E7C1"},
		{Shape: "crown", Pattern: "plain", Motif: "crown", A: "#7C1730", B: "#560D20", C: "#F2C96B"},
		{Shape: "shield", Pattern: "stripes", Motif: "bolt", A: "#D9480F", B: "#A83407", C: "#FFF1DC"},
		{Shape: "hex", Pattern: "half", Motif: "flame", A: "#4B2482", B: "#33165C", C: "#E3D2FF"},
		{Shape: "diamond", Pattern: "sash", Motif: "wings", A: "#0C5C4C", B: "#073F34", C: "#F6E7C1"},
		{Shape: "badge", Pattern: "plain", Motif: "peaks", A: "#14212B", B: "#0A1218", C: "#16CE6E"},
	}
	return raw.Of(looks[i%len(looks)])
}
