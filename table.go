package gmd

import (
	"fmt"

	"github.com/lianhong2758/gmd/internal/columns"
	ext "github.com/yuin/goldmark/extension/ast"
)

// Probe the same inline nodes used for rendering. No truncation by byte count,
// duplicate image requests, or second parse of a formula.
//
// 用实际绘制时的行内节点估算列宽，不按字节截断文本，不重复请求图片或解析公式。
func (p *flow) demand(w float64) {
	if p.used > 0 {
		p.used += p.space
	}
	p.space = 0
	p.used += w
	p.probe.Min = max(p.probe.Min, w)
	p.probe.Preferred = max(p.probe.Preferred, p.used)
}

func (l *layout) table(n *ext.Table, w float64) box {
	count := len(n.Alignments)
	t := l.theme
	pad := t.CellPadding
	s := l.body()
	s.size *= .94
	if count == 0 || w < s.size*float64(count) {
		l.fail(fmt.Errorf("table with %d columns needs width >= %.0f (excluding margins)", count, s.size*float64(count)))
		return box{}
	}
	needs := make([]columns.Demand, count)
	for row := n.FirstChild(); row != nil && l.err == nil; row = row.NextSibling() {
		s.bold = row == n.FirstChild()
		i := 0
		for cell := row.FirstChild(); cell != nil && i < count; cell = cell.NextSibling() {
			p := l.newFlow(w, s.size*t.BaseLineHeight)
			p.probe = &needs[i]
			p.inline(cell, s)
			i++
		}
	}
	widths, padX := columns.Fit(needs, w, s.size, pad)
	out := box{w: w}
	index := 0
	for row := n.FirstChild(); row != nil && l.err == nil; row = row.NextSibling() {
		s.bold = index == 0
		cells := make([]box, count)
		height := s.size * t.BaseLineHeight
		i := 0
		for cell := row.FirstChild(); cell != nil && i < count; cell = cell.NextSibling() {
			p := l.newFlow(widths[i]-2*padX, s.size*t.BaseLineHeight)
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
			out.place(c, x+padX, out.h+(h-c.h)/2)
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
