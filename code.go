package gmd

import (
	"fmt"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/lianhong2758/gmd/internal/highlight"
)

func (l *layout) code(src, lang string, w float64) box {
	t := l.theme
	s := style{size: t.BaseFontSize * .9, mono: true, ink: t.CodeText}
	if w-2*t.CodePaddingX < s.size {
		l.fail(fmt.Errorf("code column is too narrow"))
		return box{}
	}
	p := l.newFlow(w-2*t.CodePaddingX, s.size*t.CodeLineHeight)
	p.pre = true
	highlighted := false
	if lang != "" && t.Highlight != "none" {
		if lexer := lexers.Get(lang); lexer != nil {
			// Tokenize before wrapping so multiline strings and comments keep their style.
			// 先对整个代码块分词再折行，保留跨行字符串和注释的高亮样式。
			iter, err := chroma.Coalesce(lexer).Tokenise(nil, src)
			if err == nil {
				palette := highlight.Get(t.Highlight)
				highlighted = true
				for tok := iter(); tok != chroma.EOF && l.err == nil; tok = iter() {
					st := s
					entry := palette.Get(tok.Type)
					if entry.Colour.IsSet() && entry.Colour != palette.Get(chroma.Text).Colour {
						st.ink = entry.Colour.String()
					}
					st.bold = entry.Bold == chroma.Yes
					st.italic = entry.Italic == chroma.Yes
					p.add(tok.Value, st)
				}
			} else {
				l.issue(err)
			}
		}
	}
	if !highlighted {
		p.add(src, s)
	}
	content := p.finish()
	pad := t.CodePaddingY
	var label box
	offset := 0.
	if lang != "" {
		s.ink = t.CodeLabel
		s.bold = true
		s.size *= .78
		label = l.textBox(strings.ToUpper(lang), s)
		if label.w <= content.w {
			offset = label.h + pad*.5
		} else {
			label = box{}
		}
	}
	b := box{w: w, h: max(content.h, p.lineHeight) + 2*pad + offset}
	b.rect(0, 0, w, b.h, t.Radius, t.CodeFill)
	b.place(label, t.CodePaddingX, pad)
	b.place(content, t.CodePaddingX, pad+offset)
	return b
}
