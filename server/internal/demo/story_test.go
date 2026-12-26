package demo

import (
	"testing"

	"github.com/whynotramaa/howzat-app/server/internal/tags"
)

func TestConfirmedNotesHaveOneTag(t *testing.T) {
	for sport, story := range stories {
		m, err := tags.New(sport)
		if err != nil {
			t.Fatal(err)
		}
		for _, text := range story.remarks {
			if s := m.Match(text); s.Chosen == nil || s.Chosen.Direction == "" {
				t.Errorf("%s: %q gave %+v", sport, text, s.Candidates)
			}
		}
	}
}
