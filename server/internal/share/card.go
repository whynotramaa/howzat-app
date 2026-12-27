package share

import (
	"bytes"
	"image/color"
	"image/png"
	"strings"
	"sync"

	"github.com/whynotramaa/howzat-app/server/api"
	"github.com/whynotramaa/howzat-app/server/internal/raw"
)

const (
	Wide     = 1200
	High     = 630
	edgeRoom = 64
)

type tones struct{ paper, raised, ink, muted, live, onLive color.RGBA }

var look = tones{
	paper: hex("#1A1B1E"), raised: hex("#2D2E33"), ink: hex("#ECECEE"), muted: hex("#B4B5BC"),
	live: hex("#C62828"), onLive: hex("#FFFFFF"),
}

type Team struct {
	Name   string
	Crest  raw.JSON
	Score  string
	Detail string
}

func (t Team) crest() api.Crest {
	var spec api.Crest
	if t.Crest.Into(&spec) != nil || spec.Shape == "" {
		return autoCrest(t.Name)
	}
	return spec
}

type Card struct {
	Path  string
	Key   string
	Title string
	Words string
	Over  string
	Tag   string
	Live  bool
	Line  string
	Teams []Team
	Duel  bool
}

type Press struct {
	sync.Mutex
	kept map[string][]byte
}

const keptMost = 64

func (p *Press) PNG(d Card) ([]byte, error) {
	p.Lock()
	defer p.Unlock()
	key := d.Path + "?" + d.Key
	if done, ok := p.kept[key]; ok {
		return done, nil
	}
	out, err := d.PNG()
	if err != nil {
		return nil, err
	}
	if p.kept == nil || len(p.kept) >= keptMost {
		p.kept = map[string][]byte{}
	}
	p.kept[key] = out
	return out, nil
}

func Plain(path string) Card {
	return Card{Path: path, Key: "plain", Title: "Howzat", Words: "Live scores, stats and coaching for sports academies."}
}

func (d Card) PNG() ([]byte, error) {
	c := newCanvas(Wide, High)
	c.fill(box(0, 0, Wide, High, 0), place{scale: 1}, look.paper)
	switch {
	case d.Duel:
		c.duel(d)
	case d.Over != "":
		c.cup(d)
	default:
		c.front(d)
	}
	var out bytes.Buffer
	err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&out, c.RGBA)
	return out.Bytes(), err
}

func (c *canvas) logo(x, y, high float64) {
	k, scale := art(), high/100
	c.paint(c.cover(parse(k.Mark), place{x, y, scale}, false), look.ink)
	c.paint(c.cover(parse(k.Word), place{x, y, scale}, false), look.ink)
}

func (c *canvas) tag(d Card) {
	if d.Tag == "" {
		return
	}
	s := style{semibold, 28, look.ink}
	ground, dot := look.raised, 0.0
	if d.Live {
		ground, s.ink, dot = look.live, look.onLive, 26
	}
	wide := s.width(d.Tag) + 52 + dot
	x := Wide - edgeRoom - wide
	c.fill(box(x, 50, wide, 56, 28), place{scale: 1}, ground)
	if d.Live {
		c.fill(box(x+24, 71, 14, 14, 7), place{scale: 1}, look.onLive)
	}
	c.write(d.Tag, x+26+dot, 88, s)
}

func (c *canvas) strip(line string) {
	if line == "" {
		return
	}
	c.fill(box(0, High-104, Wide, 104, 0), place{scale: 1}, look.raised)
	s, text := style{semibold, 40, look.ink}.within(line, Wide-2*edgeRoom, 28)
	c.centre(text, Wide/2, High-104+66, s)
}

func (c *canvas) duel(d Card) {
	const side, crestAt, nameAt = 236.0, 262.0, 424.0
	for i, x := range []float64{side, Wide - side} {
		c.glow(x, 250, 520, .62, hex(d.Teams[i].crest().A))
	}
	c.logo(edgeRoom, 54, 48)
	c.tag(d)
	for i, x := range []float64{side, Wide - side} {
		team := d.Teams[i]
		c.crest(team.crest(), x, crestAt, 212)
		s, name := style{semibold, 44, look.ink}.within(team.Name, 380, 30)
		c.centre(name, x, nameAt, s)
		c.centre(team.Detail, x, nameAt+42, style{medium, 30, look.muted})
	}
	c.strip(d.Line)
	if d.Teams[0].Score == "" && d.Teams[1].Score == "" {
		c.centre("v", Wide/2, 292, style{semibold, 96, look.ink})
		return
	}
	for i, y := range []float64{258, 392} {
		score := d.Teams[i].Score
		if score == "" {
			score = "–"
		}
		s, text := style{semibold, 118, look.ink}.within(score, 330, 60)
		c.centre(text, Wide/2, y, s)
	}
	c.centre("v", Wide/2, 292, style{medium, 28, look.muted})
}

func (c *canvas) cup(d Card) {
	const most = 6
	teams := d.Teams[:min(len(d.Teams), most)]
	ground := autoCrest(d.Title)
	if len(teams) > 0 {
		ground = teams[0].crest()
		c.glow(Wide, 0, 760, .5, hex(teams[len(teams)-1].crest().A))
	}
	c.glow(0, High, 820, .6, hex(ground.A))
	c.logo(edgeRoom, 54, 48)
	c.tag(d)
	c.write(d.Over, edgeRoom, 178, style{medium, 32, look.muted})
	s := style{semibold, 84, look.ink}
	for i, line := range wrap(d.Title, s, Wide-2*edgeRoom, 2) {
		c.write(line, edgeRoom, 262+float64(i)*86, s)
	}
	for i, team := range teams {
		c.crest(team.crest(), edgeRoom+54+float64(i)*124, 446, 104)
	}
	c.strip(d.Line)
}

func (c *canvas) front(d Card) {
	c.glow(0, High, 900, .55, hex(art().Colors[3][0]))
	c.glow(Wide, 0, 900, .5, hex(art().Colors[2][0]))
	c.logo(edgeRoom+16, 214, 128)
	s, text := style{medium, 38, look.muted}.within(d.Words, Wide-2*edgeRoom-32, 26)
	c.write(text, edgeRoom+16, 436, s)
}

func wrap(text string, s style, wide float64, most int) []string {
	lines := []string{""}
	for _, word := range strings.Fields(text) {
		last := len(lines) - 1
		longer := strings.TrimSpace(lines[last] + " " + word)
		if s.width(longer) <= wide || lines[last] == "" {
			lines[last] = longer
			continue
		}
		if len(lines) == most {
			_, lines[last] = s.within(longer+" …", wide, s.size)
			return lines
		}
		lines = append(lines, word)
	}
	return lines
}
