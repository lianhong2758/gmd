package gmd

import (
	"encoding/xml"
	"fmt"
	"image"
	"math"

	"github.com/caelyreth/untie/geometry"
)

// DrawPath records a filled outline in block coordinates. Normalize to the
// control bounds so placement, scaling and strip indexing use ordinary rectangles.
func (b *Block) DrawPath(path geometry.Path, origin geometry.Point, scale float32, color, label string) {
	if len(path) == 0 || !b.valid(color) {
		return
	}
	loX, loY, hiX, hiY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, s := range path {
		if s.Op > geometry.SegClose {
			b.err = fmt.Errorf("invalid path command")
			return
		}
		for _, p := range s.Points[:pointCount[s.Op]] {
			x, y := float64(origin.X+p.X*scale), float64(origin.Y+p.Y*scale)
			if !b.coordinates(x, y) {
				return
			}
			loX, loY, hiX, hiY = min(loX, x), min(loY, y), max(hiX, x), max(hiY, y)
		}
	}
	if hiX <= loX || hiY <= loY {
		return
	}
	o := operation{x: loX, y: loY, w: hiX - loX, h: hiY - loY, ink: color, text: label}
	outline := append(geometry.Path(nil), path...)
	for i, s := range outline {
		for j, p := range s.Points[:pointCount[s.Op]] {
			outline[i].Points[j] = geometry.Point{X: float32((float64(origin.X+p.X*scale) - loX) / o.w), Y: float32((float64(origin.Y+p.Y*scale) - loY) / o.h)}
		}
	}
	o.path = &outline
	b.content.ops = append(b.content.ops, o)
}

var pointCount = [...]int{1, 1, 2, 3, 0}

func (o *operation) paintPath(c Canvas, page image.Rectangle) error {
	if svg, ok := c.(*svgCanvas); ok {
		fmt.Fprintf(svg, "<path fill=\"%s\" d=\"", o.ink)
		for _, s := range *o.path {
			fmt.Fprintf(svg, "%c", "MLQCZ"[s.Op])
			for _, p := range s.Points[:pointCount[s.Op]] {
				fmt.Fprintf(svg, "%.3f %.3f ", o.x+float64(p.X)*o.w, o.y+float64(p.Y)*o.h)
			}
		}
		if o.text != "" {
			fmt.Fprint(svg, `" aria-label="`)
			if err := xml.EscapeText(svg, []byte(o.text)); err != nil {
				return err
			}
		}
		_, err := fmt.Fprintln(svg, "\"/>")
		return err
	}
	full := image.Rect(int(math.Floor(o.x)), int(math.Floor(o.y)), int(math.Ceil(o.x+o.w)), int(math.Ceil(o.y+o.h)))
	rc, ok := c.(*RasterCanvas)
	if !ok {
		bounds := full.Intersect(page)
		if bounds.Empty() {
			return nil
		}
		dst := image.NewRGBA(bounds)
		r := NewRasterCanvas(dst)
		defer r.Close()
		if err := o.paintPath(r, page); err != nil {
			return err
		}
		return c.DrawImage(ImageOp{float64(bounds.Min.X), float64(bounds.Min.Y), float64(bounds.Dx()), float64(bounds.Dy()), dst})
	}
	bounds := full.Intersect(rc.dst.Bounds())
	if bounds.Empty() {
		return nil
	}
	ink, err := rc.ink(o.ink)
	if err != nil {
		return err
	}
	start := bounds.Min.Y
	if rc.strip {
		start = alignedBand(start, full.Min.Y, 128)
	}
	z := &rc.shapes
	for y := start; y < bounds.Max.Y; y += 128 {
		band := image.Rect(bounds.Min.X, y, bounds.Max.X, min(y+128, bounds.Max.Y))
		z.Reset(band.Dx(), band.Dy())
		for _, s := range *o.path {
			p := s.Points
			for j := range pointCount[s.Op] {
				p[j].X = float32(o.x - float64(band.Min.X) + float64(p[j].X)*o.w)
				p[j].Y = float32(o.y - float64(y) + float64(p[j].Y)*o.h)
			}
			switch s.Op {
			case geometry.SegMoveTo:
				z.MoveTo(p[0].X, p[0].Y)
			case geometry.SegLineTo:
				z.LineTo(p[0].X, p[0].Y)
			case geometry.SegQuadTo:
				z.QuadTo(p[0].X, p[0].Y, p[1].X, p[1].Y)
			case geometry.SegCubeTo:
				z.CubeTo(p[0].X, p[0].Y, p[1].X, p[1].Y, p[2].X, p[2].Y)
			case geometry.SegClose:
				z.ClosePath()
			}
		}
		z.Draw(rc.dst, band, ink, image.Point{})
	}
	return nil
}
