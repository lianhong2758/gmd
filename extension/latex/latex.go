// Package latex renders a subset of LaTeX mathematics with native gmd blocks.
// latex 包使用 gmd 原生排版块渲染 LaTeX 数学公式子集。
package latex

import (
	"fmt"
	"strings"

	"github.com/lianhong2758/gmd"
)

// Extension handles inline, display and fenced math without global registration.
// Extension 按渲染器处理行内、独立和围栏公式。
type Extension struct{}

// New enables all supported formula syntaxes on one renderer.
// New 为当前渲染器启用所有支持的公式语法。
func New() Extension                  { return Extension{} }
func (Extension) Name() string        { return "latex" }
func (Extension) Languages() []string { return []string{"math", "latex"} }
func (Extension) Delimiters() []gmd.Delimiter {
	return []gmd.Delimiter{
		{Open: "$", Close: "$", CanOpen: func(after []byte) bool {
			return len(after) > 0 && after[0] > ' ' && after[0] != '$'
		}, CanClose: func(body, after []byte) bool {
			return len(body) > 0 && body[len(body)-1] > ' ' && (len(after) == 0 || after[0] < '0' || after[0] > '9')
		}},
		{Open: "\\(", Close: "\\)"},
	}
}
func (Extension) BlockDelimiters() []gmd.Delimiter {
	return []gmd.Delimiter{{Open: "$$", Close: "$$"}, {Open: "\\[", Close: "\\]"}}
}
func (Extension) RenderInline(c *gmd.RenderContext, src string) (*gmd.InlineBox, error) {
	return formula(c, src, false)
}
func (Extension) RenderBlock(c *gmd.RenderContext, src string) (*gmd.Block, error) {
	return formula(c, src, true)
}
func (e Extension) Render(c *gmd.RenderContext, src string) (*gmd.Block, error) {
	return e.RenderBlock(c, src)
}

type box = gmd.Block

func formula(c *gmd.RenderContext, src string, display bool) (*gmd.Block, error) {
	z := c.FontSize
	if display {
		z *= 1.24
	}
	m := texParser{RenderContext: c, input: []rune(strings.TrimSpace(src)), display: display}
	if len(m.input) > 4096 {
		m.bad("expression too long")
	}
	b := m.sequence(z, endInput)
	if m.problem == nil && b.Width <= 0 {
		m.bad("empty expression")
	}
	if m.problem != nil {
		return nil, fmt.Errorf("formula %.80q: %w", src, m.problem)
	}
	out := c.NewBlock(b.Width, b.Height)
	out.Baseline = b.Baseline
	out.PaddingY = z * .12
	out.Place(b, 0, 0)
	return out, nil
}
