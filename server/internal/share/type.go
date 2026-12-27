package share

import (
	_ "embed"
	"encoding/json"
	"image/color"
	"strings"
	"sync"
)

const (
	medium   = "500"
	semibold = "600"
	em       = 1000
)

//go:embed letters.json
var lettersFile []byte

type glyph struct {
	wide float64
	path outline
}

func (g *glyph) UnmarshalJSON(raw []byte) error {
	var path string
	parts := []any{&g.wide, &path}
	if err := json.Unmarshal(raw, &parts); err != nil {
		return err
	}
	g.path = parse(path)
	return nil
}

type face struct {
	Glyphs map[string]glyph   `json:"glyphs"`
	Kern   map[string]float64 `json:"kern"`
}

var faces = sync.OnceValue(func() map[string]face {
	out := map[string]face{}
	if err := json.Unmarshal(lettersFile, &out); err != nil {
		panic(err)
	}
	return out
})

type style struct {
	weight string
	size   float64
	ink    color.RGBA
}

func (s style) walk(text string, visit func(g glyph, x float64)) float64 {
	f, x, last := faces()[s.weight], 0.0, ""
	for _, r := range text {
		g, ok := f.Glyphs[string(r)]
		if !ok {
			continue
		}
		x += f.Kern[last+string(r)]
		if visit != nil {
			visit(g, x*s.size/em)
		}
		x += g.wide
		last = string(r)
	}
	return x * s.size / em
}

func (s style) width(text string) float64 { return s.walk(text, nil) }

func (s style) within(text string, wide float64, least float64) (style, string) {
	for s.size > least && s.width(text) > wide {
		s.size--
	}
	if s.width(text) <= wide {
		return s, text
	}
	letters := []rune(text)
	for len(letters) > 0 && s.width(string(letters)+"…") > wide {
		letters = letters[:len(letters)-1]
	}
	return s, strings.TrimSpace(string(letters)) + "…"
}

func (c *canvas) write(text string, x, y float64, s style) {
	s.walk(text, func(g glyph, at float64) { c.fill(g.path, place{x + at, y, s.size / em}, s.ink) })
}

func (c *canvas) centre(text string, x, y float64, s style) {
	c.write(text, x-s.width(text)/2, y, s)
}
