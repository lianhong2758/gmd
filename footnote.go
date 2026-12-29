package gmd

import (
	"strconv"

	ext "github.com/yuin/goldmark/extension/ast"
)

func footnoteNumber(index int) string { return "[" + strconv.Itoa(index) + "]" }

func (p *flow) footnoteRef(index int, s style) {
	rise := s.size * .36
	s.size *= .7
	s.ink = p.theme.Link
	s.link = false
	ref := p.textBox(footnoteNumber(index), s)
	// Raise the baseline without altering the glyphs or the line below.
	ref.base += rise
	ref.h += rise
	p.put(ref)
}

func (l *layout) footnotes(list *ext.FootnoteList, w float64, depth int) box {
	t := l.theme
	marker := l.body()
	marker.size *= .82
	marker.bold = true
	marker.ink = t.Link
	indent := l.textBox(footnoteNumber(list.Count), marker).w + marker.size*.65
	out := box{w: w, h: 1 + t.ParagraphGap*.7}
	out.rect(0, 0, w, 1, 0, t.Rule)
	// Keep the regular block renderer for paragraphs, lists, code and extensions.
	const scale = .9
	for item := list.FirstChild(); item != nil && l.err == nil; item = item.NextSibling() {
		note := item.(*ext.Footnote)
		mark := l.textBox(footnoteNumber(note.Index), marker)
		body := l.blocks(note, (w-indent)/scale, depth+1)
		body.scale(scale)
		top := max(0, body.base-mark.base)
		if item.PreviousSibling() != nil {
			out.h += t.ListItemGap
		}
		out.place(mark, 0, out.h+top)
		out.place(body, indent, out.h)
		out.h += max(body.h, top+mark.h)
		l.checkHeight(out.h)
	}
	return out
}
