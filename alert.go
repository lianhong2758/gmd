package gmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
)

type alertStyle struct{ title, light, dark string }

var alertKinds = map[string]alertStyle{
	"[!NOTE]":      {"Note", "#0969da", "#58a6ff"},
	"[!TIP]":       {"Tip", "#1a7f37", "#3fb950"},
	"[!IMPORTANT]": {"Important", "#8250df", "#bc8cff"},
	"[!WARNING]":   {"Warning", "#9a6700", "#e3b341"},
	"[!CAUTION]":   {"Caution", "#cf222e", "#ff7b72"},
}

// Goldmark can split the marker into several Text nodes. Consume only the
// first physical line of this document's quote, preserving all body markup.
func (l *layout) alertMarker(q *ast.Blockquote) (alertStyle, bool) {
	p, ok := q.FirstChild().(*ast.Paragraph)
	if !ok || p.Lines().Len() == 0 {
		return alertStyle{}, false
	}
	line := p.Lines().At(0)
	kind, ok := alertKinds[strings.ToUpper(strings.TrimSpace(string(line.Value(l.src))))]
	if !ok {
		return alertStyle{}, false
	}
	var last ast.Node
	for n := p.FirstChild(); n != nil; n = n.NextSibling() {
		text, ok := n.(*ast.Text)
		if !ok || text.Segment.Start >= line.Stop {
			break
		}
		last = n
	}
	if last == nil {
		return alertStyle{}, false
	}
	for {
		first := p.FirstChild()
		p.RemoveChild(p, first)
		if first == last {
			break
		}
	}
	if !p.HasChildren() {
		q.RemoveChild(q, p)
	}
	return kind, true
}

// Choose the palette using the resolved background, including custom themes.
func (a alertStyle) colors(background string) (string, string) {
	rgb, _ := strconv.ParseUint(background[1:], 16, 24)
	r, g, b := rgb>>16, rgb>>8&255, rgb&255
	ink := a.light
	weight := 6
	if 299*r+587*g+114*b < 140000 {
		ink = a.dark
		weight = 10
	}
	color, _ := strconv.ParseUint(ink[1:], 16, 24)
	mix := func(shift uint) int {
		return (int(rgb>>shift&255)*(100-weight) + int(color>>shift&255)*weight + 50) / 100
	}
	return ink, fmt.Sprintf("#%02x%02x%02x", mix(16), mix(8), mix(0))
}

func (l *layout) alert(q *ast.Blockquote, a alertStyle, w float64, depth int) box {
	t := l.theme
	ink, fill := a.colors(t.Background)
	s := l.body()
	s.bold = true
	s.ink = ink
	pad := max(t.QuotePaddingY, s.size*.5)
	dx := t.QuotePaddingX + t.QuoteBarWidth
	width := w - dx - t.QuotePaddingX
	body := l.blocks(q, width, depth+1)
	if l.err != nil {
		return box{}
	}
	title := l.textBox(a.title, s)
	icon := alertIcon(a.title, s.size, ink, fill)
	header := box{w: s.size*1.38 + title.w, h: max(title.h, s.size)}
	header.place(icon, 0, (header.h-icon.h)/2)
	header.place(title, s.size*1.38, (header.h-title.h)/2)
	if header.w > width {
		header.scale(width / header.w)
	}
	gap := 0.
	if body.h > 0 {
		gap = s.size * .28
	}
	out := box{w: w, h: 2*pad + header.h + gap + body.h}
	out.rect(0, 0, w, out.h, t.Radius, fill)
	out.rect(0, 0, t.QuoteBarWidth, out.h, t.QuoteBarWidth/2, ink)
	out.place(header, dx, pad)
	out.place(body, dx, pad+header.h+gap)
	return out
}

// Vector icons use a 24-unit grid, independent of the chosen text font.
func alertIcon(kind string, size float64, ink, fill string) box {
	var b Block
	circle := func(x, y, r float64, color string) {
		b.DrawEllipse(Rect{X: x - r, Y: y - r, Width: 2 * r, Height: 2 * r, Color: color})
	}
	stroke := func(pts ...Point) {
		for i, p := range pts {
			if i > 0 {
				b.DrawLine(pts[i-1], p, 2, ink)
			}
			circle(p.X, p.Y, 1, ink)
		}
	}
	switch kind {
	case "Note":
		circle(12, 12, 11, ink)
		circle(12, 12, 9, fill)
		circle(12, 7, 1.45, ink)
		stroke(Point{10.5, 11}, Point{12, 11}, Point{12, 17}, Point{14, 17})
		return iconBox(b, size)
	case "Tip":
		circle(12, 9, 8, ink)
		circle(12, 9, 6, fill)
		b.DrawRect(Rect{X: 9, Y: 14, Width: 6, Height: 3, Color: fill})
		stroke(Point{8, 15}, Point{9, 18}, Point{15, 18}, Point{16, 15})
		stroke(Point{10, 21.5}, Point{14, 21.5})
		return iconBox(b, size)
	case "Important":
		stroke(Point{2, 3}, Point{22, 3}, Point{22, 18}, Point{10, 18}, Point{5, 22}, Point{5, 18}, Point{2, 18}, Point{2, 3})
	case "Warning":
		stroke(Point{12, 2}, Point{23, 21}, Point{1, 21}, Point{12, 2})
	case "Caution":
		stroke(Point{8, 2}, Point{16, 2}, Point{22, 8}, Point{22, 16}, Point{16, 22}, Point{8, 22}, Point{2, 16}, Point{2, 8}, Point{8, 2})
	}
	y := 8.
	if kind == "Important" {
		y = 6
	} else if kind == "Warning" {
		y = 10
	}
	stroke(Point{12, y}, Point{12, y + 4.5})
	circle(12, y+8, 1.35, ink)
	return iconBox(b, size)
}

func iconBox(b Block, size float64) box {
	icon := box{w: 24, h: 24, drawing: b.content}
	icon.scale(size / 24)
	return icon
}
