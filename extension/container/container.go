// Package container provides styled Markdown containers and responsive layouts.
package container

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"github.com/lianhong2758/gmd"
)

type renderer struct{}

// New enables the built-in ::: containers for a renderer.
func New() gmd.ContainerExtension { return renderer{} }

func (renderer) Name() string { return "container" }

func (renderer) Containers() []string {
	return []string{"flex", "masonry", "timeline", "stack", "card", "details", "box", "center", "grid", "row", "col", "hero", "stat", "progress", "badge", "info", "note", "tip", "success", "warning", "danger", "important", "caution"}
}

func vertical(align string, free float64) float64 {
	switch align {
	case "middle":
		return free / 2
	case "bottom":
		return free
	}
	return 0
}

func horizontal(align string, free float64) float64 {
	switch align {
	case "center":
		return free / 2
	case "right":
		return free
	}
	return 0
}

func rect(b *gmd.Block, x, y, w, h, r float64, color string) {
	if color != "" && w > 0 && h > 0 {
		b.DrawRect(gmd.Rect{X: x, Y: y, Width: w, Height: h, Radius: max(0, r), Color: color})
	}
}

func (renderer) LayoutContainer(c *gmd.ContainerContext, n gmd.ContainerNode) (*gmd.Block, error) {
	s, e := parse(c, n)
	if e != nil {
		return nil, e
	}
	w := c.Width
	if c.Parent != "row" && c.Parent != "flex" {
		w, e = dimension(n.Attrs["width"], w)
		if e != nil {
			return nil, e
		}
	}
	dx, dy := s.paddingX+s.stroke, s.paddingY+s.stroke
	inner := w - 2*dx
	if inner < 2*c.Theme.BaseFontSize {
		return nil, fmt.Errorf("not enough space after padding")
	}
	title := cmp.Or(n.Title, n.Attrs["title"])
	value := n.Attrs["value"]
	compact := false
	if n.Name == "stat" && value == "" && c.ChildCount() == 1 {
		if text, ok := c.ChildText(0); ok {
			first, second, two := strings.Cut(text, "\n")
			if title == "" && two && !strings.Contains(second, "\n") {
				title, value, compact = strings.TrimSpace(first), strings.TrimSpace(second), true
			} else if title != "" && !two {
				value, compact = first, true
			}
		}
	}
	ratio := 0.
	if n.Name == "progress" {
		v, err := strconv.ParseFloat(strings.TrimSuffix(value, "%"), 64)
		high, err2 := strconv.ParseFloat(cmp.Or(n.Attrs["max"], "100"), 64)
		if err != nil || err2 != nil || !(high > 0 && high <= 1e12 && v >= 0 && v <= high) {
			return nil, fmt.Errorf("progress requires 0 <= value <= max")
		}
		ratio = v / high
		title = fmt.Sprintf("%s  %.1f%%", title, ratio*100)
	}
	var body *gmd.Block
	switch n.Name {
	case "grid", "row", "flex", "masonry":
		body, e = s.grid(c, inner, n.Name)
	case "stack", "timeline":
		body, e = s.layers(c, inner, n.Name == "timeline")
	default:
		if compact {
			body = c.NewBlock(inner, 0)
		} else {
			body, e = c.LayoutChildren(inner)
		}
	}
	if e != nil {
		return nil, e
	}
	content := c.NewBlock(inner, 0)
	appendBlock := func(b *gmd.Block) {
		if b.Height <= 0 {
			return
		}
		if b.Width > inner {
			b.Scale(inner / b.Width)
		}
		if content.Height > 0 {
			content.Height += s.gap
		}
		content.Place(*b, horizontal(s.align, inner-b.Width), content.Height)
		content.Height += b.Height
	}
	if title != "" {
		size := c.Theme.BaseFontSize
		if n.Name == "hero" {
			size *= 1.45
		}
		header := c.TextBox(title, gmd.TextStyle{Size: size, Color: c.Theme.Text, Bold: true})
		if n.Name == "badge" && body.Height == 0 && n.Attrs["width"] == "" && c.Parent != "row" && c.Parent != "grid" {
			inner = min(inner, header.Width)
			w = inner + 2*dx
			content.Width = inner
		}
		appendBlock(header)
	}
	if n.Name == "stat" && value != "" {
		appendBlock(c.TextBox(value, gmd.TextStyle{Size: c.Theme.BaseFontSize * 1.7, Bold: true, Color: cmp.Or(s.accent, c.Theme.Text)}))
	}
	if n.Name == "progress" {
		bar := c.NewBlock(inner, c.Theme.BaseFontSize*.55)
		rect(bar, 0, 0, inner, bar.Height, bar.Height/2, c.Theme.Rule)
		rect(bar, 0, 0, inner*ratio, bar.Height, bar.Height/2, s.accent)
		appendBlock(bar)
	}
	appendBlock(body)
	shadow := 0.
	if s.shadow {
		shadow = 4
	}
	natural := max(1., s.minHeight, content.Height+2*dy+shadow)
	// Repaint the frame only. The Markdown content is immutable and shared.
	c.Stretch = func(height float64) *gmd.Block {
		out := c.NewBlock(w, height)
		h := height - shadow
		if s.shadow {
			rect(out, 0, shadow, w, h, s.radius, c.Theme.Rule)
		}
		if s.stroke > 0 {
			rect(out, 0, 0, w, h, s.radius, s.border)
		}
		rect(out, s.stroke, s.stroke, w-2*s.stroke, h-2*s.stroke, s.radius-s.stroke, s.fill)
		if s.accent != "" && n.Name != "progress" && n.Name != "stat" && n.Name != "timeline" {
			rect(out, 0, 0, min(6, w), h, 3, s.accent)
		}
		out.Place(*content, dx, dy+vertical(s.valign, h-2*dy-content.Height))
		return out
	}
	return c.Stretch(natural), nil
}
