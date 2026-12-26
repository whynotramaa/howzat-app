package tags

import (
	"slices"
	"strings"
)

const (
	used           = "\x00"
	longestLearned = 5
)

type hit struct {
	entry
	at    int
	exact bool
}

func (m *Matcher) clauses(text string) [][]string {
	text = strings.NewReplacer("'", "", "’", "", "-", " ").Replace(strings.ToLower(text))
	var out [][]string
	for part := range strings.FieldsFuncSeq(text, func(r rune) bool { return strings.ContainsRune(".,;:!?", r) }) {
		words := m.fix(strings.Fields(part))
		start := 0
		for i, w := range words {
			if slices.Contains(m.breaks, w) {
				out = append(out, words[start:i])
				start = i + 1
			}
		}
		out = append(out, words[start:])
	}
	return slices.DeleteFunc(out, func(c []string) bool { return len(c) == 0 })
}

func (m *Matcher) fix(words []string) []string {
	for _, f := range m.fixes {
		for i := 0; i+len(f.words) <= len(words); i++ {
			if slices.Equal(words[i:i+len(f.words)], f.words) {
				words = slices.Replace(words, i, i+len(f.words), strings.Fields(f.skill)...)
			}
		}
	}
	return words
}

func (m *Matcher) skills(clause []string) ([]hit, []string) {
	var all []hit
	for _, e := range m.entries {
		for i := 0; i+len(e.words) <= len(clause); i++ {
			if ok, exact := sameWords(clause[i:i+len(e.words)], e.words); ok {
				all = append(all, hit{e, i, exact})
			}
		}
	}
	slices.SortStableFunc(all, func(a, b hit) int {
		if a.exact != b.exact {
			if a.exact {
				return -1
			}
			return 1
		}
		return len(b.words) - len(a.words)
	})
	rest := slices.Clone(clause)
	var kept []hit
	for _, h := range all {
		span := rest[h.at : h.at+len(h.words)]
		if slices.Contains(span, used) {
			continue
		}
		for i := range span {
			span[i] = used
		}
		kept = append(kept, h)
	}
	return kept, rest
}

func sameWords(said, phrase []string) (ok, exact bool) {
	exact = true
	for i := range phrase {
		if said[i] == phrase[i] {
			continue
		}
		exact = false
		if len(phrase[i]) < fuzzyFrom || len(said[i]) < fuzzyFrom || !oneAway(said[i], phrase[i]) {
			return false, false
		}
	}
	return true, exact
}

func oneAway(a, b string) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	if len(b)-len(a) > 1 {
		return false
	}
	i := 0
	for i < len(a) && a[i] == b[i] {
		i++
	}
	if len(a) == len(b) {
		return a[i+1:] == b[i+1:]
	}
	return a[i:] == b[i+1:]
}

func (m *Matcher) recovered(rest []string) bool {
	return slices.ContainsFunc(m.ended, func(words []string) bool { return find(rest, words) >= 0 })
}

func find(words, phrase []string) int {
	for i := 0; i+len(phrase) <= len(words); i++ {
		if slices.Equal(words[i:i+len(phrase)], phrase) {
			return i
		}
	}
	return -1
}

func (m *Matcher) direction(rest []string, near int) string {
	best, distance, width := "", len(rest)+1, 0
	taken := slices.Clone(rest)
	for _, k := range m.marks {
		at := find(taken, k.words)
		if at < 0 {
			continue
		}
		d := m.turn(rest, at, k.direction)
		for i := range k.words {
			taken[at+i] = used
		}
		gap := max(at-near, near-at)
		if width > 1 && len(k.words) == 1 {
			break
		}
		if gap < distance {
			best, distance, width = d, gap, len(k.words)
		}
	}
	if best == "" && m.recovered(rest) {
		return Improving
	}
	return best
}

func (m *Matcher) turn(rest []string, at int, direction string) string {
	negated := slices.ContainsFunc(rest[max(0, at-negationReach):at], func(w string) bool { return slices.Contains(m.negates, w) })
	switch {
	case direction == NeedsWork && (negated || m.recovered(rest)):
		return Improving
	case negated:
		return NeedsWork
	}
	return direction
}

func (m *Matcher) Learnable(transcript string) string {
	var best []string
	for _, clause := range m.clauses(transcript) {
		_, rest := m.skills(clause)
		for _, k := range m.marks {
			if at := find(rest, k.words); at >= 0 {
				for i := range k.words {
					rest[at+i] = used
				}
			}
		}
		for start := 0; start < len(rest); start++ {
			end := start
			for end < len(rest) && rest[end] != used {
				end++
			}
			if run := m.trim(rest[start:end]); len(run) > len(best) && len(run) <= longestLearned {
				best = run
			}
			start = end
		}
	}
	return strings.Join(best, " ")
}

func (m *Matcher) trim(words []string) []string {
	empty := func(w string) bool {
		return len(w) < 3 || slices.Contains(filler, w) || slices.Contains(m.negates, w)
	}
	for len(words) > 0 && empty(words[0]) {
		words = words[1:]
	}
	for len(words) > 0 && empty(words[len(words)-1]) {
		words = words[:len(words)-1]
	}
	return words
}

var filler = strings.Fields("the and his her your their our its him she you was were are is been has had have with for from this that those these today now very really more some just still when while then there here all bit little lot quite")
