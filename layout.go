package gmd

import (
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"
	ext "github.com/yuin/goldmark/extension/ast"
)

// Lay out child blocks at the available width. Each nested list or quote
// reserves its own indentation before recursion.
//
// 按可用宽度排版子块。递归处理列表和引用前，先扣除当前层的缩进。
func (l *layout) blocks(parent ast.Node, w float64, depth int) box {
	out := box{w: w}
	t := l.theme
	if depth > 64 || w < t.BaseFontSize*2 {
		l.fail(fmt.Errorf("nesting too deep for page width"))
		return out
	}
	for n := parent.FirstChild(); n != nil && l.err == nil; n = n.NextSibling() {
		var b box
		gap := t.BlockGap
		s := l.body()
		switch v := n.(type) {
		case *ast.Paragraph, *ast.TextBlock, *ast.Heading:
			if h, ok := v.(*ast.Heading); ok {
				s.bold = true
				s.size *= t.HeadingScale[h.Level-1]
			} else {
				gap = t.ParagraphGap
			}
			p := l.newFlow(w, s.size*t.BaseLineHeight)
			p.inline(n, s)
			b = p.finish()
		case *displayNode:
			gap = t.ParagraphGap
			p := l.newFlow(w, s.size*t.BaseLineHeight)
			p.displayExtension(v, s)
			b = p.finish()
		case *ast.Blockquote:
			dx := t.QuotePaddingX + t.QuoteBarWidth
			child := l.blocks(v, w-dx-t.QuotePaddingX, depth+1)
			b.h = child.h + 2*t.QuotePaddingY
			b.rect(0, 0, w, b.h, t.Radius, t.QuoteFill)
			b.rect(0, 0, t.QuoteBarWidth, b.h, t.QuoteBarWidth/2, t.QuoteBar)
			b.place(child, dx, t.QuotePaddingY)
		case *ast.List:
			marker := func(i int) string {
				if v.IsOrdered() {
					return fmt.Sprintf("%d%c", v.Start+i, v.Marker)
				}
				return "•"
			}
			s.ink = t.Link
			s.bold = true
			indent := max(t.ListIndent, l.textBox(marker(n.ChildCount()-1), s).w+s.size*.45)
			i := 0
			for item := n.FirstChild(); item != nil && l.err == nil; item = item.NextSibling() {
				if i > 0 {
					b.h += t.ListItemGap
					if !v.IsTight {
						b.h += t.ParagraphGap / 2
					}
				}
				mark := l.textBox(marker(i), s)
				child := l.blocks(item, w-indent, depth+1)
				y := (s.size*t.BaseLineHeight - mark.h) / 2
				if child.base > 0 {
					y = max(0, child.base-mark.base)
				}
				b.place(mark, 0, b.h+y)
				b.place(child, indent, b.h)
				b.h += max(s.size*t.BaseLineHeight, child.h)
				i++
				l.checkHeight(b.h)
			}
		case *ast.ThematicBreak:
			b.h = 2
			b.rect(0, 0, w, b.h, 0, t.Rule)
		case *ast.CodeBlock, *ast.FencedCodeBlock:
			lang := ""
			if fence, ok := v.(*ast.FencedCodeBlock); ok {
				lang = strings.ToLower(string(fence.Language(l.src)))
			}
			var raw strings.Builder
			for i := 0; i < n.Lines().Len(); i++ {
				seg := n.Lines().At(i)
				raw.Write(seg.Value(l.src))
			}
			if handler := l.extensions.fences[lang]; handler != nil {
				start := 0
				if n.Lines().Len() > 0 {
					start = n.Lines().At(0).Start
				}
				b = l.extended(handler, lang, raw.String(), w, start)
			} else {
				b = l.code(raw.String(), lang, w)
			}
		case *ext.Table:
			b = l.table(v, w)
		default:
			continue
		}
		if b.h == 0 {
			continue
		}
		if out.h > 0 {
			if _, item := parent.(*ast.ListItem); item {
				gap = t.ListItemGap
			}
			out.h += gap
		} else {
			out.base = b.base
		}
		out.place(b, 0, out.h)
		out.h += b.h
		l.checkHeight(out.h)
	}
	return out
}
