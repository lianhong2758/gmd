package mermaid

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type card struct {
	title, detail string
	score         int
}
type cardGroup struct {
	name  string
	cards []card
}
type cardDiagram struct {
	kind, title string
	groups      []cardGroup
}

func chartLabel(s string) string { return strings.Join(strings.Fields(labelText(s)), " ") }
func bracketName(s string) string {
	if _, label, ok := strings.Cut(s, "["); ok {
		if !strings.HasSuffix(label, "]") {
			return ""
		}
		s = strings.TrimSuffix(label, "]")
	}
	return chartLabel(s)
}

func parseCards(lines []sourceLine, title string) (*cardDiagram, error) {
	d := &cardDiagram{kind: lines[0].text, title: title}
	if len(lines) > 257 || len(lines) < 2 {
		return nil, lines[0].errorf("expected 1 to 256 chart statements")
	}
	indent := lines[1].indent
	var g *cardGroup
	add := func(name string) {
		d.groups = append(d.groups, cardGroup{name: name})
		g = &d.groups[len(d.groups)-1]
	}
	count := 0
	for _, ln := range lines[1:] {
		s := ln.text
		if d.kind == "kanban" {
			name := bracketName(s)
			if name == "" || ln.indent < indent {
				return nil, ln.errorf("invalid kanban item")
			}
			if ln.indent == indent {
				add(name)
				continue
			}
			g.cards = append(g.cards, card{title: name})
			count++
			continue
		}
		if strings.HasPrefix(s, "title ") {
			d.title = chartLabel(s[6:])
			continue
		}
		if strings.HasPrefix(s, "section ") {
			add(chartLabel(s[8:]))
			continue
		}
		if g == nil {
			add("")
		}
		key, tail, ok := cutOutside(s, ":")
		key = chartLabel(key)
		if d.kind == "journey" {
			value, actors, _ := strings.Cut(tail, ":")
			score, err := strconv.Atoi(strings.TrimSpace(value))
			if !ok || err != nil || score < 1 || score > 5 || key == "" {
				return nil, ln.errorf("expected task: score (1-5): actors")
			}
			g.cards = append(g.cards, card{title: key, detail: chartLabel(actors), score: score})
			count++
			continue
		}
		if key != "" {
			g.cards = append(g.cards, card{title: key})
			count++
		}
		if len(g.cards) == 0 {
			return nil, ln.errorf("event without a period")
		}
		for ok {
			var event string
			event, tail, ok = cutOutside(tail, ":")
			event = chartLabel(event)
			if event == "" {
				return nil, ln.errorf("empty timeline event")
			}
			last := &g.cards[len(g.cards)-1]
			if last.detail != "" {
				last.detail += "\n"
			}
			last.detail += event
		}
	}
	if count == 0 {
		return nil, lines[0].errorf("empty chart")
	}
	return d, nil
}

func (d *cardDiagram) draw(c *gmd.RenderContext, _ Options) (*gmd.Block, error) {
	t := c.Theme
	z := t.BaseFontSize * .85
	w := c.Width
	measure := func(s string) float64 { v, _ := c.MeasureText(s, z); return v }
	tw, _ := c.MeasureText(d.title, z*1.3)
	w = max(w, tw+20)
	top := z * .6
	if d.title != "" {
		top += z * 2.3
	}
	h := top
	col := z * 8
	maxRows := 0
	left, right := 0., 0.
	for _, g := range d.groups {
		maxRows = max(maxRows, len(g.cards))
		col = max(col, measure(g.name)+2*z)
		if g.name != "" {
			h += z * 2.4
		}
		for _, a := range g.cards {
			left = max(left, measure(a.title))
			rw, rh := draw.MeasureLines(c, a.detail, z)
			right = max(right, rw)
			h += max(z*2.5, rh+z)
		}
	}
	if d.kind == "kanban" {
		w = max(w, (max(left+2*z, col)+10)*float64(len(d.groups)))
		h = top + float64(maxRows+1)*z*2.8
	} else {
		w = max(w, left+right+z*6, col)
		if d.kind == "journey" {
			w = max(w, left+right+z*15)
		}
	}
	if z*c.Width/w < 4 || h > 30000 {
		return nil, fmt.Errorf("chart too large")
	}
	b := c.NewBlock(w, h)
	draw.Centered(b, c, d.title, w/2, z*1.35, z*1.3, t.Text)
	y := top
	for i, g := range d.groups {
		ink := draw.XYColor(i, t.Link)
		if d.kind == "kanban" {
			span := w / float64(len(d.groups))
			x := span * float64(i)
			b.DrawRect(gmd.Rect{X: x + 4, Y: top, Width: span - 8, Height: h - top, Radius: 8, Color: t.CodeFill})
			b.DrawRect(gmd.Rect{X: x + 4, Y: top, Width: span - 8, Height: 4, Radius: 2, Color: ink})
			draw.Centered(b, c, g.name, x+span/2, top+1.4*z, z, t.Text)
			for j, a := range g.cards {
				cy := top + float64(j+1)*2.8*z + 1.3*z
				b.DrawRect(gmd.Rect{X: x + 11, Y: cy - z*1.14, Width: span - 22, Height: z * 2.28, Radius: 6, Color: t.Background})
				draw.Centered(b, c, a.title, x+span/2, cy, z, t.Text)
			}
			continue
		}
		if g.name != "" {
			b.DrawRect(gmd.Rect{Y: y, Width: w, Height: z * 2.15, Radius: 5, Color: t.CodeFill})
			draw.Label(b, c, g.name, z, y+z*1.07, z, ink)
			y += z * 2.4
		}
		for _, a := range g.cards {
			rw, rh := draw.MeasureLines(c, a.detail, z)
			step := max(z*2.5, rh+z)
			mid := y + step/2
			draw.Label(b, c, a.title, z, mid, z, t.Text)
			x := left + z*2.5
			if d.kind == "journey" {
				for k := range 5 {
					col := t.Rule
					if k < a.score {
						col = ink
					}
					draw.Circle(b, point{X: x + float64(k)*z*1.2, Y: mid}, z*.38, col)
				}
				draw.Label(b, c, strconv.Itoa(a.score)+"/5", x+6*z, mid, z, t.Text)
				x += 9 * z
			} else {
				b.DrawLine(point{X: x, Y: y}, point{X: x, Y: y + step}, 2, t.Rule)
				draw.Circle(b, point{X: x, Y: mid}, z*.32, ink)
			}
			draw.Centered(b, c, a.detail, x+z+rw/2, mid, z, t.Text)
			y += step
		}
	}
	return b, nil
}
