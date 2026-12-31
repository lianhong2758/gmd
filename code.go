package gmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/lianhong2758/gmd/internal/highlight"
)

// Line ranges are one-based and refer to source lines, including blank lines.
func codeLines(info string, count int) (bool, []bool) {
	var numbers bool
	var marks []bool
	for i, field := range strings.Fields(info) {
		if i == 0 {
			continue
		}
		if field == "showLineNumbers" || field == "linenos=true" {
			numbers = true
			continue
		}
		if strings.HasPrefix(field, "hl_lines=[") && strings.HasSuffix(field, "]") {
			field = "{" + field[10:len(field)-1] + "}"
		}
		if !strings.HasPrefix(field, "{") || !strings.HasSuffix(field, "}") {
			continue
		}
		if marks == nil {
			marks = make([]bool, count+1)
		}
		for spec := range strings.SplitSeq(field[1:len(field)-1], ",") {
			first, last, ok := strings.Cut(spec, "-")
			a, err := strconv.Atoi(first)
			if err != nil || a < 1 || a > count {
				continue
			}
			b := a
			if ok {
				b, err = strconv.Atoi(last)
				if err != nil || b < a {
					continue
				}
			}
			for j := a; j <= min(b, count); j++ {
				marks[j] = true
			}
		}
	}
	return numbers, marks
}

func (l *layout) code(src, lang string, w float64, info string) box {
	t := l.theme
	s := style{size: t.BaseFontSize * .9, mono: true, ink: t.CodeText}
	if w-2*t.CodePaddingX < s.size {
		l.fail(fmt.Errorf("code column is too narrow"))
		return box{}
	}
	count := strings.Count(strings.TrimSuffix(src, "\n"), "\n") + 1
	numbers, marks := codeLines(info, count)
	gutter := 0.
	numStyle := s
	numStyle.ink = t.CodeLabel
	numStyle.size *= .85
	if numbers {
		gutter = l.textBox(strconv.Itoa(count), numStyle).w + s.size
		if w-2*t.CodePaddingX-gutter < s.size {
			numbers = false
			gutter = 0
		}
	}
	p := l.newFlow(w-2*t.CodePaddingX-gutter, s.size*t.CodeLineHeight)
	var starts []float64
	add := p.add
	if numbers || marks != nil {
		starts = append(starts, 0)
		add = func(text string, st style) {
			for part := range strings.SplitAfterSeq(text, "\n") {
				p.add(part, st)
				if strings.HasSuffix(part, "\n") {
					starts = append(starts, p.result.h)
				}
			}
		}
	}
	p.pre = true
	highlighted := false
	if lang != "" && t.Highlight != "none" {
		if lexer := l.lexers.Get(lang); lexer != nil {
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
					add(tok.Value, st)
				}
			} else {
				l.issue(err)
			}
		}
	}
	if !highlighted {
		add(src, s)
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
	for i, y := range starts {
		if i >= count || y >= content.h {
			break
		}
		end := content.h
		if i+1 < len(starts) {
			end = starts[i+1]
		}
		if marks != nil && marks[i+1] {
			b.rect(0, pad+offset+y, w, end-y, 0, highlightFill(t.CodeFill))
		}
		if numbers {
			num := l.textBox(strconv.Itoa(i+1), numStyle)
			b.place(num, t.CodePaddingX+gutter-s.size-num.w, pad+offset+y+(p.lineHeight-num.h)/2)
		}
	}
	b.place(content, t.CodePaddingX+gutter, pad+offset)
	return b
}
