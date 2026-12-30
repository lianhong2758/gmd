package gmd

import (
	"image"
	"image/draw"
	"math"
)

// DrawRect fills the solid interior directly. Only bands containing curves
// or fractional edges need an antialiasing mask, never the entire page.
//
// 直接填充矩形内部，只为包含圆角或非整数边缘的条带生成抗锯齿蒙版，无需覆盖整页。
func (c *RasterCanvas) DrawRect(o Rect) error {
	if o.Width <= 0 || o.Height <= 0 {
		return nil
	}
	src, err := c.ink(o.Color)
	if err != nil {
		return err
	}
	left, top, right, bottom := o.X, o.Y, o.X+o.Width, o.Y+o.Height
	radius := max(0, min(o.Radius, o.Width/2, o.Height/2))
	bounds := image.Rect(int(math.Floor(left)), int(math.Floor(top)), int(math.Ceil(right)), int(math.Ceil(bottom))).Intersect(c.dst.Bounds())
	if bounds.Empty() {
		return nil
	}

	// Integer-aligned vertical edges are common for the page and code blocks.
	// Split only on whole rows so the bands never blend the same pixel twice.
	// 页面和代码块的竖边通常对齐整数像素。沿整行分带，避免同一像素重复混色。
	if left == math.Trunc(left) && right == math.Trunc(right) {
		start, end := int(math.Ceil(top+radius)), int(math.Floor(bottom-radius))
		if start < end {
			mid := bounds.Intersect(image.Rect(bounds.Min.X, start, bounds.Max.X, end))
			draw.Draw(c.dst, mid, src, image.Point{}, draw.Src)
			if float64(start) > top {
				c.rectBand(bounds, left, top, right, float64(start), radius, 0, src)
			}
			if float64(end) < bottom {
				c.rectBand(bounds, left, float64(end), right, bottom, 0, radius, src)
			}
			return nil
		}
	}
	c.rectBand(bounds, left, top, right, bottom, radius, radius, src)
	return nil
}

// rectBand draws a rectangle with independent upper and lower corner radii.
// Limit temporary vector buffers even for tall, fractional-positioned blocks.
//
// 矩形上下两端可使用不同的圆角半径。分带绘制能限制临时缓冲区的大小，即使矩形很高且坐标不是整数。
func (c *RasterCanvas) rectBand(clip image.Rectangle, x0, y0, x1, y1, upper, lower float64, src *image.Uniform) {
	clip.Min.Y = max(clip.Min.Y, int(math.Floor(y0)))
	clip.Max.Y = min(clip.Max.Y, int(math.Ceil(y1)))
	z := &c.shapes
	const k = 0.55228475 // cubic approximation of a quarter circle / 用三次贝塞尔曲线近似四分之一圆弧
	start := clip.Min.Y
	if c.strip {
		start = alignedBand(start, int(math.Floor(y0)), 64)
	}
	for y := start; y < clip.Max.Y; y += 64 {
		strip := image.Rect(clip.Min.X, y, clip.Max.X, min(y+64, clip.Max.Y))
		z.Reset(strip.Dx(), strip.Dy())
		l, r := float32(x0-float64(strip.Min.X)), float32(x1-float64(strip.Min.X))
		t, b := float32(y0-float64(y)), float32(y1-float64(y))
		a, d := float32(upper), float32(lower)
		// Straight portions outside the strip need no scan conversion.
		// 条带外的直线段无需扫描转换。
		if t+a <= 0 {
			t, a = 0, 0
		}
		if b-d >= float32(strip.Dy()) {
			b, d = float32(strip.Dy()), 0
		}
		z.MoveTo(l+a, t)
		z.LineTo(r-a, t)
		if a > 0 {
			z.CubeTo(r-a+k*a, t, r, t+a-k*a, r, t+a)
		}
		z.LineTo(r, b-d)
		if d > 0 {
			z.CubeTo(r, b-d+k*d, r-d+k*d, b, r-d, b)
		}
		z.LineTo(l+d, b)
		if d > 0 {
			z.CubeTo(l+d-k*d, b, l, b-d+k*d, l, b-d)
		}
		z.LineTo(l, t+a)
		if a > 0 {
			z.CubeTo(l, t+a-k*a, l+a-k*a, t, l+a, t)
		}
		z.ClosePath()
		z.Draw(c.dst, strip, src, image.Point{})
	}
}
