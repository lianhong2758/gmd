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
	return l.blockRange(parent, parent.FirstChild(), nil, w, depth)
}

func (l *layout) blockRange(parent, first, stop ast.Node, w float64, depth int) box {
	out := box{w: w}
	t := l.theme
	if depth > 64 || w < t.BaseFontSize*2 {
		l.fail(fmt.Errorf("nesting too deep for page width"))
		return out
	}
	for n := first; n != stop && n != nil && l.err == nil; n = n.NextSibling() {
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
			switch l.align {
			case "center":
				p.align = ext.AlignCenter
			case "right":
				p.align = ext.AlignRight
			}
			p.inline(n, s)
			b = p.finish()
		case *containerMarker:
			b = l.container(v, w, depth)
		case *displayNode:
			gap = t.ParagraphGap
			p := l.newFlow(w, s.size*t.BaseLineHeight)
			p.displayExtension(v, s)
			b = p.finish()
		case *ext.DefinitionList:
			b = l.definitionList(v, w, depth)
		case *ext.FootnoteList:
			b = l.footnotes(v, w, depth)
		case *ast.Blockquote:
			if alert, ok := l.alertMarker(v); ok {
				b = l.alert(v, alert, w, depth)
				break
			}
			dx := t.QuotePaddingX + t.QuoteBarWidth
			child := l.blocks(v, w-dx-t.QuotePaddingX, depth+1)
			b.h = child.h + 2*t.QuotePaddingY
			b.rect(0, 0, w, b.h, t.Radius, t.QuoteFill)
			b.rect(0, 0, t.QuoteBarWidth, b.h, t.QuoteBarWidth/2, t.QuoteBar)
			b.place(child, dx, t.QuotePaddingY)
		case *ast.List:
			b = l.list(v, w, depth)
		case *ast.ThematicBreak:
			b.h = 2
			b.rect(0, 0, w, b.h, 0, t.Rule)
		case *ast.CodeBlock, *ast.FencedCodeBlock:
			lang, info := "", ""
			if fence, ok := v.(*ast.FencedCodeBlock); ok {
				lang = strings.ToLower(string(fence.Language(l.src)))
				if fence.Info != nil {
					info = string(fence.Info.Value(l.src))
				}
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
				b = l.code(raw.String(), lang, w, info)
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
