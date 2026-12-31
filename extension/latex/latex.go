// Package latex renders a subset of LaTeX mathematics with native gmd blocks.
// latex 包使用 gmd 原生排版块渲染 LaTeX 数学公式子集。
package latex

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/caelyreth/untie"
	"github.com/caelyreth/untie/ir"
	"github.com/caelyreth/untie/render"
	"github.com/go-fonts/dejavu/dejavumathtexgyre"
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
	return []gmd.Delimiter{{Open: "$$", Close: "$$"}, {Open: "\\[", Close: "\\]", OwnLine: true}}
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

var renderer = sync.OnceValues(func() (*untie.Engine, error) {
	fonts, err := untie.LoadMathFont(dejavumathtexgyre.TTF)
	if err != nil {
		return nil, err
	}
	return untie.NewEngine(fonts, untie.Limits{})
})

func formula(c *gmd.RenderContext, src string, display bool) (*gmd.Block, error) {
	src = strings.TrimSpace(src)
	if src == "" || utf8.RuneCountInString(src) > 4096 {
		return nil, fmt.Errorf("expected 1 to 4096 formula characters")
	}
	r, err := renderer()
	if err != nil {
		return nil, err
	}
	z := c.FontSize
	mode := untie.Inline
	if display {
		z *= 1.24
		mode = untie.Display
	}
	box, err := layoutMath(r, src, mode, untie.Style{Size: float32(z)})
	if err != nil {
		return nil, fmt.Errorf("formula %.80q: %w", src, err)
	}
	if len(box.Diagnostics) > 0 {
		return nil, fmt.Errorf("formula %.80q: %v", src, box.Diagnostics[0])
	}
	bounds := box.Bounds()
	out := c.NewBlock(float64(bounds.Width), float64(bounds.Height))
	out.Baseline = -float64(bounds.Y)
	out.PaddingY = z * .12
	// Expose the whole formula once on its first glyph in SVG.
	label := strings.Join(strings.Fields(src), " ")
	err = render.Walk(box, func(cmd render.Command) error {
		ink := c.Theme.Math
		if cmd.Paint.HasExplicit {
			v := cmd.Paint.Explicit
			ink = fmt.Sprintf("#%02x%02x%02x", v.R, v.G, v.B)
		}
		if cmd.Kind == render.CommandRule {
			a := cmd.Rect
			out.DrawRect(gmd.Rect{X: float64(a.X - bounds.X), Y: float64(a.Y - bounds.Y), Width: float64(a.Width), Height: float64(a.Height), Color: ink})
			return nil
		}
		cmd.At.X -= bounds.X
		cmd.At.Y -= bounds.Y
		out.DrawPath(cmd.Path.Segments, cmd.At, cmd.Em, ink, label)
		label = ""
		return nil
	})
	return out, err
}

func layoutMath(engine *untie.Engine, src string, mode untie.Mode, style untie.Style) (*untie.Box, error) {
	expr := untie.ParseTeX(src, mode, untie.ParseOptions{})
	if ds := expr.Diagnostics(); len(ds) > 0 {
		return nil, ds[0]
	}
	// Avoid copying the syntax tree for ordinary formulas.
	if !strings.Contains(src, "\\hat") && !strings.Contains(src, "\\over") && !strings.Contains(src, "\\boxed") && !strings.Contains(src, "{cases}") {
		return engine.Layout(expr, style)
	}
	f, err := expr.RootSnapshot()
	if err != nil {
		return nil, err
	}
	ir.Walk(f.Root, func(n ir.Node) bool {
		switch a := n.(type) {
		case *ir.Table:
			if a.Role == ir.TableRoleCases && a.ColumnGap.IsZero() {
				a.ColumnGap, _ = ir.EmLength(.9)
			}
		case *ir.Box:
			if a.HasBorder && a.Padding == [4]ir.Length{} {
				v, _ := ir.EmLength(.25)
				a.Padding = [4]ir.Length{v, v, v, v}
			}
		case *ir.Accent:
			mark, ok := a.Accent.(*ir.Glyph)
			if !ok {
				return true
			}
			// DejaVu Math uses different vertical bearings for hats and
			// stretchable arrows. Reserve space before layout so enclosing
			// fractions, scripts and inline baselines include the mark.
			var pad float64
			switch mark.Text {
			case "^":
				pad = .17
			case "→", "←", "↔":
				if !a.Stretchy {
					return true
				}
				pad = .55
			default:
				return true
			}
			body := ir.NewBox(a.Body.NodeBase().Span, a.Body)
			body.Padding[0], _ = ir.EmLength(pad)
			a.Body = body
		}
		return true
	})
	return engine.LayoutFormulaContext(context.Background(), f, mode, style)
}
