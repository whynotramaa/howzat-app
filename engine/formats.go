package engine

import "encoding/json"

type Format struct {
	Name  string          `json:"name"`
	Rules json.RawMessage `json:"rules" tstype:"{ [key: string]: number | boolean }"`
}

func Formats(sport SportID) []Format {
	switch sport {
	case Cricket:
		short, long := CricketDefaults(), CricketDefaults()
		short.Overs, long.Overs = 10, 50
		return formats(named{"20 overs", CricketDefaults()}, named{"10 overs", short}, named{"50 overs", long})
	case Football:
		return formats(named{"11 a side", FootballDefaults()}, named{"9 a side", smallSided(9, 30)}, named{"7 a side", smallSided(7, 25)}, named{"5 a side", smallSided(5, 20)})
	case Basketball:
		school := BasketballDefaults()
		school.QuarterMinutes = 8
		return formats(named{"10-minute quarters", BasketballDefaults()}, named{"8-minute quarters", school})
	case Volleyball:
		long := VolleyballDefaults()
		long.PairedSubs = true
		short := long
		short.Sets = 3
		return formats(named{"Best of 5", long}, named{"Best of 3", short})
	}
	return nil
}

type named struct {
	name  string
	rules any
}

func formats(all ...named) []Format {
	out := make([]Format, len(all))
	for i, f := range all {
		rules, _ := json.Marshal(f.rules)
		out[i] = Format{Name: f.name, Rules: rules}
	}
	return out
}
