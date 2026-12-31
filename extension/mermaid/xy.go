package mermaid

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type series struct {
	kind, name string
	values     []float64
}
type xyChart struct {
	horizontal, hideLegend, labelsOn, outside bool
	palette                                   []string
	title, x, y                               string
	labels                                    []string
	lo, hi                                    float64
	data                                      []series
}

func xyNumber(s string) (float64, error) {
	n, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(n) || math.Abs(n) > 1e100 {
		return 0, fmt.Errorf("invalid number %q", s)
	}
	return n, nil
}

func xyList(s string) ([]string, error) {
	if len(s) < 3 || s[0] != '[' || s[len(s)-1] != ']' {
		return nil, fmt.Errorf("expected nonempty list")
	}
	var values []string
	s = s[1 : len(s)-1]
	for {
		item, tail, ok := cutOutside(s, ",")
		if strings.TrimSpace(item) == "" || len(values) >= 256 || len(item) > 512 {
			return nil, fmt.Errorf("invalid or oversized list")
		}
		values = append(values, labelText(item))
		if !ok {
			break
		}
		s = tail
	}
	return values, nil
}

func xyAxis(s string) (title string, labels []string, lo, hi float64, err error) {
	if strings.HasPrefix(s, "\"") {
		var ok bool
		title, s, ok = strings.Cut(s[1:], "\"")
		if !ok {
			err = fmt.Errorf("unclosed axis title")
			return
		}
		s = strings.TrimSpace(s)
	}
	if i := strings.IndexByte(s, '['); i > 0 && title == "" {
		title = strings.TrimSpace(s[:i])
		s = s[i:]
	}
	if strings.HasPrefix(s, "[") {
		labels, err = xyList(s)
		return
	}
	a, b, ok := strings.Cut(s, "-->")
	if !ok {
		if title == "" {
			title = s
		} else if s != "" {
			err = fmt.Errorf("invalid axis")
		}
		return
	}
	if i := strings.LastIndexAny(strings.TrimSpace(a), " \t"); i >= 0 {
		a = strings.TrimSpace(a)
		title = a[:i]
		a = a[i+1:]
	}
	lo, err = xyNumber(a)
	if err != nil {
		return
	}
	hi, err = xyNumber(b)
	if err == nil && hi <= lo {
		err = fmt.Errorf("expected increasing range")
	}
	return
}

func numberLabel(n float64) string { return strconv.FormatFloat(n, 'g', 6, 64) }
func parseXY(lines []sourceLine) (*xyChart, error) {
	c := &xyChart{}
	var x0, x1, low, high float64
	count := 0
	axisLine := lines[0]
	var seriesLines []sourceLine
	header := false
	for _, ln := range lines {
		s := ln.text

		key := strings.Fields(s)[0]
		rest := strings.TrimSpace(s[len(key):])
		if !header {
			if (key != "xychart" && key != "xychart-beta") || (rest != "" && rest != "horizontal" && rest != "vertical") {
				return nil, ln.errorf("invalid XY declaration")
			}
			c.horizontal = rest == "horizontal"
			header = true
			continue
		}
		var err error
		switch key {
		case "title":
			c.title = labelText(rest)
		case "x-axis":
			axisLine = ln
			c.x, c.labels, x0, x1, err = xyAxis(rest)
		case "y-axis":
			var categories []string
			c.y, categories, c.lo, c.hi, err = xyAxis(rest)
			if categories != nil {
				err = fmt.Errorf("expected numeric y-axis")
			}
		case "line", "bar":
			if len(c.data) >= 16 {
				return nil, ln.errorf("too many series")
			}
			var name string
			if strings.HasPrefix(rest, "\"") {
				end := strings.Index(rest[1:], "\"")
				if end < 1 {
					return nil, ln.errorf("expected series name")
				}
				name = rest[1 : 1+end]
				rest = strings.TrimSpace(rest[end+2:])
			}
			values, e := xyList(rest)
			if e != nil {
				return nil, ln.errorf("%w", e)
			}
			if count != 0 && len(values) != count {
				return nil, ln.errorf("series length mismatch")
			}
			count = len(values)
			row := series{kind: key, name: name}
			for _, s := range values {
				n, e := xyNumber(s)
				if e != nil {
					return nil, ln.errorf("%w", e)
				}
				low = min(low, n)
				high = max(high, n)
				row.values = append(row.values, n)
			}
			seriesLines = append(seriesLines, ln)
			c.data = append(c.data, row)
		default:
			err = fmt.Errorf("unknown XY statement")
		}
		if err != nil {
			return nil, ln.errorf("%w", err)
		}
	}
	if count == 0 {
		return nil, lines[0].errorf("no XY data")
	}
	if len(c.labels) == 0 {
		for i := 0; i < count; i++ {
			x := float64(i + 1)
			if x1 > x0 {
				x = x0 + (x1-x0)*float64(i)/float64(max(1, count-1))
			}
			c.labels = append(c.labels, numberLabel(x))
		}
	}
	if count != len(c.labels) {
		return nil, axisLine.errorf("category count does not match data")
	}
	if c.lo == c.hi {
		c.lo, c.hi = low, high
		if low == high {
			c.hi = 1
		}
	}
	for i, row := range c.data {
		for _, n := range row.values {
			if n < c.lo || n > c.hi {
				return nil, seriesLines[i].errorf("data outside y-axis range")
			}
		}
	}
	return c, nil
}

func (q *xyChart) draw(c *gmd.RenderContext, _ Options) (*gmd.Block, error) {
	t := c.Theme
	size := t.BaseFontSize * .82
	n := float64(len(q.labels))
	maxWidth := func(labels []string) float64 {
		w := 0.
		for _, s := range labels {
			tw, _ := draw.MeasureLines(c, s, size)
			w = max(w, tw)
		}
		return w
	}
	var ticks []string
	for i := 0; i <= 5; i++ {
		ticks = append(ticks, numberLabel(q.lo+(q.hi-q.lo)*float64(i)/5))
	}
	side, bottom := ticks, q.labels
	sideName, bottomName := q.y, q.x
	if q.horizontal {
		side, bottom = q.labels, ticks
		sideName, bottomName = q.x, q.y
	}
	left := max(maxWidth(side)+18, maxWidth(bottom)/2+6)
	right := maxWidth(bottom)/2 + 10
	top := size * 1.25
	if q.title != "" {
		top += size * 2.2
	}
	if sideName != "" {
		top += size * 1.8
	}
	w := max(320., min(880., c.Width-left-right))
	h := max(240., size*16)
	if q.horizontal {
		h = max(h, n*size*2)
		w = max(w, 5*(maxWidth(ticks)+14))
	} else {
		w = max(w, n*(maxWidth(q.labels)+14))
	}
	legendY := top
	if sideName != "" {
		legendY -= size * 1.8
	}
	legendH := 0.
	if !q.hideLegend {
		for _, s := range q.data {
			if s.name != "" {
				tw, _ := c.MeasureText(s.name, size)
				w = max(w, tw+size*2)
				legendH += size * 1.55
			}
		}
	}
	top += legendH
	labelW := 0.
	if q.labelsOn {
		bars := 0
		for _, s := range q.data {
			if s.kind == "bar" {
				bars++
				for _, v := range s.values {
					tw, _ := c.MeasureText(numberLabel(v), size*.85)
					labelW = max(labelW, tw)
				}
			}
		}
		if bars > 0 {
			if q.horizontal {
				h = max(h, n*float64(bars)*size*2.1)
				left += labelW + 8
				right += labelW + 8
			} else {
				w = max(w, n*float64(bars)*(labelW+10)/.74)
				top += size * 1.5
				h += size
			}
		}
	}
	titleW, _ := draw.MeasureLines(c, q.title, size*1.3)
	w = max(w, titleW-left-right+20, maxWidth([]string{sideName, bottomName})+12)
	width := left + w + right
	if width > c.Width && size*c.Width/width < 3 {
		return nil, fmt.Errorf("XY chart too wide")
	}
	bottomGap := 0.
	if q.labelsOn && !q.horizontal {
		bottomGap = size * 1.3
	}
	b := c.NewBlock(width, top+h+size*4.5+bottomGap)
	colorAt := func(i int) string {
		if len(q.palette) > 0 {
			return q.palette[i%len(q.palette)]
		}
		return draw.XYColor(i, t.Link)
	}
	if !q.hideLegend {
		for i, s := range q.data {
			if s.name == "" {
				continue
			}
			draw.Circle(b, point{X: left + size*.4, Y: legendY}, size*.32, colorAt(i))
			draw.Label(b, c, s.name, left+size*1.2, legendY, size, t.Text)
			legendY += size * 1.55
		}
	}
	text := func(s string, x, y float64) { draw.Centered(b, c, s, x, y, size, t.Text) }
	if q.title != "" {
		draw.Centered(b, c, q.title, width/2, size*1.2, size*1.3, t.Text)
	}
	if sideName != "" {
		tw, _ := c.MeasureText(sideName, size)
		text(sideName, left+tw/2, top-size*1.5)
	}
	if bottomName != "" {
		text(bottomName, left+w/2, top+h+bottomGap+size*3.3)
	}
	at := func(cat, value float64) point {
		if q.horizontal {
			return point{X: left + value*w, Y: top + cat*h}
		}
		return point{X: left + cat*w, Y: top + (1-value)*h}
	}
	for i, s := range ticks {
		v := float64(i) / 5
		p := at(0, v)
		b.DrawLine(p, at(1, v), 1, t.Rule)
		if q.horizontal {
			text(s, p.X, top+h+size*1.35)
		} else {
			tw, _ := c.MeasureText(s, size)
			text(s, left-tw/2-10, p.Y)
		}
	}
	for i, s := range q.labels {
		p := at((float64(i)+.5)/n, 0)
		if q.horizontal {
			tw, _ := c.MeasureText(s, size)
			text(s, left-tw/2-10, p.Y)
		} else {
			text(s, p.X, top+h+bottomGap+size*1.35)
		}
	}
	normalize := func(v float64) float64 { return (v - q.lo) / (q.hi - q.lo) }
	zero := normalize(min(q.hi, max(q.lo, 0)))
	b.DrawLine(at(0, zero), at(1, zero), 1.5, t.MutedText)
	b.DrawLine(at(0, 0), at(0, 1), 1.5, t.MutedText)
	bars := 0
	for _, s := range q.data {
		if s.kind == "bar" {
			bars++
		}
	}
	index := 0
	for _, kind := range []string{"bar", "line"} {
		for j, s := range q.data {
			if s.kind != kind {
				continue
			}
			col := colorAt(j)
			var prev point
			for i, value := range s.values {
				cat := (float64(i) + .5) / n
				v := normalize(value)
				if kind == "bar" {
					unit := .74 / n / float64(bars)
					start := cat - .37/n + float64(index)*unit
					a, z := at(start, zero), at(start+.92*unit, v)
					if value != min(q.hi, max(q.lo, 0)) {
						b.DrawRect(gmd.Rect{X: min(a.X, z.X), Y: min(a.Y, z.Y), Width: math.Abs(a.X - z.X), Height: math.Abs(a.Y - z.Y), Color: col, Radius: 2})
					}
					if q.labelsOn {
						str := numberLabel(value)
						tw, _ := c.MeasureText(str, size*.85)
						x, y := (a.X+z.X)/2, (a.Y+z.Y)/2
						ink := "#ffffff"
						rgb, _ := strconv.ParseUint(strings.TrimPrefix(col, "#"), 16, 32)
						if 299*(rgb>>16)+587*((rgb>>8)&255)+114*(rgb&255) > 145000 {
							ink = "#142232"
						}
						if q.horizontal {
							if q.outside || math.Abs(a.X-z.X) < tw+8 {
								x = z.X + math.Copysign(tw/2+5, value)
								ink = t.Text
							}
						} else if q.outside || math.Abs(a.Y-z.Y) < size*1.4 {
							y = z.Y - math.Copysign(size*.75, value)
							ink = t.Text
						}
						draw.Centered(b, c, str, x, y, size*.85, ink)
					}
				} else {
					p := at(cat, v)
					if i > 0 {
						b.DrawLine(prev, p, 2.6, col)
					}
					draw.Circle(b, p, 4, col)
					prev = p
				}
			}
			if kind == "bar" {
				index++
			}
		}
	}
	return b, nil
}

// Read only the supported scalar keys in Mermaid front matter.
func (q *xyChart) configure(src string, header int, warn func(error)) {
	section := ""
	for i, line := range strings.SplitN(src, "\n", header) {
		if i+1 >= header {
			break
		}
		key, v, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		v = strings.Trim(strings.TrimSpace(v), "'\"")
		if v == "" {
			section = strings.ToLower(key)
			continue
		}
		if section != "xychart" {
			continue
		}
		switch key {
		case "showLegend", "showDataLabel", "showDataLabelOutsideBar":
			if v != "true" && v != "false" {
				warn(fmt.Errorf("expected boolean %s", key))
				continue
			}
			switch key {
			case "showLegend":
				q.hideLegend = v == "false"
			case "showDataLabel":
				q.labelsOn = v == "true"
			case "showDataLabelOutsideBar":
				q.outside = v == "true"
			}
		case "plotColorPalette":
			for _, token := range strings.Split(v, ",") {
				color := draw.CSSColor(strings.TrimSpace(token))
				if color == "" {
					warn(fmt.Errorf("invalid XY color %q", token))
					continue
				}
				q.palette = append(q.palette, color)
			}
		}
	}
}
