package tags

import (
	"bufio"
	"os"
	"strings"
	"testing"

	"github.com/whynotramaa/howzat-app/engine"
)

func matcher(t *testing.T, sport engine.SportID) *Matcher {
	t.Helper()
	m, err := New(sport)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestBriefExamples(t *testing.T) {
	for _, c := range []struct {
		sport            engine.SportID
		said             string
		skill, direction string
	}{
		{engine.Cricket, "late on the front foot", "footwork", NeedsWork},
		{engine.Cricket, "not late on the front foot anymore", "footwork", Improving},
		{engine.Football, "much better with his passing", "passing", Improving},
		{engine.Football, "passing is not good today", "passing", NeedsWork},
		{engine.Cricket, "really good yorkers", "yorker", Good},
	} {
		got := matcher(t, c.sport).Match(c.said).Chosen
		if got == nil || got.Skill != c.skill || got.Direction != c.direction {
			t.Errorf("%q gave %+v", c.said, got)
		}
	}
	both := matcher(t, engine.Football).Match("first touch is good but passing is poor")
	if both.Chosen != nil || len(both.Candidates) != 2 {
		t.Errorf("two skills gave %+v", both)
	}
	for _, sport := range engine.Sports() {
		if got := matcher(t, sport).Match("come to the other side"); len(got.Candidates) != 0 {
			t.Errorf("%s: no skill gave %+v", sport, got)
		}
	}
}

func TestWrittenPhrases(t *testing.T) {
	for _, sport := range []engine.SportID{engine.Cricket, engine.Football} {
		f, err := os.Open("testdata/" + string(sport) + ".txt")
		if err != nil {
			t.Fatal(err)
		}
		m, n := matcher(t, sport), 0
		for lines := bufio.NewScanner(f); lines.Scan(); {
			said, want, ok := strings.Cut(lines.Text(), " => ")
			if !ok {
				continue
			}
			n++
			got := "none"
			if c := m.Match(said).Chosen; c != nil {
				got = c.Skill + " " + c.Direction
			}
			if got != want {
				t.Errorf("%s: %q gave %s, want %s", sport, said, got, want)
			}
		}
		_ = f.Close()
		if n < 100 {
			t.Errorf("%s has %d phrases", sport, n)
		}
	}
}

func TestLearnedPhrase(t *testing.T) {
	m := matcher(t, engine.Cricket)
	phrase := m.Learnable("the gate is wide open today")
	if phrase == "" {
		t.Fatal("nothing to learn")
	}
	m.Teach("defence", phrase, "")
	if got := m.Match("the gate is wide open today").Candidates; len(got) == 0 || got[0].Skill != "defence" {
		t.Fatalf("got %+v from %q", got, phrase)
	}
}
