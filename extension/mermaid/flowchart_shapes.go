package mermaid

import (
	"math"
	"slices"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

// Translate a nested node's bounds into the enclosing diagram.
func (d *graphLayout) bounds(v *layoutNode) (point, float64, float64) {
	if v.group == d {
		w, h := d.axes(v.span, v.depth)
		return d.at(v.cross, v.along), w, h
	}
	owner := v.group.owner
	parent, _, height := d.bounds(owner)
	child := owner.child
	cw, _ := child.axes(child.breadth, child.length)
	p := child.at(v.cross, v.along)
	p.X += parent.X - cw/2
	p.Y += parent.Y - height/2 + owner.th + 22
	w, h := child.axes(v.span, v.depth)
	return p, w, h
}

// Enter a group along a free margin if a sibling or the title blocks the port.
func (d *graphLayout) alignPort(pts []point, group, v *layoutNode, start bool) []point {
	if !start {
		slices.Reverse(pts)
	}
	center, gw, gh := d.bounds(group)
	p, w, h := d.bounds(v)
	vertical := pts[0].X == center.X
	swap := func(p point) point {
		if vertical {
			return p
		}
		return point{X: p.Y, Y: p.X}
	}
	p, center = swap(p), swap(center)
	if !vertical {
		w, h = h, w
		gw = gh
	}
	dir := 1.
	if swap(pts[0]).Y < center.Y {
		dir = -1
	}
	blocked := vertical && dir < 0 && math.Abs(p.X-center.X) < group.tw/2+6
	for _, other := range v.group.nodes {
		if other == v {
			continue
		}
		q, ow, oh := d.bounds(other)
		if !vertical {
			ow = oh
		}
		q = swap(q)
		if (q.Y-p.Y)*dir > 0 && math.Abs(q.X-p.X) < ow/2+5 {
			blocked = true
			break
		}
	}
	bend := swap(pts[1])
	if blocked {
		side := 1.
		if p.X < center.X || p.X == center.X && swap(pts[2]).X < center.X {
			side = -1
		}
		x := center.X + side*(gw/2-10)
		bend.X = x
		pts[1] = swap(bend)
		pts[0] = swap(point{X: x, Y: p.Y})
		pts = append([]point{swap(point{X: p.X + side*w/2, Y: p.Y})}, pts...)
	} else {
		p.Y += dir * h / 2
		bend.X = p.X
		pts[0], pts[1] = swap(p), swap(bend)
	}
	if !start {
		slices.Reverse(pts)
	}
	return pts
}

func (d *graphLayout) drawNode(b *gmd.Block, c *gmd.RenderContext, v *layoutNode, p point, w, h float64) {
	t := c.Theme
	st := paint{stroke: t.Link, fill: t.CodeFill, text: t.Text, width: d.LineWidth}
	if v.style != nil {
		st.merge(*v.style)
	}
	border := min(st.width, h/5, w/5)
	for _, color := range []string{st.stroke, st.fill} {
		x, y := p.X-w/2, p.Y-h/2
		r := gmd.Rect{X: x, Y: y, Width: w, Height: h, Color: color}
		switch v.shape {
		case "{":
			b.DrawPolygon([]point{{X: p.X, Y: y}, {X: x + w, Y: p.Y}, {X: p.X, Y: y + h}, {X: x, Y: p.Y}}, color)
		case "((", "(((":
			b.DrawEllipse(r)
		case "[(":
			r.Height = 16
			b.DrawEllipse(r)
			r.Y = y + h - 16
			b.DrawEllipse(r)
			r.Y = y + 8
			r.Height = h - 16
			b.DrawRect(r)
		case "{{", "[/", "[\\", ">":
			a := min(13., w/5)
			pts := []point{{X: x + a, Y: y}, {X: x + w - a, Y: y}, {X: x + w, Y: p.Y}, {X: x + w - a, Y: y + h}, {X: x + a, Y: y + h}, {X: x, Y: p.Y}}
			switch v.shape {
			case ">":
				pts[0].X = x
				pts[1].X = x + w
				pts[3].X = x + w
				pts[4].X = x
				pts[5].X = x + a
			case "[/", "[\\":
				l, r := a, 0.
				if v.shape == "[\\" {
					l, r = r, l
				}
				pts = []point{{X: x + l, Y: y}, {X: x + w - r, Y: y}, {X: x + w - l, Y: y + h}, {X: x + r, Y: y + h}}
			}
			b.DrawPolygon(pts, color)
		default:
			if v.shape == "(" {
				r.Radius = max(8, t.Radius)
			} else if v.shape == "([" {
				r.Radius = h / 2
			}
			b.DrawRect(r)
		}
		w -= 2 * border
		h -= 2 * border
	}
	w += 2 * border
	h += 2 * border
	switch v.shape {
	case "[(":
		r := gmd.Rect{X: p.X - w/2, Y: p.Y - h/2, Width: w, Height: 16, Color: st.stroke}
		b.DrawEllipse(r)
		r.Color = st.fill
		r.Height -= border
		b.DrawEllipse(r)
		p.Y += 5
	case "[[":
		for _, x := range []float64{p.X - w/2 + 7, p.X + w/2 - 7} {
			b.DrawLine(point{X: x, Y: p.Y - h/2}, point{X: x, Y: p.Y + h/2}, border, st.stroke)
		}
	case "(((":
		for _, color := range []string{st.stroke, st.fill} {
			w -= 6
			h -= 6
			b.DrawEllipse(gmd.Rect{X: p.X - w/2, Y: p.Y - h/2, Width: w, Height: h, Color: color})
		}
	}
	if v.icon != "" {
		drawIcon(b, v.icon, p.X-v.tw/2, p.Y-d.FontSize/2, d.FontSize, st.text, st.fill)
		p.X += (d.FontSize + 6) / 2
	}
	draw.Centered(b, c, v.label, p.X, p.Y, d.FontSize, st.text)
}

// Small geometric symbols avoid a dependency on an installed icon font.
func drawIcon(b *gmd.Block, name string, x, y, size float64, ink, fill string) {
	u := size / 16
	at := func(a, z float64) point { return point{X: x + a*u, Y: y + z*u} }
	rect := func(a, z, w, h float64, col string) gmd.Rect {
		return gmd.Rect{X: x + a*u, Y: y + z*u, Width: w * u, Height: h * u, Radius: u, Color: col}
	}
	switch name {
	case "user":
		b.DrawEllipse(rect(4, 0, 8, 8, ink))
		r := rect(1, 9, 14, 7, ink)
		r.Radius = 3 * u
		b.DrawRect(r)
	case "database":
		for _, v := range []float64{10, 6, 2} {
			b.DrawRect(rect(1, v, 14, 4, ink))
			b.DrawEllipse(rect(1, v+2, 14, 4, ink))
			b.DrawEllipse(rect(1, v-1, 14, 4, fill))
			b.DrawEllipse(rect(1, v-2, 14, 4, ink))
		}
	case "server":
		for _, v := range []float64{1, 6, 11} {
			b.DrawRect(rect(0, v, 16, 4, ink))
			b.DrawEllipse(rect(2, v+1, 2, 2, fill))
		}
	case "check":
		b.DrawLine(at(1, 8), at(6, 13), 2*u, ink)
		b.DrawLine(at(5, 13), at(15, 3), 2*u, ink)
	case "times":
		b.DrawLine(at(2, 2), at(14, 14), 2*u, ink)
		b.DrawLine(at(2, 14), at(14, 2), 2*u, ink)
	}
}
