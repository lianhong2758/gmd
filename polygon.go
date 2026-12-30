package gmd

import (
	"fmt"
	"image"
	"math"
)

// Point uses pixel coordinates.
// Point 使用像素坐标。
type Point struct{ X, Y float64 }

// PolygonCanvas optionally accepts filled, closed polygons. Points are read-only.
// 画布可选实现闭合多边形填充，顶点数据只读。
type PolygonCanvas interface {
	Canvas
	DrawPolygon(points []Point, color string) error
}

func polygonBounds(points []Point) image.Rectangle {
	x, y := points[0].X, points[0].Y
	r, b := x, y
	for _, p := range points[1:] {
		x, y = min(x, p.X), min(y, p.Y)
		r, b = max(r, p.X), max(b, p.Y)
	}
	return image.Rect(int(math.Floor(x)), int(math.Floor(y)), int(math.Ceil(r)), int(math.Ceil(b)))
}

func paintPolygon(c Canvas, pts []Point, color string, page image.Rectangle) error {
	if pc, ok := c.(PolygonCanvas); ok {
		return pc.DrawPolygon(pts, color)
	}
	bounds := polygonBounds(pts).Intersect(page)
	if bounds.Empty() {
		return nil
	}
	dst := image.NewRGBA(bounds)
	rc := NewRasterCanvas(dst)
	defer rc.Close()
	if err := rc.DrawPolygon(pts, color); err != nil {
		return err
	}
	return c.DrawImage(ImageOp{float64(bounds.Min.X), float64(bounds.Min.Y), float64(bounds.Dx()), float64(bounds.Dy()), dst})
}

func (c *RasterCanvas) DrawPolygon(pts []Point, color string) error {
	if len(pts) < 3 {
		return nil
	}
	src, err := c.ink(color)
	if err != nil {
		return err
	}
	full := polygonBounds(pts)
	bounds := full.Intersect(c.dst.Bounds())
	if bounds.Empty() {
		return nil
	}
	z := &c.shapes
	start := bounds.Min.Y
	if c.strip {
		start = alignedBand(start, full.Min.Y, 128)
	}
	for y := start; y < bounds.Max.Y; y += 128 {
		strip := image.Rect(bounds.Min.X, y, bounds.Max.X, min(y+128, bounds.Max.Y))
		z.Reset(strip.Dx(), strip.Dy())
		for i, p := range pts {
			x, y := float32(p.X-float64(strip.Min.X)), float32(p.Y-float64(strip.Min.Y))
			if i == 0 {
				z.MoveTo(x, y)
			} else {
				z.LineTo(x, y)
			}
		}
		z.ClosePath()
		z.Draw(c.dst, strip, src, image.Point{})
	}
	return nil
}

func (c *svgCanvas) DrawPolygon(pts []Point, color string) error {
	if _, err := c.WriteString(`<polygon points="`); err != nil {
		return err
	}
	for _, p := range pts {
		fmt.Fprintf(c, "%.3f,%.3f ", p.X, p.Y)
	}
	_, err := fmt.Fprintf(c, "\" fill=\"%s\"/>\n", color)
	return err
}
