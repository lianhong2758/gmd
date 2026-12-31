package mermaid

import (
	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type point = gmd.Point

func (d *graphLayout) at(cross, along float64) point {
	if d.reverse {
		along = d.length - along
	}
	x, y := d.axes(cross, along)
	return point{X: x, Y: y}
}

func (d *graphLayout) draw(ctx *gmd.RenderContext) *gmd.Block {
	if d.tree {
		return d.drawTree(ctx)
	}
	b := ctx.NewBlock(d.axes(d.breadth, d.length))
	t := ctx.Theme
	type caption struct {
		p point
		e *layoutEdge
	}
	var labels []caption
	for _, v := range d.nodes {
		if v.child == nil {
			continue
		}
		p := d.at(v.cross, v.along)
		w, h := d.axes(v.span, v.depth)
		style := paint{stroke: t.Rule, fill: t.Background, text: t.MutedText, width: 1.5}
		if v.style != nil {
			style.merge(*v.style)
		}
		draw.Frame(b, gmd.Rect{X: p.X - w/2, Y: p.Y - h/2, Width: w, Height: h, Radius: 8, Color: style.stroke}, style.width, 7, style.fill)
		draw.Centered(b, ctx, v.label, p.X, p.Y-h/2+10+v.th/2, d.FontSize, style.text)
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
				if r := e.route; r != nil {
					start += r.first
					end -= r.last
				}
				pts = []point{d.at(a.cross, a.along+a.depth/2), d.at(a.cross, start), d.at(lane, start), d.at(lane, end), d.at(z.cross, end), d.at(z.cross, z.along-z.depth/2)}
			}
			label = d.at(lane, (start+end)/2)
			lane += 16 + span/2
		} else if r := e.route; r != nil {
			pts = []point{d.at(r.source, a.along+a.depth/2)}
			if r.source != r.cross || a.child != nil {
				pts = append(pts, d.at(r.source, r.first), d.at(r.cross, r.first))
			}
			if r.target != r.cross || z.child != nil {
				pts = append(pts, d.at(r.cross, r.last), d.at(r.target, r.last))
			}
			pts = append(pts, d.at(r.target, z.along-z.depth/2))
			label = d.at(r.cross, r.mid)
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
		switch a.shape {
		case "er":
			d.erConnector(b, pts, e, t.MutedText, t.Background)
		case "class":
			d.classConnector(b, pts, e.kind, t.MutedText, t.Background)
		default:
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
			if e.style != nil {
				style.merge(*e.style)
			}

			if e.kind != "~~~" {
				draw.Connector(b, pts, e.kind, style.stroke, style.width, style.dashed)
			}
		}
	}
	for _, l := range labels {
		x, y := l.p.X-l.e.tw/2, l.p.Y-l.e.th/2
		b.DrawRect(gmd.Rect{X: x - 4, Y: y - 2, Width: l.e.tw + 8, Height: l.e.th + 4, Radius: 3, Color: t.Background})
		ink := t.Text
		if l.e.style != nil && l.e.style.text != "" {
			ink = l.e.style.text
		}
		draw.Centered(b, ctx, l.e.label, l.p.X, l.p.Y, d.FontSize*.85, ink)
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
					draw.Circle(b, p, r, color)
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
