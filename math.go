package gmd

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"golang.org/x/image/font"
)

// Goldmark sees math as an opaque inline node, so underscores and asterisks
// inside TeX are not interpreted as Markdown emphasis.
//
// 将公式整体交给数学解析器，避免 Goldmark 把 TeX 中的下划线和星号当作强调标记。
type mathNode struct {
	ast.BaseInline
	expr     string
	display  bool
	measured *box // only set by the table width pass / 仅在估算表格列宽时设置
}

var kindMath = ast.NewNodeKind("Math")

func (*mathNode) Kind() ast.NodeKind { return kindMath }

func (n *mathNode) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, map[string]string{"expr": n.expr}, nil)
}

type mathParser struct{}

func (mathParser) Trigger() []byte { return []byte{'$', '\\'} }

func (mathParser) Parse(_ ast.Node, r text.Reader, _ parser.Context) ast.Node {
	line, _ := r.PeekLine()
	end := "$"
	display := false
	switch {
	case bytes.HasPrefix(line, []byte("$$")):
		end = "$$"
		display = true
	case bytes.HasPrefix(line, []byte(`\[`)):
		end = `\]`
		display = true
	case bytes.HasPrefix(line, []byte(`\(`)):
		end = `\)`
	case len(line) < 2 || line[0] != '$' || line[1] == ' ' || line[1] == '\n':
		return nil
	}
	ln, pos := r.Position()
	r.Advance(len(end))
	var b strings.Builder
	for b.Len() < 16384 {
		line, _ = r.PeekLine()
		if len(line) == 0 {
			break
		}
		for i := 0; i < len(line); i++ {
			if bytes.HasPrefix(line[i:], []byte(end)) {
				if end == "$" && (i == 0 || line[i-1] == ' ' || i+1 < len(line) && line[i+1] >= '0' && line[i+1] <= '9') {
					continue
				}
				b.Write(line[:i])
				r.Advance(i + len(end))
				return &mathNode{expr: strings.TrimSpace(b.String()), display: display}
			}
			if line[i] == '\\' {
				i++
			}
		}
		if !display {
			break
		}
		b.Write(line)
		r.AdvanceLine()
	}
	r.SetPosition(ln, pos)
	return nil
}

func (p *flow) math(n *mathNode, s style) {
	z := s.size
	if n.display {
		z *= 1.24
	}
	var b box
	if n.measured != nil {
		b = *n.measured
	} else {
		b = p.formula(n.expr, n.display, z)
		if p.probe != nil {
			measured := b
			n.measured = &measured
		}
	}
	if b.w <= 0 {
		if p.err == nil {
			p.codeSpan(strings.ReplaceAll(n.expr, "\n", " "), s)
		}
		return
	}
	if b.w > p.result.w {
		b.scale(p.result.w / b.w)
	}
	padded := box{w: b.w, base: b.base + z*.12, h: b.h + z*.24}
	padded.place(b, 0, z*.12)
	b = padded
	if n.display {
		p.display(b)
	} else {
		p.put(b)
	}
}

func (p *flow) formula(expr string, display bool, z float64) box {
	m := texParser{layout: p.layout, input: []rune(strings.TrimSpace(expr)), display: display}
	if len(m.input) > 4096 {
		m.bad("expression too long")
	}
	b := m.sequence(z, endInput)
	if m.problem != nil || b.w <= 0 {
		if m.problem == nil {
			m.bad("empty expression")
		}
		p.issue(fmt.Errorf("formula %.80q: %w", expr, m.problem))
		return box{}
	}
	return b
}

// A small TeX math grammar. Each production returns a box with a baseline;
// unsupported macros are reported instead of silently dropping content.
//
// 只解析 TeX 数学语法的子集。每条语法规则生成带基线的排版盒，遇到不支持的宏会报错而非丢弃内容。
type texParser struct {
	*layout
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
				if sup.w != 0 {
					return m.bad("double superscript")
				}
				sup = script
			} else {
				if sub.w != 0 {
					return m.bad("double subscript")
				}
				sub = script
			}
		}
		if sup.w+sub.w > 0 {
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
		b.base = max(b.base, a.base)
		down = max(down, a.h-a.base)
	}
	b.h = b.base + down
	for _, a := range parts {
		b.place(a, b.w, b.base-a.base)
		b.w += a.w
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
		return fraction(top, bottom, z, m.theme.Math)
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
		return m.textBox(m.literal(), style{size: z, ink: m.theme.Math, formula: true, bold: name == "mathbf", italic: name == "mathit"})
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
		return horizontal(m.glyph(name, z, false), box{w: .12 * z})
	case "quad":
		return box{w: z}
	case "qquad":
		return box{w: 2 * z}
	case ",", ";", ":", " ":
		return box{w: .2 * z}
	case "!":
		return box{w: -.1 * z}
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
		gap := box{w: z * .15}
		return horizontal(gap, a, gap)
	}
	return a
}

// Use ink bounds for math rather than the large ascender of the full math font.
//
// 按字形实际绘制范围计算公式高度，避免数学字体较大的上升高度撑高整行。
func (m *texParser) glyph(str string, z float64, italic bool) box {
	a := m.textBox(str, style{size: z, ink: m.theme.Math, formula: true, italic: italic})
	var up, down float64
	for _, op := range a.ops {
		bb, _ := font.BoundString(op.face.get(m.faces), op.text)
		up = max(up, -float64(bb.Min.Y)/64)
		down = max(down, float64(bb.Max.Y)/64)
	}
	a.h = up + down
	a.base = up
	for i := range a.ops {
		a.ops[i].y = up
	}
	if italic {
		a.w += .06 * z
	}
	return a
}
