package draw

import (
	"strings"

	"github.com/lianhong2758/gmd"
)

func MeasureLines(c *gmd.RenderContext, s string, size float64) (float64, float64) {
	if !strings.Contains(s, "\n") {
		return c.MeasureText(s, size)
	}
	w, h := 0., 0.
	for line := range strings.SplitSeq(s, "\n") {
		x, y := c.MeasureText(line, size)
		w = max(x, w)
		h += max(y, size) + 3
	}
	return w, h - 3
}

func Centered(b *gmd.Block, c *gmd.RenderContext, s string, x, y, size float64, color string) {
	if s == "" {
		return
	}
	if !strings.Contains(s, "\n") {
		w, h := c.MeasureText(s, size)
		b.DrawText(x-w/2, y-h/2, s, size, color)
		return
	}
	_, h := MeasureLines(c, s, size)
	y -= h / 2
	for line := range strings.SplitSeq(s, "\n") {
		w, lh := c.MeasureText(line, size)
		if line != "" {
			b.DrawText(x-w/2, y, line, size, color)
		}
		y += max(lh, size) + 3
	}
}

// Label draws a single line aligned to a left edge and a vertical midpoint.
func Label(b *gmd.Block, c *gmd.RenderContext, s string, x, y, size float64, ink string) {
	_, h := c.MeasureText(s, size)
	b.DrawText(x, y-h/2, s, size, ink)
}
