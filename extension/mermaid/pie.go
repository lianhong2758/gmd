package mermaid

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type slice struct {
	label string
	value float64
}

type pieChart struct {
	title    string
	showData bool
	slices   []slice
	total    float64
}

func parsePie(lines []sourceLine) (*pieChart, error) {
	p := &pieChart{}
	header := false
	for _, ln := range lines {
		s := ln.text

		if len(s) > 1024 {
			return nil, ln.errorf("line too long")
		}
		if !header {
			if s != "pie" && !strings.HasPrefix(s, "pie ") {
				return nil, ln.errorf("expected pie")
			}
			header = true
			s = strings.TrimSpace(s[3:])
			if s == "showData" || strings.HasPrefix(s, "showData ") {
				p.showData = true
				s = strings.TrimSpace(s[8:])
			}
			if s == "" {
				continue
			}
		}
		if title, ok := strings.CutPrefix(s, "title "); ok {
			p.title = strings.TrimSpace(title)
			continue
		}
		pos := strings.LastIndexByte(s, ':')
		if pos < 1 || s[0] != '"' {
			return nil, ln.errorf("expected quoted label and value")
		}
		num := s[pos+1:]
		label, err := strconv.Unquote(strings.TrimSpace(s[:pos]))
		if err != nil || strings.TrimSpace(label) == "" || strings.ContainsAny(label, "\n\r") {
			return nil, ln.errorf("invalid label")
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(num), 64)
		if err != nil || !(value > 0) || math.IsInf(value, 0) {
			return nil, ln.errorf("expected a positive value")
		}
		p.total += value
		p.slices = append(p.slices, slice{label, value})
		if len(p.slices) > 64 || math.IsInf(p.total, 0) {
			return nil, ln.errorf("pie exceeds size limit")
		}
	}
	if len(p.slices) == 0 {
		return nil, lines[0].errorf("empty pie")
	}
	return p, nil
}

func (p *pieChart) draw(c *gmd.RenderContext, _ Options) (*gmd.Block, error) {
	t := c.Theme
	size := t.BaseFontSize * .84
	row := size * 1.8
	titleW, titleH := 0., 0.
	if p.title != "" {
		titleW, titleH = c.MeasureText(p.title, size*1.2)
		titleH += 20
	}
	labels := make([]string, len(p.slices))
	legend := 0.
	for i, item := range p.slices {
		labels[i] = item.label
		if p.showData {
			labels[i] += fmt.Sprintf("  [%g]", item.value)
		}
		labels[i] += fmt.Sprintf("   %.1f%%", item.value/p.total*100)
		w, h := c.MeasureText(labels[i], size)
		legend = max(legend, w+36)
		row = max(row, h+8)
	}
	r := min(148., max(94., c.Width*.195))
	stack := 2*r+legend+56 > c.Width
	legendH := row * float64(len(labels))
	width := max(titleW+8, 2*r+legend+56)
	height := max(2*r, legendH)
	cx, cy := r+4, titleH+height/2
	lx, ly := 2*r+48, titleH+(height-legendH)/2
	if stack {
		width = max(2*r+8, legend+8, titleW+8)
		height = 2*r + 20 + legendH
		cx, cy = width/2, titleH+r
		lx, ly = (width-legend)/2, titleH+2*r+20
	}
	if size*c.Width/width < 3 {
		return nil, fmt.Errorf("pie labels too wide")
	}
	b := c.NewBlock(width, titleH+height+4)
	if p.title != "" {
		b.DrawText((width-titleW)/2, 0, p.title, size*1.2, t.Text)
	}
	start := -math.Pi / 2
	for i, item := range p.slices {
		color := draw.PieColor(i)
		portion := item.value / p.total
		sweep := portion * 2 * math.Pi
		pos := func(angle, rad float64) point { return point{X: cx + math.Cos(angle)*rad, Y: cy + math.Sin(angle)*rad} }
		n := max(2, int(math.Ceil(portion*240)))
		pts := []point{{X: cx, Y: cy}}
		for j := 0; j <= n; j++ {
			pts = append(pts, pos(start+sweep*float64(j)/float64(n), r))
		}
		b.DrawPolygon(pts, color)
		if len(p.slices) > 1 {
			b.DrawLine(pts[0], pts[1], 1.5, t.Background)
		}
		if portion >= .1 {
			pct := fmt.Sprintf("%.0f%%", portion*100)

			center := pos(start+sweep/2, r*.63)
			if len(p.slices) == 1 {
				center = pts[0]
			}
			draw.Centered(b, c, pct, center.X, center.Y, size*.9, "#ffffff")
		}
		y := ly + (float64(i)+.5)*row
		b.DrawRect(gmd.Rect{X: lx, Y: y - 7, Width: 14, Height: 14, Radius: 3, Color: color})
		draw.Label(b, c, labels[i], lx+25, y, size, t.Text)
		start += sweep
	}
	return b, nil
}
