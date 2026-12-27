package share

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/whynotramaa/howzat-app/server/api"
)

//go:embed art.json
var artFile []byte

type drawing struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type shape struct {
	Name  string     `json:"name"`
	Rim   string     `json:"rim"`
	Line  string     `json:"line"`
	Field string     `json:"field"`
	At    [3]float64 `json:"at"`
}

type kit struct {
	Shapes   []shape     `json:"shapes"`
	Patterns []drawing   `json:"patterns"`
	Motifs   []drawing   `json:"motifs"`
	Colors   [][3]string `json:"colors"`
	Letters  []float64   `json:"letters"`
	Mark     string      `json:"mark"`
	Word     string      `json:"word"`
}

var art = sync.OnceValue(func() kit {
	var out kit
	if err := json.Unmarshal(artFile, &out); err != nil {
		panic(err)
	}
	return out
})

func (k kit) shape(name string) shape {
	for _, s := range k.Shapes {
		if s.Name == name {
			return s
		}
	}
	return k.Shapes[0]
}

func find(from []drawing, name string) outline {
	for _, d := range from {
		if d.Name == name {
			return parse(d.Path)
		}
	}
	return nil
}

func autoCrest(name string) api.Crest {
	hash := uint32(2166136261)
	for _, r := range name {
		hash = (hash ^ uint32(utf16.Encode([]rune{r})[0])) * 16777619
	}
	k := art()
	pick := func(count, shift int) int { return int(hash>>shift) % count }
	colors := k.Colors[pick(len(k.Colors), 3)]
	out := api.Crest{
		Shape: k.Shapes[pick(len(k.Shapes), 7)].Name, Pattern: k.Patterns[pick(len(k.Patterns), 15)].Name,
		Motif: k.Motifs[pick(len(k.Motifs), 11)].Name, A: colors[0], B: colors[1], C: colors[2],
	}
	if out.Motif == "none" {
		for _, word := range strings.Fields(name) {
			if len([]rune(out.Text)) < 3 {
				out.Text += strings.ToUpper(string([]rune(word)[:1]))
			}
		}
	}
	return out
}

func hex(text string) color.RGBA {
	c := color.RGBA{A: 255}
	_, _ = fmt.Sscanf(text, "#%02x%02x%02x", &c.R, &c.G, &c.B)
	return c
}

func luminance(c color.RGBA) float64 {
	part := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= .03928 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	return .2126*part(c.R) + .7152*part(c.G) + .0722*part(c.B)
}

func inkOn(ground color.RGBA) color.RGBA {
	if 1.05/(luminance(ground)+.05) >= 3 {
		return hex("#FFFFFF")
	}
	return hex("#14181F")
}

func (c *canvas) crest(spec api.Crest, x, y, size float64) {
	k := art()
	s := k.shape(spec.Shape)
	a, b := hex(spec.A), hex(spec.B)
	ink := inkOn(a)
	if spec.C != "" {
		ink = hex(spec.C)
	}
	at := place{x - size/2, y - size/2, size / 64}
	c.fill(parse(s.Rim), at, b)
	c.fill(parse(s.Line), at, ink)
	field := c.cover(parse(s.Field), at, false)
	c.paint(field, a)
	c.mask = &field
	c.fill(find(k.Patterns, spec.Pattern), at, b)
	c.mask = nil
	scale := at.scale * s.At[2]
	inner := place{at.x + s.At[0]*at.scale - 32*scale, at.y + s.At[1]*at.scale - 32*scale, scale}
	c.paint(c.cover(find(k.Motifs, spec.Motif), inner, true), ink)
	if spec.Text == "" {
		return
	}
	letters := k.Letters[min(len([]rune(spec.Text)), len(k.Letters)-1)] * scale
	c.centre(spec.Text, inner.x+32*scale, inner.y+33*scale+letters*.36, style{semibold, letters, ink})
}
