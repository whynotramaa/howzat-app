package tags

import (
	"cmp"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/whynotramaa/howzat-app/engine"
)

const (
	NeedsWork = "needs_work"
	Improving = "improving"
	Good      = "good"

	mostCandidates = 3
	exactScore     = 60
	fuzzyScore     = 35
	directionScore = 40
	clearLead      = 25
	fuzzyFrom      = 5
	negationReach  = 3
	shortWord      = 4
)

//go:embed data/*.json
var data embed.FS

type Skill struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Area    string   `json:"area"`
	Phrases []Phrase `json:"phrases" tstype:"-"`
}

type Phrase struct {
	Text      string
	Direction string
}

func (p *Phrase) UnmarshalJSON(b []byte) error {
	if json.Unmarshal(b, &p.Text) == nil {
		return nil
	}
	var pair map[string]string
	if err := json.Unmarshal(b, &pair); err != nil {
		return err
	}
	for p.Text, p.Direction = range pair {
	}
	return nil
}

type book struct {
	Fixes  map[string]string `json:"fixes"`
	Ignore []string          `json:"ignore"`
	Skills []Skill           `json:"skills"`
}

type language struct {
	Breaks    []string            `json:"breaks"`
	Negations []string            `json:"negations"`
	Ended     []string            `json:"ended"`
	Phrases   map[string][]string `json:"phrases"`
	Words     map[string][]string `json:"words"`
}

type Candidate struct {
	Skill     string `json:"skill"`
	Direction string `json:"direction"`
	Score     int    `json:"score"`
	exact     bool
}

type Suggestion struct {
	Candidates []Candidate `json:"candidates"`
	Chosen     *Candidate  `json:"chosen"`
}

type entry struct {
	skill     string
	direction string
	words     []string
}

type Matcher struct {
	Skills  []Skill
	fixes   []entry
	entries []entry
	breaks  []string
	marks   []mark
	negates []string
	ended   [][]string
}

type mark struct {
	direction string
	words     []string
}

func load[T any](name string) (T, error) {
	var out T
	b, err := data.ReadFile("data/" + name + ".json")
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return out, fmt.Errorf("%s phrases: %w", name, err)
	}
	return out, nil
}

func New(sport engine.SportID) (*Matcher, error) {
	own, err := load[book](string(sport))
	if err != nil {
		return nil, err
	}
	general, err := load[book]("general")
	if err != nil {
		return nil, err
	}
	words, err := load[language]("directions")
	if err != nil {
		return nil, err
	}
	m := &Matcher{Skills: append(own.Skills, general.Skills...), breaks: words.Breaks, negates: words.Negations}
	for from, to := range own.Fixes {
		m.fixes = append(m.fixes, entry{skill: to, words: strings.Fields(from)})
	}
	for _, phrase := range general.Ignore {
		m.fixes = append(m.fixes, entry{words: strings.Fields(phrase)})
	}
	for _, s := range m.Skills {
		for _, p := range s.Phrases {
			m.Teach(s.Key, p.Text, p.Direction)
		}
	}
	for _, phrase := range words.Ended {
		m.ended = append(m.ended, strings.Fields(phrase))
	}
	for _, group := range []map[string][]string{words.Phrases, words.Words} {
		for direction, phrases := range group {
			for _, p := range phrases {
				m.marks = append(m.marks, mark{direction, strings.Fields(p)})
			}
		}
	}
	longest := func(a, b []string) int { return cmp.Or(cmp.Compare(len(b), len(a)), slices.Compare(a, b)) }
	slices.SortFunc(m.fixes, func(a, b entry) int { return longest(a.words, b.words) })
	slices.SortFunc(m.marks, func(a, b mark) int { return longest(a.words, b.words) })
	return m, nil
}

func (m *Matcher) Teach(skill, phrase, direction string) {
	m.entries = append(m.entries, entry{skill: skill, direction: direction, words: strings.Fields(phrase)})
}

func (m *Matcher) Match(transcript string) Suggestion {
	found := map[string]Candidate{}
	clauses := m.clauses(transcript)
	for i, clause := range clauses {
		hits, rest := m.skills(clause)
		for _, h := range hits {
			c := Candidate{Skill: h.skill, Direction: h.direction, Score: fuzzyScore, exact: h.exact}
			if h.exact {
				c.Score = exactScore
			}
			if c.Direction == "" || m.recovered(rest) {
				c.Direction = cmp.Or(m.direction(rest, h.at), c.Direction)
			}
			if c.Direction == "" && len(hits) == 1 {
				c.Direction = m.nearby(clauses, i)
			}
			if c.Direction != "" {
				c.Score += directionScore
			}
			if old, ok := found[h.skill]; !ok || c.Score > old.Score {
				found[h.skill] = c
			}
		}
	}
	out := Suggestion{Candidates: []Candidate{}}
	for _, c := range found {
		out.Candidates = append(out.Candidates, c)
	}
	slices.SortFunc(out.Candidates, func(a, b Candidate) int {
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.Skill, b.Skill))
	})
	out.Candidates = out.Candidates[:min(len(out.Candidates), mostCandidates)]
	if len(out.Candidates) == 0 {
		return out
	}
	top := out.Candidates[0]
	if top.exact && top.Direction != "" && (len(out.Candidates) == 1 || top.Score-out.Candidates[1].Score >= clearLead) {
		out.Chosen = &top
	}
	return out
}

func (m *Matcher) nearby(clauses [][]string, at int) string {
	for _, i := range []int{at + 1, at - 1} {
		if i < 0 || i >= len(clauses) {
			continue
		}
		if hits, rest := m.skills(clauses[i]); len(hits) == 0 {
			if d := m.direction(rest, 0); d != "" {
				return d
			}
		}
	}
	return ""
}

func (m *Matcher) Label(skill string) string {
	i := slices.IndexFunc(m.Skills, func(s Skill) bool { return s.Key == skill })
	if i < 0 {
		return ""
	}
	return m.Skills[i].Label
}

var DirectionLabels = map[string]string{NeedsWork: "needs work", Improving: "improving", Good: "good"}

func Phrases() ([]string, error) {
	seen := map[string]bool{}
	for _, sport := range engine.Sports() {
		b, err := load[book](string(sport))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, skill := range b.Skills {
			texts := []string{skill.Label}
			for _, p := range skill.Phrases {
				texts = append(texts, p.Text)
			}
			for _, text := range texts {
				plain := strings.ToLower(text)
				if len(plain) > shortWord && strings.Trim(plain, "abcdefghijklmnopqrstuvwxyz ") == "" {
					seen[plain] = true
					seen[strings.ToUpper(plain[:1])+plain[1:]] = true
				}
			}
		}
	}
	return slices.Sorted(maps.Keys(seen)), nil
}
