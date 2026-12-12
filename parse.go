package gmd

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	ext "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/util"
)

// flow builds a line from baseline-aligned boxes. A tall formula or image
// changes this line's ascent/descent only. Tables reuse the same line breaker.
type flow struct {
	*layout
	result                  box
	line                    []box
	used, space, lineHeight float64
	align                   ext.Alignment
	pre                     bool
}

func (l *layout) newFlow(width, height float64) *flow {
	return &flow{layout: l, result: box{w: width}, lineHeight: height, align: ext.AlignNone}
}

func (p *flow) flush(force bool) {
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
	if p.align == ext.AlignCenter {
		x = (p.result.w - p.used) / 2
	} else if p.align == ext.AlignRight {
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
	if b.w > p.result.w+.001 {
		b.scale(p.result.w / b.w)
	}
	if p.used+p.space+b.w > p.result.w+.001 {
		p.flush(false)
	}
	if p.space > 0 && p.used > 0 {
		p.line = append(p.line, box{w: p.space})
		p.used += p.space
	}
	p.space = 0
	p.line = append(p.line, b)
	p.used += b.w
}

func (p *flow) display(b box) {
	p.flush(false)
	p.result.place(b, (p.result.w-b.w)/2, p.result.h)
	p.result.h += b.h
	p.checkHeight(p.result.h)
}

var pieces = regexp.MustCompile(`[a-zA-Z0-9_]+|\n|.\p{M}*`)

func (p *flow) add(t string, s style) {
	t = strings.ReplaceAll(t, "\t", "    ")
	for _, part := range pieces.FindAllString(t, -1) {
		if p.err != nil {
			return
		}
		if part == "\n" {
			p.flush(true)
			continue
		}
		if !p.pre && !s.code && part == " " {
			p.space = p.textBox(" ", s).w
			continue
		}
		b := p.textBox(part, s)
		if b.w > p.result.w && utf8.RuneCountInString(part) > 1 {
			for _, r := range part {
				if p.err != nil {
					return
				}
				p.put(p.textBox(string(r), s))
			}
			continue
		}
		p.put(b)
	}
}

func (p *flow) codeSpan(t string, s style) {
	s.code = true
	s.mono = true
	s.ink = p.theme.InlineText
	s.size *= .91
	px, py := p.theme.InlineCodePaddingX, p.theme.InlineCodePaddingY
	content := p.textBox(t, s)
	px = min(px, max(0, (p.result.w-s.size)/2))
	if content.w+2*px > p.result.w { // Reflow long code spans inside a single padded box.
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
		case *ast.Text:
			p.add(unescape(v.Value(p.src)), s)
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
		case *ext.TaskCheckBox:
			if v.IsChecked {
				p.add("[x] ", s)
			} else {
				p.add("[ ] ", s)
			}
		case *ast.Image:
			src := string(util.UnescapePunctuations(v.Destination))
			b, ok := p.picture(src, p.result.w)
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
		case *mathNode:
			p.math(v.expr, v.display, s)
		default:
			p.inline(v, s)
		}
	}
}
