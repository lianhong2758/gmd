package gmd

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// DrawText paints a run at its baseline, using shear for italics and an offset
// second pass for bold.
//
// 沿基线绘制文本，用错切变换模拟斜体，用偏移重绘模拟粗体。
func (c *RasterCanvas) DrawText(o TextRun) error {
	if o.Font == nil || !(o.Size > 0) {
		return fmt.Errorf("gmd: invalid text font or size")
	}
	src, err := c.ink(o.Color)
	if err != nil {
		return err
	}
	key := faceKey{o.Font, o.Size}
	face := key.get(c.faces)
	if o.Italic {
		c.italic.Face = face
		c.italic.key = key
		face = &c.italic
	}
	d := font.Drawer{Dst: c.dst, Src: src, Face: face}
	paint := func(x float64) {
		d.Dot = fixed.Point26_6{X: fixed.Int26_6(math.Round(x * 64)), Y: fixed.Int26_6(math.Round(o.Y * 64))}
		d.DrawString(o.Text)
	}
	paint(o.X)
	if o.Bold {
		paint(o.X + o.Size*boldOffset)
	}
	return nil
}

// Only override Glyph: font.Drawer still handles kerning, advances, clipping
// and compositing. The mask and sfnt buffer are reused across glyphs and runs.
//
// 只重写 Glyph，字偶间距、推进、裁剪和合成仍由 font.Drawer 处理。
// 不同字形和文本片段复用同一份蒙版和 sfnt 缓冲区。
type italicFace struct {
	font.Face
	key    faceKey
	buf    sfnt.Buffer
	raster vector.Rasterizer
	mask   image.Alpha
}

func (f *italicFace) Glyph(dot fixed.Point26_6, r rune) (image.Rectangle, image.Image, image.Point, fixed.Int26_6, bool) {
	face, size := f.key.f, f.key.ppem()
	idx, err := face.GlyphIndex(&f.buf, r)
	if err != nil {
		return f.Face.Glyph(dot, r)
	}
	advance, err := face.GlyphAdvance(&f.buf, idx, size, font.HintingNone)
	if err != nil {
		return f.Face.Glyph(dot, r)
	}
	segs, err := face.LoadGlyph(&f.buf, idx, size, nil)
	if err != nil {
		return f.Face.Glyph(dot, r)
	}
	if len(segs) == 0 {
		return image.Rectangle{}, nil, image.Point{}, advance, idx != 0
	}

	// The shear is about the baseline. A negative factor moves ascenders
	// right and descenders left; include both overhangs in the mask.
	// 以基线为轴做错切变换。负系数使上伸部分右移、下伸部分左移，蒙版需覆盖两侧的突出部分。
	bounds := segs.Bounds()
	bounds.Min.X += fixed.Int26_6(math.Floor(italicShear * float64(bounds.Max.Y)))
	bounds.Max.X += fixed.Int26_6(math.Ceil(italicShear * float64(bounds.Min.Y)))
	bounds = bounds.Add(dot)
	dst := image.Rect(bounds.Min.X.Floor(), bounds.Min.Y.Floor(), bounds.Max.X.Ceil(), bounds.Max.Y.Ceil())
	if dst.Empty() {
		return dst, nil, image.Point{}, advance, idx != 0
	}
	w, h := dst.Dx(), dst.Dy()
	if cap(f.mask.Pix) < w*h {
		f.mask.Pix = make([]byte, w*h*2)
	}
	f.mask.Pix = f.mask.Pix[:w*h]
	f.mask.Rect = image.Rect(0, 0, w, h)
	f.mask.Stride = w
	z := &f.raster
	z.Reset(w, h)
	z.DrawOp = draw.Src
	ox, oy := float32(dot.X-fixed.I(dst.Min.X))/64, float32(dot.Y-fixed.I(dst.Min.Y))/64
	point := func(p fixed.Point26_6) (float32, float32) {
		y := float32(p.Y) / 64
		return ox + float32(p.X)/64 + italicShear*y, oy + y
	}
	for _, seg := range segs {
		x, y := point(seg.Args[0])
		switch seg.Op {
		case sfnt.SegmentOpMoveTo:
			z.MoveTo(x, y)
		case sfnt.SegmentOpLineTo:
			z.LineTo(x, y)
		case sfnt.SegmentOpQuadTo:
			x1, y1 := point(seg.Args[1])
			z.QuadTo(x, y, x1, y1)
		case sfnt.SegmentOpCubeTo:
			x1, y1 := point(seg.Args[1])
			x2, y2 := point(seg.Args[2])
			z.CubeTo(x, y, x1, y1, x2, y2)
		}
	}
	z.Draw(&f.mask, f.mask.Bounds(), image.Opaque, image.Point{})
	return dst, &f.mask, image.Point{}, advance, idx != 0
}
