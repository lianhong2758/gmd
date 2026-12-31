package echarts

import (
	"cmp"
	"fmt"
	"math"
	"strconv"

	"github.com/lianhong2758/gmd"
)

func blend(fg, bg string, alpha *float64, def float64) string {
	if alpha != nil {
		def = max(0, min(1, *alpha))
	}
	if def == 1 || len(fg) != 7 || len(bg) != 7 {
		return fg
	}
	a, e := strconv.ParseUint(fg[1:], 16, 32)
	if e != nil {
		return fg
	}
	b, e := strconv.ParseUint(bg[1:], 16, 32)
	if e != nil {
		return fg
	}
	var out uint64
	for i := 0; i < 24; i += 8 {
		out |= uint64(float64(a>>i&255)*def+float64(b>>i&255)*(1-def)) << i
	}
	return fmt.Sprintf("#%06x", out)
}

func (s series) annotation(d datum) label {
	l := s.Label
	if d.Label.Show != nil {
		l.Show = d.Label.Show
	}
	l.Formatter = cmp.Or(d.Label.Formatter, l.Formatter)
	l.Position = cmp.Or(d.Label.Position, l.Position)
	l.FontSize = cmp.Or(d.Label.FontSize, l.FontSize, 13.)
	l.Color = cmp.Or(d.Label.Color, l.Color)
	return l
}

func (p plot) drawSeries(id int, s series, data []sample, width, offset float64) {
	color := cmp.Or(s.ItemStyle.Color, p.ink(id))
	if s.Type == "line" {
		var prev *sample
		for i, v := range data {
			if v.missing {
				if !s.ConnectNulls {
					prev = nil
				}
				continue
			}
			if prev != nil {
				from := p.point(prev.a, prev.v)
				base := p.point(prev.a, prev.base)
				steps := 1
				if s.Smooth {
					steps = 12
				}
				for j := 1; j <= steps; j++ {
					t := float64(j) / float64(steps)
					u := t
					if s.Smooth {
						u = t * t * (3 - 2*t)
					}
					a := prev.a*(1-t) + v.a*t
					to := p.point(a, prev.v*(1-u)+v.v*u)
					b := p.point(a, prev.base*(1-u)+v.base*u)
					if st := s.AreaStyle; st != nil {
						p.DrawPolygon([]gmd.Point{base, from, to, b}, blend(cmp.Or(st.Color, color), p.bg, st.Opacity, .26))
					}
					p.DrawLine(from, to, cmpSize(s.LineStyle.Width, 2.5), cmp.Or(s.LineStyle.Color, color))
					from, base = to, b
				}
			}
			prev = &data[i]
		}
	}
	for i, v := range data {
		if v.missing {
			continue
		}
		d := s.Data[i]
		ink := blend(cmp.Or(d.ItemStyle.Color, color), p.bg, cmp.Or(d.ItemStyle.Opacity, s.ItemStyle.Opacity), 1)
		a, b := p.point(v.a, v.base), p.point(v.a, v.v)
		if s.Type == "bar" {
			radius := cmp.Or(d.ItemStyle.BorderRadius, s.ItemStyle.BorderRadius)
			track := cmp.Or(s.BackgroundStyle.Color, p.rule)
			if p.horizontal {
				a.Y += offset
				b.Y += offset
				if s.ShowBackground {
					p.rect(p.x, a.Y-width/2, p.w, width, s.BackgroundStyle.BorderRadius, track)
				}
				p.rect(min(a.X, b.X), a.Y-width/2, math.Abs(a.X-b.X), width, radius, ink)
			} else {
				a.X += offset
				b.X += offset
				if s.ShowBackground {
					p.rect(a.X-width/2, p.y, width, p.h, s.BackgroundStyle.BorderRadius, track)
				}
				p.rect(a.X-width/2, min(a.Y, b.Y), width, math.Abs(a.Y-b.Y), radius, ink)
			}
		} else if shown(s.ShowSymbol, true) && s.Symbol != "none" {
			size := cmpSize(s.SymbolSize, 8)
			if s.Symbol == "diamond" {
				r := size * .7
				p.DrawPolygon([]gmd.Point{{X: b.X, Y: b.Y - r}, {X: b.X + r, Y: b.Y}, {X: b.X, Y: b.Y + r}, {X: b.X - r, Y: b.Y}}, ink)
			} else if s.Symbol == "rect" {
				p.rect(b.X-size/2, b.Y-size/2, size, size, 0, ink)
			} else {
				p.DrawEllipse(gmd.Rect{X: b.X - size/2, Y: b.Y - size/2, Width: size, Height: size, Color: ink})
			}
		}
		l := s.annotation(d)
		if !shown(l.Show, false) {
			continue
		}
		x, y, align := b.X, b.Y, .5
		switch l.Position {
		case "inside":
			if s.Type == "bar" {
				x = (a.X + b.X) / 2
				y = (a.Y + b.Y) / 2
			}
		case "right":
			x += 8
			align = 0
		case "left":
			x -= 8
			align = 1
		case "bottom":
			y += l.FontSize + 2
		default:
			y -= l.FontSize + 2
		}
		name := cmp.Or(d.Name, p.cat.name(int(v.a)))
		p.text(x, y, l.format(s.Name, name, number(v.v-v.base), ""), l.FontSize, cmp.Or(l.Color, p.fg), align)
	}
}

func (c *chart) pie(s series, top float64) error {
	total := 0.
	for _, d := range s.Data {
		v, ok := d.Value.(float64)
		if !ok || v < 0 {
			return fmt.Errorf("pie needs nonnegative numbers")
		}
		total += v
	}
	if total == 0 || math.IsInf(total, 0) {
		return fmt.Errorf("invalid pie total")
	}
	x, y := c.Width/2, (c.Height+top)/2
	if len(s.Center) == 2 {
		x = s.Center[0].of(c.Width, x)
		y = s.Center[1].of(c.Height, y)
	} else if len(s.Center) != 0 {
		return fmt.Errorf("center needs two values")
	}
	maxR := min(c.Width, c.Height) / 2
	inner, outer := 0., (c.Height-top)*.35
	switch len(s.Radius) {
	case 0:
	case 1:
		outer = s.Radius[0].of(maxR, outer)
	case 2:
		inner = s.Radius[0].of(maxR, 0)
		outer = s.Radius[1].of(maxR, outer)
	default:
		return fmt.Errorf("invalid radius")
	}
	if inner < 0 || outer <= inner {
		return fmt.Errorf("invalid pie radii")
	}
	angle := -math.Pi / 2
	if s.StartAngle != nil {
		angle = -*s.StartAngle * math.Pi / 180
	}
	sign := 1.
	if !shown(s.Clockwise, true) {
		sign = -1
	}
	point := func(a, r float64) gmd.Point { return gmd.Point{X: x + math.Cos(a)*r, Y: y + math.Sin(a)*r} }
	var labels []func()
	for i, d := range s.Data {
		v := d.Value.(float64)
		if v == 0 {
			continue
		}
		fraction := v / total
		arc := sign * 2 * math.Pi * fraction
		n := max(2, int(math.Ceil(fraction*240)))
		pts := make([]gmd.Point, 0, 2*n+2)
		for j := 0; j <= n; j++ {
			pts = append(pts, point(angle+arc*float64(j)/float64(n), outer))
		}
		if inner == 0 {
			pts = append(pts, point(0, 0))
		} else {
			for j := n; j >= 0; j-- {
				pts = append(pts, point(angle+arc*float64(j)/float64(n), inner))
			}
		}
		ink := cmp.Or(d.ItemStyle.Color, s.ItemStyle.Color, c.ink(i))
		c.DrawPolygon(pts, ink)
		mid := angle + arc/2
		angle += arc
		l := s.annotation(d)
		if !shown(l.Show, true) {
			continue
		}
		name := cmp.Or(d.Name, number(v))
		l.Formatter = cmp.Or(l.Formatter, "{b}")
		text := l.format(s.Name, name, number(v), number(math.Round(fraction*10000)/100))
		labels = append(labels, func() {
			pos, align := point(mid, outer+20), .5
			switch l.Position {
			case "inside", "inner":
				pos = point(mid, (inner+outer)/2)
			case "center":
				pos = point(0, 0)
			default:
				c.DrawLine(point(mid, outer), pos, 1, ink)
				align = 0
				pos.X += 5
				if math.Cos(mid) < 0 {
					align = 1
					pos.X -= 10
				}
			}
			c.text(pos.X, pos.Y, text, l.FontSize, cmp.Or(l.Color, c.fg), align)
		})
	}
	for _, draw := range labels {
		draw()
	}
	return nil
}
