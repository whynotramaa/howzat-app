package share

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
)

type point struct{ x, y float64 }

type outline [][]point

type place struct{ x, y, scale float64 }

func (p place) of(q point) point { return point{p.x + q.x*p.scale, p.y + q.y*p.scale} }

func parse(path string) outline {
	var out outline
	fields := strings.FieldsFunc(strings.NewReplacer("M", " M ", "L", " L ", "H", " H ", "V", " V ", "h", " h ", "v", " v ", "Z", " Z ", "z", " Z ", "-", " -").Replace(path),
		func(r rune) bool { return r == ' ' || r == ',' })
	var at point
	next := func(i int) float64 {
		n, _ := strconv.ParseFloat(fields[i], 64)
		return n
	}
	verb := "M"
	for i := 0; i < len(fields); {
		if strings.Contains("MLHVhvZ", fields[i]) {
			verb = fields[i]
			i++
			if verb == "Z" {
				if n := len(out); n > 0 {
					at = out[n-1][0]
				}
				continue
			}
		}
		switch verb {
		case "H":
			at.x = next(i)
		case "V":
			at.y = next(i)
		case "h":
			at.x += next(i)
		case "v":
			at.y += next(i)
		default:
			at = point{next(i), next(i + 1)}
			i++
		}
		i++
		if verb == "M" {
			out = append(out, nil)
			verb = "L"
		}
		out[len(out)-1] = append(out[len(out)-1], at)
	}
	return out
}

func box(x, y, w, h, r float64) outline {
	const turns = 12
	var ring []point
	for corner, c := range []point{{x + w - r, y + r}, {x + w - r, y + h - r}, {x + r, y + h - r}, {x + r, y + r}} {
		for i := range turns + 1 {
			a := (float64(corner) - 1 + float64(i)/turns) * math.Pi / 2
			ring = append(ring, point{c.x + r*math.Cos(a), c.y + r*math.Sin(a)})
		}
	}
	return outline{ring}
}

type patch struct {
	image.Rectangle
	cover []float32
}

func (p *patch) at(x, y int) float64 {
	if !(image.Point{X: x, Y: y}).In(p.Rectangle) {
		return 0
	}
	return float64(p.cover[(y-p.Min.Y)*(p.Dx()+1)+x-p.Min.X])
}

type canvas struct {
	*image.RGBA
	mask *patch
}

func newCanvas(w, h int) *canvas { return &canvas{RGBA: image.NewRGBA(image.Rect(0, 0, w, h))} }

func (c *canvas) fill(o outline, at place, with color.RGBA) {
	c.paint(c.cover(o, at, false), with)
}

func (c *canvas) paint(p patch, with color.RGBA) {
	for y := p.Min.Y; y < p.Max.Y; y++ {
		for x := p.Min.X; x < p.Max.X; x++ {
			if a := p.at(x, y); a > 0 {
				c.blend(x, y, a, with)
			}
		}
	}
}

func (c *canvas) blend(x, y int, alpha float64, with color.RGBA) {
	if c.mask != nil {
		alpha *= c.mask.at(x, y)
	}
	alpha *= float64(with.A) / 255
	at := c.PixOffset(x, y)
	px := c.Pix[at : at+4 : at+4]
	for k, v := range [3]uint8{with.R, with.G, with.B} {
		px[k] = uint8(float64(px[k])*(1-alpha) + float64(v)*alpha + .5)
	}
	px[3] = 255
}

func (c *canvas) glow(x, y, radius, strength float64, with color.RGBA) {
	reach := image.Rect(int(x-radius), int(y-radius), int(x+radius)+1, int(y+radius)+1).Intersect(c.Rect)
	for py := reach.Min.Y; py < reach.Max.Y; py++ {
		for px := reach.Min.X; px < reach.Max.X; px++ {
			if d := math.Hypot(float64(px)-x, float64(py)-y) / radius; d < 1 {
				c.blend(px, py, strength*(1-d)*(1-d), with)
			}
		}
	}
}

func (c *canvas) cover(o outline, at place, evenOdd bool) patch {
	low, high := point{math.Inf(1), math.Inf(1)}, point{math.Inf(-1), math.Inf(-1)}
	for _, ring := range o {
		for _, q := range ring {
			p := at.of(q)
			low, high = point{min(low.x, p.x), min(low.y, p.y)}, point{max(high.x, p.x), max(high.y, p.y)}
		}
	}
	if low.x > high.x {
		return patch{}
	}
	out := patch{Rectangle: image.Rect(int(low.x)-1, int(low.y)-1, int(high.x)+2, int(high.y)+2).Intersect(c.Rect)}
	w, h := out.Dx(), out.Dy()
	at.x, at.y = at.x-float64(out.Min.X), at.y-float64(out.Min.Y)
	out.cover = make([]float32, (w+1)*h)
	for _, ring := range o {
		for i, p := range ring {
			edge(out.cover, w, h, at.of(p), at.of(ring[(i+1)%len(ring)]))
		}
	}
	for y := range h {
		var sum float64
		row := out.cover[y*(w+1) : (y+1)*(w+1)]
		for x := range row {
			sum += float64(row[x])
			a := math.Abs(sum)
			if evenOdd {
				a = 1 - math.Abs(1-math.Mod(a, 2))
			}
			row[x] = float32(min(a, 1))
		}
	}
	return out
}

func edge(sums []float32, w, h int, a, b point) {
	if a.y == b.y {
		return
	}
	way := 1.0
	if a.y > b.y {
		a, b, way = b, a, -1
	}
	slope := (b.x - a.x) / (b.y - a.y)
	for y := max(0, int(math.Floor(a.y))); y < h && float64(y) < b.y; y++ {
		top, bottom := max(a.y, float64(y)), min(b.y, float64(y+1))
		tall := (bottom - top) * way
		if tall == 0 {
			continue
		}
		x0, x1 := a.x+(top-a.y)*slope, a.x+(bottom-a.y)*slope
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		x0, x1 = min(max(x0, 0), float64(w)), min(max(x1, 0), float64(w))
		first, last := int(x0), int(math.Ceil(x1))
		row := sums[y*(w+1) : (y+1)*(w+1)]
		var done float64
		for x := first; x < max(last, first+1) && x < w; x++ {
			share := 1.0
			if x1 > x0 {
				share = (min(x1, float64(x+1)) - max(x0, float64(x))) / (x1 - x0)
			}
			middle := (max(x0, float64(x)) + min(x1, float64(x+1))) / 2
			now := tall * share
			inside := now * (float64(x+1) - middle)
			row[x] += float32(done + inside)
			done = now - inside
		}
		if end := max(last, first+1); end < w {
			row[end] += float32(done)
		}
	}
}
