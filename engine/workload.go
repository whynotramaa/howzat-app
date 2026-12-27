package engine

import (
	"fmt"
	"time"
)

const (
	loadWeeks = 12
	usualDays = 28
	sharpRise = 1.5
	riseBalls = 30
	settleIn  = 21
)

type LoadDay struct {
	Day   string `json:"day"`
	Match int    `json:"match"`
	Nets  int    `json:"nets"`
}

type LoadStatus string

const (
	LoadNone     LoadStatus = "none"
	LoadBuilding LoadStatus = "building"
	LoadSteady   LoadStatus = "steady"
	LoadLight    LoadStatus = "light"
	LoadRise     LoadStatus = "rise"
)

type Workload struct {
	Days   []LoadDay  `json:"days"`
	Week   int        `json:"week"`
	Usual  int        `json:"usual"`
	Peak   int        `json:"peak"`
	InARow int        `json:"in_a_row"`
	Status LoadStatus `json:"status"`
	Lead   string     `json:"lead"`
}

func WorkloadOf(bowled []LoadDay, today string) (Workload, error) {
	end, err := time.Parse(time.DateOnly, today)
	if err != nil {
		return Workload{}, err
	}
	on := map[string]LoadDay{}
	first := today
	for _, b := range bowled {
		d := on[b.Day]
		d.Match += b.Match
		d.Nets += b.Nets
		on[b.Day] = d
		first = min(first, b.Day)
	}
	out := Workload{Days: make([]LoadDay, 0, loadWeeks*7)}
	start := end.AddDate(0, 0, -(loadWeeks-1)*7-(int(end.Weekday())+6)%7)
	before, run := 0, 0
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		d := on[day.Format(time.DateOnly)]
		d.Day = day.Format(time.DateOnly)
		total := d.Match + d.Nets
		out.Days = append(out.Days, d)
		out.Peak = max(out.Peak, total)
		ago := int(end.Sub(day).Hours() / 24)
		if ago < 7 {
			out.Week += total
		} else if ago < 7+usualDays {
			before += total
		}
		if total > 0 {
			run++
		} else if ago > 0 {
			run = 0
		}
	}
	out.InARow = run
	began, _ := time.Parse(time.DateOnly, first)
	known := int(end.Sub(began).Hours()/24) - 7
	out.Usual = before * 7 / usualDays
	if known > 0 && known < usualDays {
		out.Usual = before * 7 / max(known, 7)
	}
	out.judge(known)
	return out, nil
}

func (w *Workload) judge(known int) {
	switch {
	case w.Peak == 0:
		w.Status, w.Lead = LoadNone, "No balls bowled in the last 12 weeks"
	case known < settleIn:
		w.Status, w.Lead = LoadBuilding, fmt.Sprintf("%s this week. A usual week needs 4 weeks of bowling", plural(w.Week, "ball"))
	case w.Week-w.Usual >= riseBalls && float64(w.Week) >= sharpRise*float64(w.Usual):
		w.Status, w.Lead = LoadRise, fmt.Sprintf("%d balls this week, usually %d. A sharp rise", w.Week, w.Usual)
	case w.Usual > 0 && w.Week*2 < w.Usual:
		w.Status, w.Lead = LoadLight, fmt.Sprintf("Light week: %d balls, usually %d", w.Week, w.Usual)
	default:
		w.Status, w.Lead = LoadSteady, fmt.Sprintf("Steady: %d balls this week, usually %d", w.Week, w.Usual)
	}
}
