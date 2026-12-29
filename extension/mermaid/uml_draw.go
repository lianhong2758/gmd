package mermaid

import (
	"math"
	"strings"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

func classPort(v *layoutNode, other float64, count int) float64 {
	if count < 2 {
		return v.cross
	}
	return v.cross + min(v.span*.28, max(-v.span*.28, (other-v.cross)*.4))
}

func (v *layoutNode) classSize(c *gmd.RenderContext, size float64) (float64, float64) {
	w := max(130, v.tw+32)
	v.lineHeight = size * 1.35
	for _, group := range [][]string{v.class.attributes, v.class.methods} {
		for _, m := range group {
			mw, mh := c.MeasureText(m, size*.85)
			w = max(w, mw+28)
			v.lineHeight = max(v.lineHeight, mh+4)
		}
	}
	return w, v.th + 40 + float64(len(v.class.attributes)+len(v.class.methods))*v.lineHeight
}

func (v *layoutNode) drawClass(b *gmd.Block, c *gmd.RenderContext, p point, w, h, size float64) {
	t := c.Theme
	x, y := p.X-w/2, p.Y-h/2
	draw.Frame(b, gmd.Rect{X: x, Y: y, Width: w, Height: h, Radius: 5, Color: t.Link}, 1.5, 4, t.CodeFill)
	b.DrawText(p.X-v.tw/2, y+8, v.label, size, t.Link)
	y += v.th + 16
	for _, group := range [][]string{v.class.attributes, v.class.methods} {
		b.DrawRect(gmd.Rect{X: x + 1.5, Y: y, Width: w - 3, Height: 1, Color: t.Rule})
		y += 6
		for _, m := range group {
			draw.Label(b, c, m, x+12, y+v.lineHeight/2, size*.85, t.Text)
			y += v.lineHeight
		}
		y += 6
	}
}

// Orient UML markers along the first or last segment, including reverse layouts.
// 以首尾线段的方向定位 UML 关系符号，兼容反向布局。
func (d *graphLayout) classConnector(b *gmd.Block, pts []point, kind, color, background string) {
	idx, adj := 0, 1
	if strings.HasSuffix(kind, ">") || strings.HasSuffix(kind, "*") || strings.HasSuffix(kind, "o") {
		idx, adj = len(pts)-1, len(pts)-2
	}
	if kind != "--" && kind != ".." {
		tip, next := pts[idx], pts[adj]
		length := math.Hypot(next.X-tip.X, next.Y-tip.Y)
		if length > 0 {
			dx, dy := (next.X-tip.X)/length, (next.Y-tip.Y)/length
			scale := min(1., length/17)
			at := func(u, v float64) point { return point{X: tip.X + scale*(dx*u-dy*v), Y: tip.Y + scale*(dy*u+dx*v)} }
			var shape []point
			switch {
			case strings.Contains(kind, "|"):
				shape = []point{tip, at(13, 7), at(13, -7)}
				pts[idx] = at(13, 0)
			case strings.ContainsAny(kind, "*o"):
				shape = []point{tip, at(8, 5), at(16, 0), at(8, -5)}
				pts[idx] = at(16, 0)
			default:
				b.DrawLine(tip, at(9, 5), d.LineWidth, color)
				b.DrawLine(tip, at(9, -5), d.LineWidth, color)
			}
			if len(shape) > 0 {
				fill := background
				if strings.Contains(kind, "*") {
					fill = color
				}
				b.DrawPolygon(shape, fill)
				for i, p := range shape {
					b.DrawLine(p, shape[(i+1)%len(shape)], d.LineWidth, color)
				}
			}
		}
	}
	style := "---"
	if strings.Contains(kind, "..") {
		style = "dashed"
	}
	draw.Connector(b, pts, style, color, d.LineWidth, false)
}
