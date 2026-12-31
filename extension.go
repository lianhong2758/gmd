package gmd

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Extension implements one or more of FenceExtension, InlineExtension, ContainerExtension and
// BlockExtension. New validates capabilities and concurrent layouts may share them.
// 扩展实现围栏、行内、容器和独立块接口中的一个或多个，New 校验能力，排版可并发调用。
type Extension interface{ Name() string }

// FenceExtension handles named fenced blocks.
// 围栏扩展处理带语言标识的代码块。
type FenceExtension interface {
	Extension
	Languages() []string
	Render(ctx *RenderContext, source string) (*Block, error)
}

// DirectedExtension shares a fence by declaring distinct opening keywords.
// Return nil for a language that should remain exclusive.
// DirectedExtension 用不同的首行关键字共享围栏，独占的语言返回 nil。
type DirectedExtension interface {
	FenceExtension
	Directives(language string) []string
}

type fenceGroup struct {
	language string
	handlers map[string]FenceExtension
}

func (g *fenceGroup) Name() string        { return g.language }
func (g *fenceGroup) Languages() []string { return []string{g.language} }
func (g *fenceGroup) Render(ctx *RenderContext, src string) (*Block, error) {
	for line := range strings.Lines(src) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		key, _, _ := strings.Cut(line, ";")
		if fields := strings.Fields(key); len(fields) > 0 {
			if handler := g.handlers[fields[0]]; handler != nil {
				return handler.Render(ctx, src)
			}
		}
		break
	}
	return nil, fmt.Errorf("unsupported or missing %s directive", g.language)
}

func (reg *extensionRegistry) addFences(ext FenceExtension) error {
	names := ext.Languages()
	if len(names) == 0 {
		return fmt.Errorf("gmd: extension has no languages")
	}
	if reg.fences == nil {
		reg.fences = make(map[string]FenceExtension)
	}
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))
		if len(strings.Fields(name)) != 1 {
			return fmt.Errorf("gmd: invalid extension language %q", name)
		}
		var keys []string
		if directed, ok := ext.(DirectedExtension); ok {
			keys = directed.Directives(name)
		}
		if len(keys) == 0 {
			if reg.fences[name] != nil {
				return fmt.Errorf("gmd: duplicate extension language %q", name)
			}
			reg.fences[name] = ext
			continue
		}
		if reg.fences[name] == nil {
			reg.fences[name] = &fenceGroup{name, make(map[string]FenceExtension)}
		}
		group, ok := reg.fences[name].(*fenceGroup)
		if !ok {
			return fmt.Errorf("gmd: duplicate extension language %q", name)
		}
		for _, key := range keys {
			if len(strings.Fields(key)) != 1 || strings.TrimSpace(key) != key || group.handlers[key] != nil {
				return fmt.Errorf("gmd: invalid or duplicate %s directive %q", name, key)
			}
			group.handlers[key] = ext
		}
	}
	return nil
}

// RenderContext is valid only during Render. Width excludes enclosing margins.
// RenderContext 只在 Render 内有效，宽度已扣除外层缩进和边距。
type RenderContext struct {
	Width, FontSize float64
	Theme           Theme
	l               *layout
	sourceStart     int
	sourceOffset    int
}

// InlineBox shares the drawing API of Block. Baseline is measured from the top.
// InlineBox 与 Block 共用绘制方法，基线从顶部向下计算。
type InlineBox = Block

// Block records local drawing commands during rendering. Coordinates start at the top left.
// Block 记录扩展的绘制操作，使用左上角为原点的局部坐标。
type Block struct {
	Width, Height, Baseline float64
	// PaddingY is applied above and below the result after fitting to width.
	// 按可用宽度缩放后为最终结果增加上下内边距。
	PaddingY float64
	ctx      *RenderContext
	content  drawing
	err      error
}

func (c *RenderContext) NewBlock(width, height float64) *Block {
	return &Block{ctx: c, Width: width, Height: height}
}

func validSize(v float64) bool { return v > 0 && v <= 1e6 }

func (c *RenderContext) MeasureText(text string, size float64) (width, height float64) {
	if !(size >= 1 && size <= 1024) {
		return 0, 0
	}
	if text == "" {
		return 0, 0
	}
	if m, ok := c.l.measure(text, style{size: size}); ok {
		metrics := m.face.Metrics()
		return m.width, float64(metrics.Ascent+metrics.Descent) / 64
	}
	b := c.l.textBox(text, style{size: size})
	return b.w, b.h
}

func (b *Block) valid(color string, values ...float64) bool {
	if b.err != nil {
		return false
	}
	if len(color) != 7 || color[0] != '#' {
		b.err = fmt.Errorf("invalid color %q", color)
		return false
	}
	if _, err := strconv.ParseUint(color[1:], 16, 24); err != nil {
		b.err = err
		return false
	}
	return b.coordinates(values...)
}

func (b *Block) coordinates(values ...float64) bool {
	for _, v := range values {
		if !(math.Abs(v) <= 1e6) {
			b.err = fmt.Errorf("invalid coordinate %v", v)
			return false
		}
	}
	return true
}

func (b *Block) DrawText(x, y float64, text string, size float64, color string) {
	if !b.valid(color, x, y) {
		return
	}
	if !(size >= 1 && size <= 1024) {
		b.err = fmt.Errorf("invalid text size")
		return
	}
	b.content.place(b.ctx.l.textBox(text, style{size: size, ink: color}).drawing, x, y)
}

func (b *Block) DrawRect(r Rect) {
	if b.valid(r.Color, r.X, r.Y, r.Width, r.Height, r.Radius) {
		b.content.rect(r.X, r.Y, r.Width, r.Height, r.Radius, r.Color)
	}
}

func (b *Block) DrawImage(o ImageOp) {
	if o.Source == nil || !validSize(o.Width) || !validSize(o.Height) || !b.coordinates(o.X, o.Y) {
		b.err = fmt.Errorf("invalid image")
		return
	}
	b.content.ops = append(b.content.ops, operation{x: o.X, y: o.Y, w: o.Width, h: o.Height, img: o.Source})
}

func (b *Block) DrawPolygon(points []Point, color string) {
	if len(points) < 3 || len(points) > 4096 {
		b.err = fmt.Errorf("invalid polygon size")
		return
	}
	if !b.valid(color) {
		return
	}
	for _, p := range points {
		if !b.coordinates(p.X, p.Y) {
			return
		}
	}
	b.content.ops = append(b.content.ops, operation{points: append([]Point(nil), points...), ink: color})
}

func (b *Block) DrawLine(a, z Point, width float64, color string) {
	d := math.Hypot(z.X-a.X, z.Y-a.Y)
	if d == 0 {
		return
	}
	if !validSize(width) {
		b.err = fmt.Errorf("invalid line width")
		return
	}
	x, y := (z.Y-a.Y)*width/(2*d), (a.X-z.X)*width/(2*d)
	b.DrawPolygon([]Point{{a.X + x, a.Y + y}, {z.X + x, z.Y + y}, {z.X - x, z.Y - y}, {a.X - x, a.Y - y}}, color)
}

// DrawEllipse fills the ellipse inscribed in the given rectangle.
// 绘制指定矩形的内切椭圆。
func (b *Block) DrawEllipse(r Rect) {
	var pts [96]Point
	for i := range pts {
		s, c := math.Sincos(2 * math.Pi * float64(i) / float64(len(pts)))
		pts[i] = Point{r.X + (1+c)*r.Width/2, r.Y + (1+s)*r.Height/2}
	}
	b.DrawPolygon(pts[:], r.Color)
}

// SourceLine maps a one-based fence line to its Markdown line.
func (c *RenderContext) SourceLine(line int) int {
	if c.l == nil {
		return line
	}
	if c.sourceStart > 0 {
		c.sourceOffset = bytes.Count(c.l.src[:c.sourceStart], []byte("\n"))
		c.sourceStart = 0
	}
	return line + c.sourceOffset
}

// Warn reports a recoverable rendering problem through Options.Warn or Strict.
func (c *RenderContext) Warn(err error) {
	if c.l != nil && err != nil {
		c.l.issue(err)
	}
}

func (l *layout) extended(ext FenceExtension, lang, src string, w float64, start int) box {
	c := &RenderContext{Width: w, FontSize: l.theme.BaseFontSize, Theme: l.theme, l: l, sourceStart: start}
	raw, err := c.unpack(ext.Render(c, src))
	if err == nil {
		b := raw.fit(w)
		placed := box{w: w, h: b.h}
		placed.place(b, (w-b.w)/2, 0)
		return placed
	}
	l.issue(fmt.Errorf("gmd: %s: %w", lang, err))
	if l.err != nil {
		return box{}
	}
	return l.code(src, lang, w, "")
}
