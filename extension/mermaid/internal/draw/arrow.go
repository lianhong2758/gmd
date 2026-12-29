package draw

import (
	"math"
	"strings"

	"github.com/lianhong2758/gmd"
)

func arrowHead(b *gmd.Block, tip, base point, x, y float64, color string) {
	b.DrawPolygon([]point{tip, {X: base.X + x, Y: base.Y + y}, {X: base.X - x, Y: base.Y - y}}, color)
}

func Connector(b *gmd.Block, pts []point, kind, color string, width float64, dashed bool) {
	if kind == "<-->" || kind == "<==>" || kind == "<-.->" {
		a, z := pts[0], pts[1]
		length := math.Hypot(z.X-a.X, z.Y-a.Y)
		if length > 0 {
			k := min(1., max(9, width*3)/length)
			dx, dy := (z.X-a.X)*k, (z.Y-a.Y)*k
			arrowHead(b, a, point{X: a.X + dx, Y: a.Y + dy}, dy*.46, -dx*.46, color)
		}
		kind = kind[1:]
	}
	for i := 1; i < len(pts); i++ {
		a, z := pts[i-1], pts[i]
		length := math.Hypot(z.X-a.X, z.Y-a.Y)
		if length == 0 {
			continue
		}
		dx, dy := (z.X-a.X)/length, (z.Y-a.Y)/length
		at := func(s float64) point { return point{X: a.X + dx*s, Y: a.Y + dy*s} }
		if i == len(pts)-1 && (kind == "-->" || kind == "-.->" || kind == "==>") {
			arrow := min(length, max(9, width*3))
			base := at(length - arrow)
			x, y := dy*arrow*.46, -dx*arrow*.46
			arrowHead(b, z, base, x, y, color)
			length -= arrow * .9
		}
		if dashed || kind == "-.-" || kind == "-.->" || kind == "dashed" {
			for s := 0.; s < length; s += max(12, length/128) {
				b.DrawLine(at(s), at(min(s+max(7, length/220), length)), width, color)
			}
		} else {
			b.DrawLine(a, at(length), width, color)
		}
	}
}

func MessageArrow(b *gmd.Block, a, z, y float64, kind, color string) {
	sign := 1.
	if z < a {
		sign = -1
	}
	step := max(11, z-a, a-z)
	if strings.HasPrefix(kind, "--") {
		step = 11
	}
	for x := min(a, z); x < max(a, z); x += step {
		w := min(step, max(a, z)-x)
		if strings.HasPrefix(kind, "--") {
			w = min(7, w)
		}
		b.DrawRect(gmd.Rect{X: x, Y: y - 1, Width: w, Height: 2, Color: color})
	}
	if strings.HasSuffix(kind, ">>") {
		arrowHead(b, point{X: z, Y: y}, point{X: z - 10*sign, Y: y}, 0, -5, color)
	}
}
