package gmd

import (
	"fmt"
	"math"

	"golang.org/x/image/font"
)

// TextStyle controls a measured text fragment. InkBounds uses the actual
// glyph extents instead of the full font ascent and descent.
// TextStyle 控制文字片段，InkBounds 采用实际字形边界计算基线和高度。
type TextStyle struct {
	Size                                   float64
	Color                                  string
	Bold, Italic, Mono, Symbols, InkBounds bool
}

func (c *RenderContext) TextBox(text string, s TextStyle) *Block {
	b := c.NewBlock(0, 0)
	if s.Color == "" {
		s.Color = c.Theme.Text
	}
	if !b.valid(s.Color) {
		return b
	}
	if !(s.Size > 0 && s.Size <= 4096) {
		b.err = fmt.Errorf("invalid text size")
		return b
	}
	raw := c.l.textBox(text, style{size: s.Size, ink: s.Color, bold: s.Bold, italic: s.Italic, mono: s.Mono, symbols: s.Symbols})
	if s.InkBounds {
		var up, down float64
		for _, op := range raw.ops {
			bb, _ := font.BoundString(op.face.get(c.l.faces), op.text)
			up = max(up, -float64(bb.Min.Y)/64)
			down = max(down, float64(bb.Max.Y)/64)
		}
		raw.h, raw.base = up+down, up
		for i := range raw.ops {
			raw.ops[i].y = up
		}
	}
	b.content = raw.drawing
	b.Width, b.Height, b.Baseline = raw.w, raw.h, raw.base
	return b
}

// Place snapshots a child at local coordinates. Size and baseline are explicit.
// 按局部坐标放置子块，父块的尺寸和基线由扩展设置。
func (b *Block) Place(child Block, x, y float64) {
	if b.err != nil || !b.coordinates(x, y) {
		return
	}
	if child.err != nil {
		b.err = child.err
		return
	}
	if b.ctx == nil {
		b.ctx = child.ctx
	}
	if child.ctx != nil && b.ctx != child.ctx {
		b.err = fmt.Errorf("block belongs to a different render context")
		return
	}
	b.content.place(child.content, x, y)
}

// Scale scales the recorded drawing and its baseline together.
// 同步缩放绘制内容、尺寸和基线。
func (b *Block) Scale(factor float64) {
	if !validSize(factor) {
		b.err = fmt.Errorf("invalid scale")
		return
	}
	b.content.scale(factor)
	b.Width *= factor
	b.Height *= factor
	b.Baseline *= factor
}

type renderedBlock struct {
	content box
	padding float64
}

func (c *RenderContext) unpack(b *Block, err error) (renderedBlock, error) {
	if err != nil {
		return renderedBlock{}, err
	}
	if b == nil || b.ctx != c {
		return renderedBlock{}, fmt.Errorf("expected a block from this context")
	}
	if b.err != nil {
		return renderedBlock{}, b.err
	}
	if !validSize(b.Width) || !validSize(b.Height) || !(b.Baseline >= 0 && b.Baseline <= b.Height) || !(b.PaddingY >= 0 && b.PaddingY <= 1024) {
		return renderedBlock{}, fmt.Errorf("invalid block metrics")
	}
	h := b.Height*math.Min(1, c.Width/b.Width) + 2*b.PaddingY
	if h > 32767 || h*float64(c.l.options.Width) > 48e6 {
		return renderedBlock{}, fmt.Errorf("extension block too tall")
	}
	raw := box{w: b.Width, h: b.Height, base: b.Baseline, drawing: b.content}
	return renderedBlock{raw, b.PaddingY}, nil
}
func (r renderedBlock) fit(width float64) box {
	b := r.content
	if b.w > width {
		b.scale(width / b.w)
	}
	if r.padding == 0 {
		return b
	}
	padded := box{w: b.w, h: b.h + 2*r.padding, base: b.base + r.padding}
	padded.place(b, 0, r.padding)
	return padded
}
