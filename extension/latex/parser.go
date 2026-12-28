package latex

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/lianhong2758/gmd"
)

// A small TeX math grammar. Each production returns a box with a baseline;
// unsupported macros are reported instead of silently dropping content.
//
// 只解析 TeX 数学语法的子集。每条语法规则生成带基线的排版盒，遇到不支持的宏会报错而非丢弃内容。
type texParser struct {
	*gmd.RenderContext
	input    []rune
	i, depth int
	display  bool
	problem  error
}

func (m *texParser) bad(msg string) box {
	if m.problem == nil {
		m.problem = fmt.Errorf("%s at rune %d", msg, m.i)
	}
	return box{}
}

func (m *texParser) peek() rune {
	for m.i < len(m.input) && unicode.IsSpace(m.input[m.i]) {
		m.i++
	}
	if m.i == len(m.input) {
		return 0
	}
	return m.input[m.i]
}

type terminator int

const (
	endInput terminator = iota
	endBrace
	endCell
	endFence
)

func (m *texParser) at(prefix string) bool {
	for j, c := range []rune(prefix) {
		if m.i+j >= len(m.input) || m.input[m.i+j] != c {
			return false
		}
	}
	return true
}

func (m *texParser) sequence(z float64, stop terminator) box {
	var parts []box
	for m.problem == nil {
		c := m.peek()
		if c == 0 {
			if stop == endBrace {
				return m.bad("missing }")
			}
			break
		}
		if c == '}' {
			if stop != endBrace {
				return m.bad("unexpected }")
			}
			m.i++
			break
		}
		if stop == endCell && (c == '&' || m.at(`\\`) || m.at(`\end{`)) {
			break
		}
		if stop == endFence && m.at(`\right`) {
			break
		}
		start := m.i
		atom := m.atom(z)
		name := string(m.input[start:m.i])
		var sup, sub box
		for m.problem == nil && (m.peek() == '^' || m.peek() == '_') {
			op := m.input[m.i]
			m.i++
			script := m.atom(z * .7)
			if op == '^' {
				if sup.Width != 0 {
					return m.bad("double superscript")
				}
				sup = script
			} else {
				if sub.Width != 0 {
					return m.bad("double subscript")
				}
				sub = script
			}
		}
		if sup.Width+sub.Width > 0 {
			limits := m.display && (name == `\sum` || name == `\prod` || name == `\lim`)
			atom = scripts(atom, sup, sub, z, limits)
		}
		parts = append(parts, atom)
	}
	return horizontal(parts...)
}

func horizontal(parts ...box) box {
	var b box
	var down float64
	for _, a := range parts {
		b.Baseline = max(b.Baseline, a.Baseline)
		down = max(down, a.Height-a.Baseline)
	}
	b.Height = b.Baseline + down
	for _, a := range parts {
		b.Place(a, b.Width, b.Baseline-a.Baseline)
		b.Width += a.Width
	}
	return b
}

func (m *texParser) literal() string {
	if m.peek() != '{' {
		m.bad("expected braced text")
		return ""
	}
	m.i++
	start := m.i
	for m.i < len(m.input) && m.input[m.i] != '}' {
		m.i++
	}
	if m.i == len(m.input) {
		m.bad("missing }")
		return ""
	}
	m.i++
	return string(m.input[start : m.i-1])
}

func (m *texParser) atom(z float64) box {
	if m.problem != nil {
		return box{}
	}
	if m.depth >= 48 {
		return m.bad("nesting too deep")
	}
	m.depth++
	defer func() { m.depth-- }()
	c := m.peek()
	if c == 0 || c == '}' || c == '^' || c == '_' {
		return m.bad("expected argument")
	}
	m.i++
	if c == '{' {
		return m.sequence(z, endBrace)
	}
	if c != '\\' {
		if c == '-' {
			c = '−'
		}
		return m.symbol(string(c), z, unicode.IsLetter(c))
	}
	start := m.i
	for m.i < len(m.input) && unicode.IsLetter(m.input[m.i]) {
		m.i++
	}
	if start == m.i {
		if start == len(m.input) {
			return m.bad("missing macro")
		}
		m.i++
	}
	name := string(m.input[start:m.i])
	switch name {
	case "frac", "dfrac", "tfrac":
		k := .85
		if name == "dfrac" {
			k = 1
		}
		if name == "tfrac" {
			k = .7
		}
		top := m.atom(k * z)
		bottom := m.atom(k * z)
		return fraction(top, bottom, z, m.Theme.Math)
	case "sqrt":
		var index box
		if m.peek() == '[' {
			m.i++
			start := m.i
			for m.i < len(m.input) && m.input[m.i] != ']' {
				m.i++
			}
			if m.i == len(m.input) {
				return m.bad("missing ]")
			}
			index = m.glyph(string(m.input[start:m.i]), z*.55, false)
			m.i++
		}
		return m.radical(m.atom(z), index, z)
	case "text", "mathrm", "operatorname", "mathbf", "mathit":
		return *m.TextBox(m.literal(), gmd.TextStyle{Size: z, Color: m.Theme.Math, Symbols: true, Bold: name == "mathbf", Italic: name == "mathit"})
	case "overline", "bar", "underline", "vec", "hat":
		return m.accent(name, m.atom(z), z)
	case "begin":
		return m.environment(m.literal(), z)
	case "left":
		left := m.delimiter(z)
		inner := m.sequence(z, endFence)
		if !m.at(`\right`) {
			return m.bad("missing right delimiter")
		}
		m.i += 6
		return surround(left, inner, m.delimiter(z))
	case "mathbb":
		text := m.literal()
		glyph, ok := map[string]string{"R": "ℝ", "N": "ℕ", "Z": "ℤ", "Q": "ℚ", "C": "ℂ", "P": "ℙ", "H": "ℍ"}[text]
		if !ok {
			return m.bad("unsupported double-struck letter")
		}
		return m.glyph(glyph, z, false)
	case "displaystyle", "limits":
		return box{}
	case "sin", "cos", "tan", "cot", "exp", "log", "ln", "lim", "max", "min", "det", "arctan":
		return horizontal(m.glyph(name, z, false), box{Width: .12 * z})
	case "quad":
		return box{Width: z}
	case "qquad":
		return box{Width: 2 * z}
	case ",", ";", ":", " ":
		return box{Width: .2 * z}
	case "!":
		return box{Width: -.1 * z}
	case "{", "}", "%", "#", "$", "_", "&", "|":
		return m.glyph(name, z, false)
	}
	if val, ok := symbols[name]; ok {
		if m.display && (name == "sum" || name == "prod" || name == "int" || name == "oint") {
			z *= 1.35
		}
		return m.symbol(val, z, false)
	}
	return m.bad("unsupported macro " + name)
}

func (m *texParser) symbol(str string, z float64, italic bool) box {
	a := m.glyph(str, z, italic)
	if strings.Contains("=+−<>≈≠≤≥∈→⇒±×÷·∝∼∩∪", str) {
		gap := box{Width: z * .15}
		return horizontal(gap, a, gap)
	}
	return a
}

// Use ink bounds for math rather than the large ascender of the full math font.
//
// 按字形实际绘制范围计算公式高度，避免数学字体较大的上升高度撑高整行。
func (m *texParser) glyph(str string, z float64, italic bool) box {
	a := m.TextBox(str, gmd.TextStyle{Size: z, Color: m.Theme.Math, Symbols: true, Italic: italic, InkBounds: true})
	if italic {
		a.Width += .06 * z
	}
	return *a
}
