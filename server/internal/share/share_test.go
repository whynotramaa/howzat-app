package share

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/whynotramaa/howzat-app/server/internal/secret"
)

func TestLinksNameTheMatchAndStillFindIt(t *testing.T) {
	token := "x7k2m9q4pd"
	for want, names := range map[string][]string{
		"falcons-v-wolves-x7k2m9q4pd":            {"Falcons", "Wolves"},
		"st-xaviers-under-14-v-lions-x7k2m9q4pd": {"St. Xavier's Under 14", "Lions"},
		"x7k2m9q4pd":                             {"सिंह", ""},
		"a-very-long-tournament-name-x7k2m9q4pd": {"A very long tournament name for the year"},
	} {
		if got := Slug(token, names...); got != want {
			t.Errorf("got %q, want %q", got, want)
		} else if Token(got) != token {
			t.Errorf("%q lost its token", got)
		}
	}
	for range 200 {
		if long := secret.Token(); Token(long) != long {
			t.Fatalf("old link %q was cut", long)
		}
	}
}

func TestCardsDraw(t *testing.T) {
	cards := map[string]Card{
		"live": {Duel: true, Tag: "Live", Live: true, Line: "Falcons need 23 from 14 balls", Teams: []Team{
			{Name: "Falcons", Score: "118/4", Detail: "17.4 ov"}, {Name: "Royal Wolverhampton Wanderers", Score: "140/8", Detail: "20.0 ov"}}},
		"soon":  {Duel: true, Line: "Sun 27 Dec, 16:00", Teams: []Team{{Name: "Tigers"}, {Name: "Kings XI"}}},
		"goal":  {Duel: true, Tag: "Final", Line: "Tigers won 3-1", Teams: []Team{{Name: "Tigers", Score: "3"}, {Name: "AVA United", Score: "1"}}},
		"cup":   {Title: "Winter Champions Trophy Under 16", Over: "Rising Stars Academy", Tag: "Live", Live: true, Line: "2 Jan 2027 to 9 Jan 2027", Teams: []Team{{Name: "Tigers"}, {Name: "Falcons"}, {Name: "Lions"}, {Name: "Wolves"}}},
		"plain": Plain("/"),
	}
	for name, card := range cards {
		body, err := card.PNG()
		if err != nil {
			t.Fatal(err)
		}
		if got, err := png.DecodeConfig(bytes.NewReader(body)); err != nil || got.Width != Wide || got.Height != High {
			t.Errorf("%s: %+v %v", name, got, err)
		}
		if dir := os.Getenv("CARDS"); dir != "" {
			if err := os.WriteFile(filepath.Join(dir, "og-"+name+".png"), body, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func BenchmarkCard(b *testing.B) {
	card := Card{Duel: true, Tag: "Live", Live: true, Line: "Run rate 6.4", Teams: []Team{{Name: "Falcons", Score: "118/4"}, {Name: "Wolves", Score: "140/8"}}}
	for b.Loop() {
		if _, err := card.PNG(); err != nil {
			b.Fatal(err)
		}
	}
}
