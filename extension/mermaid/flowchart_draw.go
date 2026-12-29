package mermaid

import (
	"math"

	"github.com/lianhong2758/gmd"
)

type point = gmd.Point

func (d *diagram) at(cross, along float64) point {
	if d.reverse {
		along = d.length - along
	}
	x, y := d.axes(cross, along)
	return point{X: x, Y: y}
}

func (d *diagram) draw(ctx *gmd.RenderContext) *gmd.Block {
	b := ctx.NewBlock(d.axes(d.breadth, d.length))
	t := ctx.Theme
	type caption struct {
		p point
		e *edge
	}
	var labels []caption
	for _, v := range d.nodes {
		if v.child == nil {
			continue
		}
		p := d.at(v.cross, v.along)
		w, h := d.axes(v.span, v.depth)
		style := paint{stroke: t.Rule, fill: t.Background, text: t.MutedText, width: 1.5}
		style.merge(v.style)
		b.DrawRect(gmd.Rect{X: p.X - w/2, Y: p.Y - h/2, Width: w, Height: h, Radius: 8, Color: style.stroke})
		a := style.width
		b.DrawRect(gmd.Rect{X: p.X - w/2 + a, Y: p.Y - h/2 + a, Width: w - 2*a, Height: h - 2*a, Radius: 7, Color: style.fill})
		centered(b, ctx, v.label, p.X, p.Y-h/2+10+v.th/2, d.FontSize, style.text)
		child := v.child.draw(ctx)
		b.Place(*child, p.X-child.Width/2, p.Y-h/2+v.th+22)
	}
	lane := d.side
	for _, e := range d.edges {
		a, z := e.from, e.to
		var pts []point
		var label point
		if e.back || z.rank != a.rank+1 {
			span, _ := d.axes(e.tw, e.th)
			lane += 16 + span/2
			start, end := a.along, z.along
			if a.outer && z.outer && a != z {
				pts = []point{d.at(a.cross+a.span/2, start), d.at(lane, start), d.at(lane, end), d.at(z.cross+z.span/2, end)}
			} else {
				start += a.rowDepth/2 + 18
				end -= z.rowDepth/2 + 18
				pts = []point{d.at(a.cross, a.along+a.depth/2), d.at(a.cross, start), d.at(lane, start), d.at(lane, end), d.at(z.cross, end), d.at(z.cross, z.along-z.depth/2)}
			}
			label = d.at(lane, (start+end)/2)
			lane += 16 + span/2
		} else {
			start, end := a.along+a.depth/2, z.along-z.depth/2
			source, target := a.cross, z.cross
			if a.shape == "class" || a.shape == "er" {
				source = classPort(a, z.cross, len(a.outgoing))
				target = classPort(z, a.cross, len(z.parents))
			}
			mid := (start + end) / 2
			turn := mid
			label = d.at(target, mid)
			if e.label != "" {
				_, depth := d.axes(e.tw, e.th)
				if len(z.parents) > 1 && len(a.outgoing) == 1 {
					turn = mid + depth/2 + 9
					label = d.at(source, mid)
				} else {
					turn = mid - depth/2 - 9
				}
			}
			pts = []point{d.at(source, start)}
			if source != target || a.child != nil || z.child != nil {
				pts = append(pts, d.at(source, turn), d.at(target, turn))
			}
			pts = append(pts, d.at(target, end))
		}
		if e.label != "" {
			labels = append(labels, caption{label, e})
		}
		if a.shape == "er" {
			d.erConnector(b, pts, e, t.MutedText, t.Background)
		} else if a.shape == "class" {
			d.classConnector(b, pts, e.kind, t.MutedText, t.Background)
		} else {
			if a.child != nil && a != e.originalFrom {
				pts = d.alignPort(pts, a, e.originalFrom, true)
			}
			if z.child != nil && z != e.originalTo {
				pts = d.alignPort(pts, z, e.originalTo, false)
			}
			style := paint{stroke: t.MutedText, width: d.LineWidth}
			if e.kind == "==>" || e.kind == "===" || e.kind == "<==>" {
				style.width *= 2
			}
			style.merge(e.style)
			pen := *d
			pen.LineWidth = style.width
			if e.kind != "~~~" {
				pen.stroke(b, pts, e.kind, style.stroke, style.dashed)
			}
		}
	}
	for _, l := range labels {
		x, y := l.p.X-l.e.tw/2, l.p.Y-l.e.th/2
		b.DrawRect(gmd.Rect{X: x - 4, Y: y - 2, Width: l.e.tw + 8, Height: l.e.th + 4, Radius: 3, Color: t.Background})
		ink := l.e.style.text
		if ink == "" {
			ink = t.Text
		}
		centered(b, ctx, l.e.label, l.p.X, l.p.Y, d.FontSize*.85, ink)
	}
	for _, v := range d.nodes {
		p := d.at(v.cross, v.along)
		w, h := d.axes(v.span, v.depth)
		switch v.shape {
		case "initial", "final":
			b.DrawEllipse(gmd.Rect{X: p.X - w/2, Y: p.Y - h/2, Width: w, Height: h, Color: t.Text})
			if v.shape == "final" {
				for i, color := range []string{t.Background, t.Text} {
					r := w/2 - float64(i+1)*3
					b.DrawEllipse(gmd.Rect{X: p.X - r, Y: p.Y - r, Width: 2 * r, Height: 2 * r, Color: color})
				}
			}
			continue
		case "er":
			v.drawER(b, ctx, p, w, h, d.FontSize)
			continue
		case "class":
			v.drawClass(b, ctx, p, w, h, d.FontSize)
			continue
		}
		if v.child == nil {
			d.drawNode(b, ctx, v, p, w, h)
		}
	}
	return b
}

func (d *diagram) connect(b *gmd.Block, pts []point, kind, color string) {
	d.stroke(b, pts, kind, color, false)
}

func (d *diagram) stroke(b *gmd.Block, pts []point, kind, color string, dashed bool) {
	if kind == "<-->" || kind == "<==>" || kind == "<-.->" {
		a, z := pts[0], pts[1]
		length := math.Hypot(z.X-a.X, z.Y-a.Y)
		if length > 0 {
			k := min(1., max(9, d.LineWidth*3)/length)
			dx, dy := (z.X-a.X)*k, (z.Y-a.Y)*k
			b.DrawPolygon([]point{a, {X: a.X + dx + dy*.46, Y: a.Y + dy - dx*.46}, {X: a.X + dx - dy*.46, Y: a.Y + dy + dx*.46}}, color)
		}
		kind = kind[1:]
	}
	for i := 1; i < len(pts); i++ {
		a, z := pts[i-1], pts[i]
		length := math.Hypot(z.X-a.X, z.Y-a.Y)
		if length == 0 {
			continue
		}
		dx, dy := (z.X-a.X)/length, (z.Y-a.Y)/length
		at := func(s float64) point { return point{X: a.X + dx*s, Y: a.Y + dy*s} }
		if i == len(pts)-1 && (kind == "-->" || kind == "-.->" || kind == "==>") {
			arrow := min(length, max(9, d.LineWidth*3))
			base := at(length - arrow)
			x, y := dy*arrow*.46, -dx*arrow*.46
			b.DrawPolygon([]point{z, {X: base.X + x, Y: base.Y + y}, {X: base.X - x, Y: base.Y - y}}, color)
			length -= arrow * .9
		}
		if dashed || kind == "-.-" || kind == "-.->" || kind == "dashed" {
			for s := 0.; s < length; s += max(12, length/128) {
				b.DrawLine(at(s), at(min(s+max(7, length/220), length)), d.LineWidth, color)
			}
		} else {
			b.DrawLine(a, at(length), d.LineWidth, color)
		}
	}
}
