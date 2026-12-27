package analysis

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/whynotramaa/howzat-app/engine"
	"github.com/whynotramaa/howzat-app/server/internal/access"
	"github.com/whynotramaa/howzat-app/server/internal/people"
	"github.com/whynotramaa/howzat-app/server/internal/store"
	"github.com/whynotramaa/howzat-app/server/internal/store/db"
	"github.com/whynotramaa/howzat-app/server/internal/web"
)

const (
	pairsShown = 6
	calmShown  = 4
)

type Load struct {
	Who    `tstype:",extends"`
	Week   int               `json:"week"`
	Usual  int               `json:"usual"`
	Status engine.LoadStatus `json:"status"`
	Lead   string            `json:"lead"`
	Weeks  []int             `json:"weeks"`
}

type SquadPair struct {
	engine.Pair `tstype:",extends"`
	Person      string `json:"person"`
}

type Focus struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	People []Who  `json:"people"`
}

type Nerve struct {
	Who     `tstype:",extends"`
	Bowling bool               `json:"bowling"`
	Unit    string             `json:"unit"`
	Row     engine.PressureRow `json:"row"`
}

type Squad struct {
	Sport   string            `json:"sport"`
	Matches int               `json:"matches"`
	Next    []db.NextMatchRow `json:"next"`
	Loads   []Load            `json:"loads"`
	Pairs   []SquadPair       `json:"pairs"`
	Focus   []Focus           `json:"focus"`
	Nerves  []Nerve           `json:"nerves"`
	Squad   []Who             `json:"squad"`
}

func countsOf(body string) (map[string]int, error) {
	out := map[string]int{}
	return out, json.Unmarshal([]byte(body), &out)
}

func (s *Service) squad(c *web.Context) (any, error) {
	q := s.Store.Q()
	out := Squad{Sport: c.Academy.Sport, Next: []db.NextMatchRow{}, Loads: []Load{}, Pairs: []SquadPair{}, Focus: []Focus{}, Nerves: []Nerve{}, Squad: []Who{}}
	mine, err := access.Batches(c, q)
	if err != nil {
		return nil, err
	}
	batch := c.Query("batch")
	if batch != "" && !mine[batch] {
		return nil, web.Forbidden()
	}
	rows, err := q.SquadCounts(c, db.SquadCountsParams{Sport: c.Academy.Sport, AcademyID: c.Academy.ID})
	if err != nil {
		return nil, err
	}
	var all []peer
	ids, seen := []string{}, map[string]Who{}
	for _, r := range rows {
		p := peer{id: r.ID}
		p.age, p.known = people.Age(r.BirthDate, s.Now())
		if p.counts, err = countsOf(r.Counts); err != nil {
			return nil, err
		}
		if p.counts["matches"] > 0 {
			all = append(all, p)
		}
		if in := strings.Split(r.BatchIds, ","); batch != "" && !slices.Contains(in, batch) || !c.Roles.Head && !slices.ContainsFunc(in, func(id string) bool { return mine[id] }) {
			continue
		}
		who := Who{ID: r.ID, Name: r.Name, PersonID: r.ID}
		out.Squad = append(out.Squad, who)
		seen[r.ID] = who
		ids = append(ids, r.ID)
	}
	out.Focus = focusOf(engine.SportID(c.Academy.Sport), all, seen)
	if engine.SportID(c.Academy.Sport) != engine.Cricket {
		return out, nil
	}
	upcoming, err := q.NextMatch(c, db.NextMatchParams{AcademyID: &c.Academy.ID, Since: store.Stamp(c.Now)})
	if err != nil {
		return nil, err
	}
	for _, m := range upcoming {
		if len(out.Next) < 3 && (batch == "" && (c.Roles.Head || mine[m.BatchID]) || m.BatchID == batch && batch != "") {
			out.Next = append(out.Next, m)
		}
	}
	load, err := s.loads(c, q, c.Academy.ID, c.Academy.Timezone, ids)
	if err != nil {
		return nil, err
	}
	out.Loads = loadsOf(load, seen)
	b, err := ofAcademy(c, q, c.Academy.ID, batch, store.Stamp(c.Now), gamesRead)
	if err != nil {
		return nil, err
	}
	out.Matches = len(b.games)
	out.read(b, ids, seen)
	return out, nil
}

func focusOf(sport engine.SportID, all []peer, seen map[string]Who) []Focus {
	found := map[string]*Focus{}
	for _, p := range all {
		who, ok := seen[p.id]
		if !ok {
			continue
		}
		group, _ := peersOf(p, all)
		skills := engine.SkillsInGroup(sport, p.id, group, nil)
		if skills.Next == "" {
			continue
		}
		f, ok := found[skills.Next]
		if !ok {
			i := slices.IndexFunc(skills.Levels, func(l engine.SkillLevel) bool { return l.Key == skills.Next })
			f = &Focus{Key: skills.Next, Label: skills.Levels[i].Label}
			found[skills.Next] = f
		}
		f.People = append(f.People, who)
	}
	out := []Focus{}
	for _, f := range found {
		slices.SortFunc(f.People, func(a, b Who) int { return cmp.Compare(a.Name, b.Name) })
		out = append(out, *f)
	}
	slices.SortFunc(out, func(a, b Focus) int { return cmp.Or(len(b.People)-len(a.People), cmp.Compare(a.Label, b.Label)) })
	return out
}

func loadsOf(from loads, seen map[string]Who) []Load {
	out := []Load{}
	for id, w := range from.work {
		if w.Peak == 0 {
			continue
		}
		weeks := make([]int, 0, len(w.Days)/7+1)
		for i, d := range w.Days {
			if i%7 == 0 {
				weeks = append(weeks, 0)
			}
			weeks[len(weeks)-1] += d.Match + d.Nets
		}
		out = append(out, Load{Who: seen[id], Week: w.Week, Usual: w.Usual, Status: w.Status, Lead: w.Lead, Weeks: weeks})
	}
	urgent := func(l Load) int {
		if l.Status == engine.LoadRise {
			return 0
		}
		return 1
	}
	slices.SortFunc(out, func(a, b Load) int {
		return cmp.Or(urgent(a)-urgent(b), b.Week-a.Week, cmp.Compare(a.Name, b.Name))
	})
	return out
}

func (out *Squad) read(b book, ids []string, seen map[string]Who) {
	par := engine.ParOf(b.games)
	for _, id := range ids {
		for _, p := range engine.Pairs(b.games, id) {
			if _, ok := seen[p.Partner]; ok && p.Enough && id < p.Partner {
				out.Pairs = append(out.Pairs, SquadPair{p, id})
			}
		}
		for _, bowling := range []bool{false, true} {
			p := engine.PressureOf(b.games, id, bowling, par)
			if p.Rows[0].Verdict == engine.Ahead {
				out.Nerves = append(out.Nerves, Nerve{Who: seen[id], Bowling: bowling, Unit: p.Unit, Row: p.Rows[0]})
			}
		}
	}
	slices.SortFunc(out.Pairs, func(a, b SquadPair) int {
		return cmp.Or(cmp.Compare(b.Average, a.Average), b.Runs-a.Runs, cmp.Compare(a.Person, b.Person))
	})
	slices.SortFunc(out.Nerves, func(a, b Nerve) int { return cmp.Or(b.Row.Balls-a.Row.Balls, cmp.Compare(a.ID, b.ID)) })
	out.Pairs = out.Pairs[:min(len(out.Pairs), pairsShown)]
	out.Nerves = out.Nerves[:min(len(out.Nerves), calmShown)]
}
