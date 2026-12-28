package mermaid

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/lianhong2758/gmd"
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

func parsePie(src string) (*pieChart, error) {
	p := &pieChart{}
	header := false
	for i, line := range strings.Split(src, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "%%") {
			continue
		}
		if len(s) > 1024 {
			return nil, fmt.Errorf("line %d too long", i+1)
		}
		if !header {
			if s != "pie" && !strings.HasPrefix(s, "pie ") {
				return nil, fmt.Errorf("expected pie")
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
			return nil, fmt.Errorf("line %d: expected quoted label and value", i+1)
		}
		num := s[pos+1:]
		label, err := strconv.Unquote(strings.TrimSpace(s[:pos]))
		if err != nil || strings.TrimSpace(label) == "" || strings.ContainsAny(label, "\n\r") {
			return nil, fmt.Errorf("line %d: invalid label", i+1)
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(num), 64)
		if err != nil || !(value > 0) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("line %d: expected a positive value", i+1)
		}
		p.total += value
		p.slices = append(p.slices, slice{label, value})
		if len(p.slices) > 64 || math.IsInf(p.total, 0) {
			return nil, fmt.Errorf("pie exceeds size limit")
		}
	}
	if len(p.slices) == 0 {
		return nil, fmt.Errorf("empty pie")
	}
	return p, nil
}

func renderPie(c *gmd.RenderContext, src string) (*gmd.Block, error) {
	p, err := parsePie(src)
	if err != nil {
		return nil, err
	}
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
	palette := []string{"#2563b8", "#087e76", "#a45a16", "#7754b3", "#be435c", "#426380", "#537d2b", "#9d476e"}
	start := -math.Pi / 2
	for i, item := range p.slices {
		color := palette[i%len(palette)]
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
			w, h := c.MeasureText(pct, size*.9)
			center := pos(start+sweep/2, r*.63)
			if len(p.slices) == 1 {
				center = pts[0]
			}
			b.DrawText(center.X-w/2, center.Y-h/2, pct, size*.9, "#ffffff")
		}
		y := ly + (float64(i)+.5)*row
		b.DrawRect(gmd.Rect{X: lx, Y: y - 7, Width: 14, Height: 14, Radius: 3, Color: color})
		_, h := c.MeasureText(labels[i], size)
		b.DrawText(lx+25, y-h/2, labels[i], size, t.Text)
		start += sweep
	}
	return b, nil
}
