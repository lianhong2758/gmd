package mermaid

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type plot struct {
	title  string
	radar  bool
	axes   []string
	curves []series
	lo, hi float64
	rings  int
	labels [4]string
	x, y   [2]string
}

func parsePlot(lines []sourceLine, title string) (*plot, error) {
	p := &plot{title: title, radar: strings.HasPrefix(lines[0].text, "radar"), rings: 5}
	var maximum bool
	for _, ln := range lines[1:] {
		key, rest, _ := strings.Cut(ln.text, " ")
		rest = strings.TrimSpace(rest)
		if key == "title" {
			p.title = chartLabel(rest)
			continue
		}
		if p.radar {
			switch key {
			case "axis":
				for _, a := range strings.Split(rest, ",") {
					name := bracketName(strings.TrimSpace(a))
					if name == "" || len(p.axes) >= 24 {
						return nil, ln.errorf("invalid radar axis")
					}
					p.axes = append(p.axes, name)
				}
				continue
			case "min", "max":
				n, err := xyNumber(rest)
				if err != nil {
					return nil, ln.errorf("invalid radar range")
				}
				if key == "min" {
					p.lo = n
				} else {
					p.hi = n
					maximum = true
				}
				continue
			case "ticks":
				n, err := strconv.Atoi(rest)
				if err != nil || n < 1 || n > 16 {
					return nil, ln.errorf("expected 1-16 ticks")
				}
				p.rings = n
				continue
			case "curve":
			default:
				return nil, ln.errorf("unsupported radar statement")
			}
		} else {
			switch key {
			case "x-axis", "y-axis":
				a, z, _ := cutOutside(rest, "-->")
				pair := [2]string{chartLabel(a), chartLabel(z)}
				if key == "x-axis" {
					p.x = pair
				} else {
					p.y = pair
				}
				continue
			case "quadrant-1", "quadrant-2", "quadrant-3", "quadrant-4":
				p.labels[key[9]-'1'] = chartLabel(rest)
				continue
			}
		}
		var name, list string
		if p.radar {
			head, tail, ok := strings.Cut(rest, "{")
			if !ok || !strings.HasSuffix(tail, "}") {
				return nil, ln.errorf("expected curve name{values}")
			}
			name = bracketName(strings.TrimSpace(head))
			list = "[" + strings.TrimSuffix(tail, "}") + "]"
		} else {
			head, tail, _ := cutOutside(ln.text, ":")
			name = chartLabel(head)
			list = strings.TrimSpace(tail)
		}
		parts, err := xyList(list)
		if name == "" || err != nil || len(p.curves) >= 32 {
			return nil, ln.errorf("invalid or excessive plot data")
		}
		row := series{name: name}
		for _, s := range parts {
			n, err := xyNumber(s)
			if err != nil || (!p.radar && (n < 0 || n > 1)) {
				return nil, ln.errorf("invalid plot value")
			}
			row.values = append(row.values, n)
			if !maximum {
				p.hi = max(p.hi, n)
			}
		}
		p.curves = append(p.curves, row)
	}
	expected := 2
	if p.radar {
		expected = len(p.axes)
		if expected < 3 || len(p.curves) == 0 || p.hi <= p.lo {
			return nil, lines[0].errorf("expected at least three axes, a curve and a valid range")
		}
	}
	for _, row := range p.curves {
		if len(row.values) != expected {
			return nil, lines[0].errorf("wrong number of values for %s", row.name)
		}
		for _, n := range row.values {
			if p.radar && (n < p.lo || n > p.hi) {
				return nil, lines[0].errorf("radar value outside range")
			}
		}
	}
	return p, nil
}

func (p *plot) draw(c *gmd.RenderContext, _ Options) (*gmd.Block, error) {
	t := c.Theme
	z := t.BaseFontSize * .8
	top := z * 2
	if p.title != "" {
		top += 2 * z
	}
	width := func(s string) float64 { w, _ := c.MeasureText(s, z); return w }
	side := 0.
	for _, s := range p.axes {
		side = max(side, width(s))
	}
	for _, s := range p.y {
		side = max(side, width(s))
	}
	size := max(z*19, min(c.Width*.68, 520.), float64(len(p.axes))*z*1.6)
	for _, s := range p.labels {
		size = max(size, 2*width(s)+3*z)
	}
	size = max(size, width(p.x[0])+width(p.x[1])+2*z)
	keyW := 0.
	for _, r := range p.curves {
		keyW = max(keyW, width(r.name)+3*z)
	}
	w := max(size+side*2+3*z, width(p.title)*1.4+z, keyW)
	cols := max(1, int(w/max(1, keyW)))
	rows := (len(p.curves) + cols - 1) / cols
	if z*c.Width/w < 4 {
		return nil, fmt.Errorf("plot too wide")
	}
	b := c.NewBlock(w, top+size+3*z+float64(rows)*z*1.9)
	draw.Centered(b, c, p.title, w/2, 1.1*z, z*1.25, t.Text)
	left := (w - size) / 2
	cx, cy := w/2, top+size/2
	if p.radar {
		pos := func(i int, r float64) point {
			angle := 2*math.Pi*float64(i)/float64(len(p.axes)) - math.Pi/2
			return point{X: cx + r*size/2*math.Cos(angle), Y: cy + r*size/2*math.Sin(angle)}
		}
		for i, label := range p.axes {
			b.DrawLine(pos(i, 0), pos(i, 1), 1, t.Rule)
			for j := 1; j <= p.rings; j++ {
				k := float64(j) / float64(p.rings)
				b.DrawLine(pos(i, k), pos(i+1, k), 1, t.Rule)
			}
			a := pos(i, 1+2.5*z/size)
			draw.Centered(b, c, label, a.X+(a.X-cx)*width(label)/size, a.Y, z, t.Text)
		}
		for j := 1; j <= p.rings; j++ {
			k := float64(j) / float64(p.rings)
			draw.Label(b, c, numberLabel(p.lo+k*(p.hi-p.lo)), cx+4, cy-k*size/2, z*.72, t.MutedText)
		}
	} else {
		for i, label := range p.labels {
			x, y := left, top
			if i == 0 || i == 3 {
				x = cx
			}
			if i >= 2 {
				y = cy
			}
			if i%2 == 0 {
				b.DrawRect(gmd.Rect{X: x, Y: y, Width: size / 2, Height: size / 2, Color: t.CodeFill})
			}
			draw.Centered(b, c, label, x+size/4, y+z, z, t.MutedText)
		}
		b.DrawLine(point{X: left, Y: cy}, point{X: left + size, Y: cy}, 1.5, t.Rule)
		b.DrawLine(point{X: cx, Y: top}, point{X: cx, Y: top + size}, 1.5, t.Rule)
		for i := range 2 {
			draw.Label(b, c, p.x[i], left+float64(i)*(size-width(p.x[i])), top+size+z, z, t.Text)
			draw.Label(b, c, p.y[i], left-width(p.y[i])-z, top+size*float64(1-i), z, t.Text)
		}
	}
	for j, r := range p.curves {
		ink := draw.XYColor(j, t.Link)
		if p.radar {
			var first, prev point
			for i, v := range r.values {
				a := 2*math.Pi*float64(i)/float64(len(p.axes)) - math.Pi/2
				radius := size * .5 * (v - p.lo) / (p.hi - p.lo)
				pt := point{X: cx + radius*math.Cos(a), Y: cy + radius*math.Sin(a)}
				if i == 0 {
					first = pt
				} else {
					b.DrawLine(prev, pt, 2, ink)
				}
				draw.Circle(b, pt, 3.5, ink)
				prev = pt
			}
			b.DrawLine(prev, first, 2, ink)
		} else {
			a := point{X: left + r.values[0]*size, Y: top + (1-r.values[1])*size}
			draw.Circle(b, a, z*.64, ink)
			draw.Centered(b, c, strconv.Itoa(j+1), a.X, a.Y, z*.72, "#ffffff")
		}
		x := float64(j%cols)*w/float64(cols) + z
		y := top + size + z*(2.9+float64(j/cols)*1.9)
		draw.Circle(b, point{X: x, Y: y}, z*.62, ink)
		if !p.radar {
			draw.Centered(b, c, strconv.Itoa(j+1), x, y, z*.72, "#ffffff")
		}
		draw.Label(b, c, r.name, x+z, y, z, t.Text)
	}
	return b, nil
}
