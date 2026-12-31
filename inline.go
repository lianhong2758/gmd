package gmd

import (
	"strings"

	"github.com/lianhong2758/gmd/internal/columns"
	"github.com/yuin/goldmark/ast"
	ext "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/util"
)

// flow builds a line from baseline-aligned boxes. A tall formula or image
// changes this line's ascent/descent only. Tables reuse the same line breaker.
//
// 按基线对齐行内元素。高公式和图片只影响所在行基线上下的高度，表格单元格复用同一套换行逻辑。
type flow struct {
	*layout
	result                  box
	line                    []box
	run                     pendingRun
	probe                   *columns.Demand
	spaceStyle              style
	spaceKey                faceKey
	used, space, lineHeight float64
	align                   ext.Alignment
	pre                     bool
}

func (l *layout) newFlow(width, height float64) *flow {
	return &flow{layout: l, result: box{w: width}, lineHeight: height, align: ext.AlignNone}
}

func (p *flow) flush(force bool) {
	if p.probe != nil {
		p.space = 0
		p.used = 0
		return
	}
	p.commit()
	p.space = 0
	if !force && len(p.line) == 0 {
		return
	}
	var up, down float64
	for _, b := range p.line {
		up = max(up, b.base)
		down = max(down, b.h-b.base)
	}
	h := max(p.lineHeight, up+down)
	y := p.result.h + (h-up-down)/2 + up
	x := 0.
	switch p.align {
	case ext.AlignCenter:
		x = (p.result.w - p.used) / 2
	case ext.AlignRight:
		x = p.result.w - p.used
	}
	if p.result.h == 0 {
		p.result.base = y
	}
	for _, b := range p.line {
		p.result.place(b, x, y-b.base)
		x += b.w
	}
	p.result.h += h
	p.checkHeight(p.result.h)
	p.used = 0
	p.line = p.line[:0]
}

func (p *flow) finish() box {
	p.flush(false)
	return p.result
}

func (p *flow) put(b box) {
	if p.probe != nil {
		p.demand(b.w)
		return
	}
	p.commit()
	if b.w > p.result.w+.001 {
		b.scale(p.result.w / b.w)
	}
	if p.used+p.space+b.w > p.result.w+.001 {
		p.flush(false)
	}
	p.consumeSpace()
	p.line = append(p.line, b)
	p.used += b.w
}

func (p *flow) consumeSpace() {
	if p.space > 0 && p.used > 0 {
		space := box{w: p.space}
		if s := p.spaceStyle; s.mark != "" {
			space = p.textBox(" ", s)
		}
		p.line = append(p.line, space)
		p.used += p.space
	}
	p.space = 0
}

func (p *flow) display(b box) {
	if p.probe != nil {
		p.used = 0
		p.demand(b.w)
		p.used = 0
		return
	}
	p.flush(false)
	p.result.place(b, (p.result.w-b.w)/2, p.result.h)
	p.result.h += b.h
	p.checkHeight(p.result.h)
}

func (p *flow) codeSpan(t string, s style) {
	s.code = true
	s.mono = true
	s.ink = p.theme.InlineText
	s.size *= .91
	px, py := p.theme.InlineCodePaddingX, p.theme.InlineCodePaddingY
	if p.probe != nil {
		if t == "" {
			p.demand(2 * px)
		} else if m, ok := p.measure(t, s); ok {
			p.demand(m.width + 2*px)
		} else {
			p.demand(p.textBox(t, s).w + 2*px)
		}
		return
	}
	content := p.textBox(t, s)
	px = min(px, max(0, (p.result.w-s.size)/2))
	// Reflow long code spans inside a single padded box.
	// 过长的行内代码在同一个带内边距的框内折行。
	if content.w+2*px > p.result.w {
		sub := p.newFlow(max(s.size, p.result.w-2*px), s.size*1.3)
		sub.add(t, s)
		content = sub.finish()
	}
	b := box{w: content.w + 2*px, h: content.h + 2*py, base: content.base + py}
	b.rect(0, 0, b.w, b.h, 4, p.theme.InlineCode)
	b.place(content, px, py)
	p.put(b)
}

func unescape(v []byte) string {
	return string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(v))))
}

func (p *flow) inline(parent ast.Node, base style) {
	for n := parent.FirstChild(); n != nil && p.err == nil; n = n.NextSibling() {
		s := base
		switch v := n.(type) {
		case *extraSpan:
			if v.marker == '+' {
				s.link = true
				p.inline(v, s)
			} else if v.marker == '=' {
				s.mark = highlightFill(p.theme.Background)
				p.inline(v, s)
			} else {
				s.rise = -.22 * s.size
				if v.marker == '^' {
					s.rise = .36 * s.size
				}
				s.size *= scriptScale
				p.add(unescape(v.body), s)
			}
		case *ast.Text:
			var reserve float64
			if next, ok := v.NextSibling().(*extraSpan); ok && (next.marker == '~' || next.marker == '^') && !v.SoftLineBreak() && !v.HardLineBreak() {
				small := s
				small.size *= scriptScale
				reserve = p.textBox(unescape(next.body), small).w
			}
			p.addReserved(unescape(v.Value(p.src)), s, reserve)
			if v.HardLineBreak() {
				p.flush(true)
			} else if v.SoftLineBreak() {
				p.add(" ", s)
			}
		case *ast.String:
			p.add(string(v.Value), s)
		case *ast.Emphasis:
			if v.Level == 2 {
				s.bold = true
			} else {
				s.italic = true
			}
			p.inline(v, s)
		case *ext.Strikethrough:
			s.strike = true
			p.inline(v, s)
		case *ast.CodeSpan:
			var code strings.Builder
			for c := v.FirstChild(); c != nil; c = c.NextSibling() {
				code.Write(c.(*ast.Text).Value(p.src))
			}
			p.codeSpan(strings.ReplaceAll(code.String(), "\n", " "), s)
		case *ast.Link:
			s.link = true
			s.ink = p.theme.Link
			p.inline(n, s)
		case *ast.AutoLink:
			s.link = true
			s.ink = p.theme.Link
			p.add(string(v.Label(p.src)), s)
		case *ext.FootnoteLink:
			p.footnoteRef(v.Index, s)
		case *ext.FootnoteBacklink:
			// Static output uses matching reference numbers instead of navigation links.
			continue
		case *ext.TaskCheckBox:
			// Rendered in the list gutter so wrapped lines align with the label.
			// 复选框由列表统一绘制，确保换行后的文字与首行对齐。
			continue
		case *ast.Image:
			src := string(util.UnescapePunctuations(v.Destination))
			attr, _ := v.AttributeString("gmd-size")
			size, _ := attr.(imageSize)
			b, ok := p.picture(src, p.result.w, size)
			if ok {
				if n.PreviousSibling() == nil && n.NextSibling() == nil && p.align == ext.AlignNone {
					p.display(b)
				} else {
					p.put(b)
				}
			} else {
				s.ink = p.theme.MutedText
				p.add("[", s)
				p.inline(v, s)
				p.add("]", s)
			}
		case *extensionNode:
			p.extension(v, s)
		default:
			p.inline(v, s)
		}
	}
}
