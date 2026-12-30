package gmd

import (
	"strings"
	"unicode/utf8"

	"github.com/lianhong2758/gmd/internal/linebreak"
	"golang.org/x/image/font"
)

// Cache only short pieces, scoped to one layout. Appearance (e.g. Chroma
// color) does not affect the choice of font or the advance.
//
// 只在本次排版中缓存短片段的测量结果。颜色等外观属性不影响字体选择和文字宽度。
type measureKey struct {
	text          string
	size          float64
	mono, symbols bool
}

type metric struct {
	key         faceKey
	face        font.Face
	first, last rune
	width       float64
}

// A mixed-font or substituted piece takes the general textBox path.
//
// 片段包含多种字体或替代字符时，改用通用的 textBox 流程。
func (l *layout) measure(text string, s style) (metric, bool) {
	k := measureKey{text, s.size, s.mono, s.symbols}
	if m, ok := l.measures[k]; ok {
		return m, true
	}
	var m metric
	for i, r := range text {
		if r == '\ufe0f' || r == '\ufe0e' || r == '\u200d' || r == utf8.RuneError {
			return metric{}, false
		}
		f, ch := l.pick(r, s)
		if ch != r || (i != 0 && m.key.f != f) {
			return metric{}, false
		}
		if i == 0 {
			m.key = faceKey{f, s.size}
			m.face = m.key.get(l.faces)
			m.first = r
		}
		m.last = r
	}
	m.width = float64(font.MeasureString(m.face, text)) / 64
	if len(text) <= 64 && len(l.measures) < 4096 {
		l.measures[k] = m
	}
	return m, true
}

type pendingRun struct {
	style style
	metric
	text strings.Builder
}

// Commit at line, style, font and inline object boundaries only. The width
// already includes the same pair kerning as the final backend string.
//
// 只在换行、样式或字体改变、遇到行内对象时提交文本。宽度已计入与绘制后端一致的字偶间距。
func (p *flow) commit() {
	r := &p.run
	if r.text.Len() == 0 {
		return
	}
	m := r.face.Metrics()
	b := box{w: r.width, base: float64(m.Ascent) / 64, h: float64(m.Ascent+m.Descent) / 64}
	str := r.text.String()
	s := r.style
	if strings.TrimSpace(str) != "" {
		b.ops = []operation{{y: b.base, text: str, ink: s.ink, face: r.key, bold: s.bold, italic: s.italic}}
	}
	b.decorate(s)
	p.line = append(p.line, b)
	*r = pendingRun{}
}

func (p *flow) appendText(part string, s style, m metric) {
	r := &p.run
	join := r.key == m.key && r.style == s && (p.space == 0 || p.spaceStyle == s && p.spaceKey == m.key)
	extra := p.space
	if join {
		if p.space != 0 {
			extra += float64(m.face.Kern(r.last, ' ')+m.face.Kern(' ', m.first)) / 64
		} else {
			extra += float64(m.face.Kern(r.last, m.first)) / 64
		}
	}
	if p.used+extra+m.width > p.result.w+.001 {
		p.flush(false)
		join = false
	}
	if !join {
		p.commit()
		p.consumeSpace()
		r.style = s
		r.metric = m
		r.width = 0
	} else {
		if p.space != 0 {
			r.text.WriteByte(' ')
			p.space = 0
		}
		r.width += extra
		p.used += extra
	}
	r.text.WriteString(part)
	r.width += m.width
	r.last = m.last
	p.used += m.width
}

func (p *flow) add(text string, s style) {
	p.addReserved(text, s, 0)
}

// Keep the final word and its script on the same line when they fit together.
func (p *flow) addReserved(text string, s style, reserve float64) {
	for text != "" && p.err == nil {
		part, rest := linebreak.Next(text, false)
		text = rest
		switch part {
		case "\n":
			p.flush(true)
		case "\t":
			p.add("    ", s)
		default:
			if reserve > 0 && rest == "" && p.probe == nil && p.used > 0 {
				width := p.textBox(part, s).w + reserve
				if width <= p.result.w && p.used+p.space+width > p.result.w+.001 {
					p.flush(false)
				}
			}
			p.addPiece(part, s, false)
		}
	}
}

func (p *flow) addPiece(part string, s style, split bool) {
	m, ok := p.measure(part, s)
	if !p.pre && !s.code && part == " " && ok {
		p.space = m.width
		p.spaceStyle = s
		p.spaceKey = m.key
		return
	}
	if p.probe != nil {
		if !ok {
			m.width = p.textBox(part, s).w
		}
		p.demand(m.width)
		return
	}
	if ok && m.width <= p.result.w {
		p.appendText(part, s, m)
		return
	}
	var b box
	if !ok {
		b = p.textBox(part, s)
		if b.w <= p.result.w {
			p.put(b)
			return
		}
	}
	// Never split a base character from its combining marks. If just one
	// cluster exceeds the available width, put scales the entire box.
	// 不拆开基础字符和组合标记。单个组合仍然过宽时，由 put 等比缩小整个排版盒。
	if !split {
		if first, tail := linebreak.Next(part, true); tail != "" {
			p.addPiece(first, s, true)
			for tail != "" && p.err == nil {
				first, tail = linebreak.Next(tail, true)
				p.addPiece(first, s, true)
			}
			return
		}
	}
	if ok {
		b = p.textBox(part, s)
	}
	p.put(b)
}
