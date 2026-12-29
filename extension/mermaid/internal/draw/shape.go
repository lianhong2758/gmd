package draw

import (
	"github.com/lianhong2758/gmd"
)

type point = gmd.Point

// Frame draws a filled rectangle with independently rounded inner corners.
func Frame(b *gmd.Block, r gmd.Rect, border, innerRadius float64, fill string) {
	b.DrawRect(r)
	r.X += border
	r.Y += border
	r.Width -= 2 * border
	r.Height -= 2 * border
	r.Radius = innerRadius
	r.Color = fill
	b.DrawRect(r)
}

func Circle(b *gmd.Block, p point, r float64, color string) {
	b.DrawEllipse(gmd.Rect{X: p.X - r, Y: p.Y - r, Width: 2 * r, Height: 2 * r, Color: color})
}
