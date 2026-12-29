package mermaid

import (
	"fmt"
	"strings"

	"github.com/lianhong2758/gmd"
)

func (d *sequenceDiagram) draw(c *gmd.RenderContext, _ Options) (*gmd.Block, error) {
	t := c.Theme
	size := t.BaseFontSize * .85
	headW, headH := 100., size*2.3
	for _, s := range d.labels {
		w, h := c.MeasureText(s, size)
		headW = max(headW, w+32)
		headH = max(headH, h+18)
	}
	step := headW + 44
	right := 0.
	row := size * 2.9
	height := headH*2 + 24
	frameW, inset := 0., 0.
	for _, e := range d.events {
		w, h := c.MeasureText(e.text, size)
		row = max(row, h+30)
		if e.fragment != "" {
			inset = max(inset, float64(e.depth+1)*10)
			frameW = max(frameW, w+48+2*inset)
			continue
		}
		n := max(e.from, e.to) - min(e.from, e.to)
		if n > 0 {
			step = max(step, (w+44)/float64(n))
		} else if e.arrow == "" {
			headW = max(headW, w+24)
		} else {
			step = max(step, w+54)
			if e.from == len(d.labels)-1 {
				right = max(right, w+42)
			}
		}
	}
	step = max(step, headW+32)
	if len(d.labels) > 1 {
		step = max(step, min(260, (c.Width-headW-right-8-2*inset)/float64(len(d.labels)-1)))
	}
	height += row * float64(len(d.events))
	for _, e := range d.events {
		if e.from == e.to && e.arrow != "" {
			height += 24
		}
	}
	base := headW + float64(len(d.labels)-1)*step + right + 8
	width := max(frameW, base+2*inset)
	if width > c.Width && size*c.Width/width < 3 {
		return nil, fmt.Errorf("sequence too wide")
	}
	b := c.NewBlock(width, height)
	x := func(i int) float64 { return (width-base)/2 + 4 + headW/2 + float64(i)*step }
	text := func(s string, cx, cy float64) {
		w, h := c.MeasureText(s, size)
		b.DrawText(cx-w/2, cy-h/2, s, size, t.Text)
	}
	for i, s := range d.labels {
		for _, y := range []float64{0, height - headH} {
			b.DrawRect(gmd.Rect{X: x(i) - headW/2, Y: y, Width: headW, Height: headH, Radius: t.Radius, Color: t.Link})
			b.DrawRect(gmd.Rect{X: x(i) - headW/2 + 1.5, Y: y + 1.5, Width: headW - 3, Height: headH - 3, Radius: t.Radius, Color: t.CodeFill})
			text(s, x(i), y+headH/2)
		}
		for y := headH; y < height-headH; y += 11 {
			b.DrawRect(gmd.Rect{X: x(i) - .75, Y: y, Width: 1.5, Height: min(6, height-headH-y), Color: t.MutedText})
		}
	}
	// Fragment borders share the same event positions as message arrows.
	top := headH + 12
	var frames []float64
	for _, e := range d.events {
		l := 3 + float64(e.depth)*10
		r := width - l
		switch e.fragment {
		case "":
			if e.from == e.to && e.arrow != "" {
				top += 24
			}
		case "end":
			y0 := frames[len(frames)-1]
			frames = frames[:len(frames)-1]
			for _, x := range []float64{l, r} {
				b.DrawLine(point{X: x, Y: y0}, point{X: x, Y: top + row/2}, 1.5, t.MutedText)
			}
			b.DrawLine(point{X: l, Y: top + row/2}, point{X: r, Y: top + row/2}, 1.5, t.MutedText)
		case "else", "and", "option":
			for x := l; x < r; x += 12 {
				b.DrawLine(point{X: x, Y: top + 3}, point{X: min(r, x+7), Y: top + 3}, 1.5, t.MutedText)
			}
		default:
			frames = append(frames, top+3)
			b.DrawLine(point{X: l, Y: top + 3}, point{X: r, Y: top + 3}, 1.5, t.MutedText)
		}
		top += row
	}
	// Paint activation spans behind the messages.
	// 激活条先于消息绘制。
	active := make([][]float64, len(d.labels))
	bar := func(id int, end float64) {
		stack := active[id]
		start := stack[len(stack)-1]
		active[id] = stack[:len(stack)-1]
		b.DrawRect(gmd.Rect{X: x(id) - 5, Y: start, Width: 10, Height: end - start, Color: t.Link})
	}
	y := headH + 12
	for _, e := range d.events {
		y += row
		if e.from == e.to && e.arrow != "" {
			y += 24
		}
		switch e.activation {
		case "+":
			active[e.to] = append(active[e.to], y-8)
		case "-":
			bar(e.from, y-8)
		}
	}
	for i := range active {
		for len(active[i]) > 0 {
			bar(i, height-headH)
		}
	}
	y = headH + 12
	for _, e := range d.events {
		a, z := x(e.from), x(e.to)
		w, h := c.MeasureText(e.text, size)
		if e.fragment != "" {
			if e.fragment != "end" {
				left := 4 + float64(e.depth)*10
				b.DrawRect(gmd.Rect{X: left, Y: y + 4, Width: w + 22, Height: h + 12, Radius: 3, Color: t.InlineCode})
				b.DrawText(left+11, y+10, e.text, size, t.Text)
			}
			y += row
			continue
		}
		if e.arrow == "" {
			mid := (a + z) / 2
			b.DrawRect(gmd.Rect{X: mid - w/2 - 10, Y: y + (row-h)/2 - 6, Width: w + 20, Height: h + 12, Radius: 4, Color: t.InlineCode})
			text(e.text, mid, y+row/2)
			y += row
			continue
		}
		y += row
		if a == z {
			text(e.text, a+w/2+14, y-h/2-14)
			end := a + w + 28
			b.DrawRect(gmd.Rect{X: a, Y: y - 9, Width: end - a, Height: 2, Color: t.MutedText})
			b.DrawRect(gmd.Rect{X: end - 1, Y: y - 9, Width: 2, Height: 25, Color: t.MutedText})
			a = end
			y += 24
		} else {
			text(e.text, (a+z)/2, y-h/2-14)
		}
		arrow(b, a, z, y-8, e.arrow, t.MutedText)
	}
	return b, nil
}

func arrow(b *gmd.Block, a, z, y float64, kind, color string) {
	sign := 1.
	if z < a {
		sign = -1
	}
	step := max(11, z-a, a-z)
	if strings.HasPrefix(kind, "--") {
		step = 11
	}
	for x := min(a, z); x < max(a, z); x += step {
		w := min(step, max(a, z)-x)
		if strings.HasPrefix(kind, "--") {
			w = min(7, w)
		}
		b.DrawRect(gmd.Rect{X: x, Y: y - 1, Width: w, Height: 2, Color: color})
	}
	if strings.HasSuffix(kind, ">>") {
		b.DrawPolygon([]gmd.Point{{X: z, Y: y}, {X: z - 10*sign, Y: y - 5}, {X: z - 10*sign, Y: y + 5}}, color)
	}
}
