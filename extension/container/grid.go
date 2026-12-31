package container

import (
	"fmt"
	"slices"

	"github.com/lianhong2758/gmd"
)

// Grid columns share available width. Row percentages refer to the space
// remaining after gutters. Unspecified columns split the remainder.
func (s style) tracks(c *gmd.ContainerContext, w float64, row bool) ([]float64, error) {
	count := c.ChildCount()
	minimum := max(2*c.Theme.BaseFontSize, s.minWidth)
	cols := min(count, s.columns, max(1, int((w+s.gap)/(minimum+s.gap))))
	if row {
		cols = count
	}
	if cols == 0 {
		return nil, nil
	}
	usable := w - float64(cols-1)*s.gap
	widths := make([]float64, cols)
	if !row {
		for i := range widths {
			widths[i] = usable / float64(cols)
		}
		return widths, nil
	}
	if usable < float64(cols)*2*c.Theme.BaseFontSize {
		return []float64{w}, nil
	}
	free, auto := usable, 0
	for i := range widths {
		node, _ := c.Child(i)
		spec := node.Attrs["width"]
		if spec == "" || spec == "auto" {
			auto++
			continue
		}
		size, err := dimension(spec, usable)
		if err != nil {
			return nil, err
		}
		widths[i] = size
		free -= size
	}
	if free < -0.001 {
		return []float64{w}, nil
	}
	for i, v := range widths {
		if v == 0 {
			widths[i] = free / float64(auto)
		}
		if cols > 1 && widths[i] < minimum {
			return []float64{w}, nil
		}
	}
	return widths, nil
}

func (s style) grid(c *gmd.ContainerContext, w float64, kind string) (*gmd.Block, error) {
	row := kind == "row"
	widths, e := s.tracks(c, w, row)
	if e != nil {
		return nil, e
	}
	out := c.NewBlock(w, 0)
	if kind == "masonry" && len(widths) > 0 {
		heights := make([]float64, len(widths))
		for i := 0; i < c.ChildCount(); i++ {
			j := slices.Index(heights, slices.Min(heights))
			b, err := c.LayoutChild(i, widths[j])
			if err != nil {
				return nil, err
			}
			out.Place(*b, float64(j)*(widths[j]+s.gap), heights[j])
			heights[j] += b.Height
			out.Height = max(out.Height, heights[j])
			heights[j] += s.gap
		}
		return out, nil
	}
	for start := 0; start < c.ChildCount(); start += len(widths) {
		if kind == "flex" {
			widths = widths[:0]
			used := 0.
			for i := start; i < c.ChildCount(); i++ {
				n, _ := c.Child(i)
				size := min(w, max(s.minWidth, 2*c.Theme.BaseFontSize))
				if v := n.Attrs["width"]; v != "" && v != "auto" {
					var err error
					size, err = dimension(v, w)
					if err != nil {
						return nil, err
					}
				}
				if used+size > w+.001 {
					break
				}
				widths = append(widths, size)
				used += size + s.gap
			}
		}
		cells := make([]*gmd.Block, min(len(widths), c.ChildCount()-start))
		h := 0.
		for j := range cells {
			cell, err := c.LayoutChild(start+j, widths[j])
			if err != nil {
				return nil, fmt.Errorf("cell %d: %w", start+j, err)
			}
			cells[j] = cell
			h = max(h, cell.Height)
		}
		if start > 0 {
			out.Height += s.gap
		}
		used := s.gap * float64(len(cells)-1)
		for j := range cells {
			used += widths[j]
		}
		x := horizontal(s.align, w-used)
		for j, cell := range cells {
			if s.equal && cell.Height < h {
				if resized, ok := c.StretchChild(start+j, h); ok {
					cell = resized
				}
			}
			out.Place(*cell, x, out.Height+vertical(s.valign, h-cell.Height))
			x += widths[j] + s.gap
		}
		out.Height += h
	}
	return out, nil
}

// Timeline reserves a rail beside the body. Stack paints in source order.
func (s style) layers(c *gmd.ContainerContext, w float64, timeline bool) (*gmd.Block, error) {
	out := c.NewBlock(w, 0)
	dx := 0.
	if timeline {
		dx = c.Theme.BaseFontSize * 1.4
	}
	previous := 0.
	var layers []*gmd.Block
	for i := 0; i < c.ChildCount(); i++ {
		b, err := c.LayoutChild(i, w-dx)
		if err != nil {
			return nil, err
		}
		if !timeline {
			layers = append(layers, b)
			out.Height = max(out.Height, b.Height)
			continue
		}
		if i > 0 {
			out.Height += s.gap
		}
		x, y := dx*.32, out.Height+min(b.Height/2, c.Theme.BaseFontSize*.7)
		if i > 0 {
			out.DrawLine(gmd.Point{X: x, Y: previous}, gmd.Point{X: x, Y: y}, 2, s.accent)
		}
		r := dx * .18
		out.DrawEllipse(gmd.Rect{X: x - r, Y: y - r, Width: 2 * r, Height: 2 * r, Color: s.accent})
		out.Place(*b, dx, out.Height)
		previous = y
		out.Height += b.Height
	}
	for _, b := range layers {
		out.Place(*b, 0, vertical(s.valign, out.Height-b.Height))
	}
	return out, nil
}
