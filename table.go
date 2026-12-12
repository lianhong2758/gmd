package gmd

import (
	"fmt"

	ext "github.com/yuin/goldmark/extension/ast"
)

// Give each column a readable minimum. Distribute spare width by the longest
// cell's preferred text width; cap large outliers so prose cannot starve IDs.
func (l *layout) table(n *ext.Table, w float64) box {
	count := len(n.Alignments)
	t := l.theme
	pad := t.CellPadding
	s := l.body()
	s.size *= .94
	minWidth := 2*pad + 2*s.size
	if count == 0 || w < minWidth*float64(count) {
		l.fail(fmt.Errorf("table with %d columns needs width >= %.0f (excluding margins)", count, minWidth*float64(count)))
		return box{}
	}
	widths := make([]float64, count)
	var total float64
	for row := n.FirstChild(); row != nil; row = row.NextSibling() {
		i := 0
		for cell := row.FirstChild(); cell != nil && i < count; cell = cell.NextSibling() {
			// Estimate only; final measurement below uses the full inline styles.
			sample := cell.Text(l.src)
			if len(sample) > 256 {
				sample = sample[:256]
			}
			widths[i] = max(widths[i], min(18*s.size, l.preferred(string(sample), s)))
			i++
		}
	}
	for i := range widths {
		widths[i] = max(s.size, widths[i])
		total += widths[i]
	}
	for i := range widths {
		widths[i] = minWidth + widths[i]/total*(w-minWidth*float64(count))
	}
	out := box{w: w}
	index := 0
	for row := n.FirstChild(); row != nil && l.err == nil; row = row.NextSibling() {
		s.bold = index == 0
		cells := make([]box, count)
		height := s.size * t.BaseLineHeight
		i := 0
		for cell := row.FirstChild(); cell != nil && i < count; cell = cell.NextSibling() {
			p := l.newFlow(widths[i]-2*pad, s.size*t.BaseLineHeight)
			p.align = n.Alignments[i]
			p.inline(cell, s)
			cells[i] = p.finish()
			height = max(height, cells[i].h)
			i++
		}
		h := height + 2*pad
		if index == 0 {
			out.rect(0, out.h, w, h, 0, t.TableHeader)
		} else if index%2 == 0 {
			out.rect(0, out.h, w, h, 0, t.TableStripe)
		}
		out.rect(0, out.h, w, 1, 0, t.TableBorder)
		x := 0.
		for i, c := range cells {
			out.rect(x, out.h, 1, h, 0, t.TableBorder)
			out.place(c, x+pad, out.h+(h-c.h)/2)
			x += widths[i]
		}
		out.rect(w-1, out.h, 1, h, 0, t.TableBorder)
		out.h += h
		index++
		l.checkHeight(out.h)
	}
	out.rect(0, out.h-1, w, 1, 0, t.TableBorder)
	return out
}

func (l *layout) preferred(str string, s style) float64 {
	var width float64
	for _, r := range str {
		f := l.fonts.body
		advance, _ := faceKey{f, s.size}.get(l.faces).GlyphAdvance(r)
		width += float64(advance) / 64
	}
	return width
}
