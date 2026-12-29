package mermaid

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type paint struct {
	fill, stroke, text string
	width              float64
	dashed             bool
}

func (p *paint) merge(q paint) {
	if q.fill != "" {
		p.fill = q.fill
	}
	if q.stroke != "" {
		p.stroke = q.stroke
	}
	if q.text != "" {
		p.text = q.text
	}
	if q.width != 0 {
		p.width = q.width
	}
	p.dashed = p.dashed || q.dashed
}

func (e *edge) applyStyle(p paint) {
	if e.style == nil {
		e.style = new(paint)
	}
	e.style.merge(p)
}

func (g *flowParser) directive(f []string) {
	if len(f) < 3 || f[0] == "click" {
		g.warn(fmt.Errorf("ignored directive %s", f[0]))
		return
	}
	ids := strings.Split(f[1], ",")
	if len(ids) > 512 || len(f[2]) > 2048 {
		g.warn(fmt.Errorf("oversized style directive"))
		return
	}
	if f[0] == "class" {
		for _, id := range ids {
			g.classes[id] = append(g.classes[id], strings.Split(f[2], ",")...)
		}
		return
	}
	var p paint
	for _, item := range strings.Split(strings.Join(f[2:], " "), ",") {
		key, value, _ := strings.Cut(item, ":")
		value = strings.TrimSpace(value)
		col := draw.CSSColor(value)
		switch strings.TrimSpace(key) {
		case "fill":
			if col != "" {
				p.fill = col
				continue
			}
		case "stroke":
			if col != "" {
				p.stroke = col
				continue
			}
		case "color":
			if col != "" {
				p.text = col
				continue
			}
		case "stroke-width":
			w, err := strconv.ParseFloat(strings.TrimSuffix(value, "px"), 64)
			if err == nil && w > 0 && w <= 10 {
				p.width = w
				continue
			}
		case "stroke-dasharray":
			if f[0] == "linkStyle" {
				p.dashed = true
				continue
			}
		}
		g.warn(fmt.Errorf("ignored style %q", item))
	}
	for _, id := range ids {
		switch f[0] {
		case "linkStyle":
			if id == "default" {
				for _, e := range g.edges {
					e.applyStyle(p)
				}
				continue
			}
			i, err := strconv.Atoi(id)
			if err != nil || i < 0 || i >= len(g.edges) {
				g.warn(fmt.Errorf("invalid link index %s", id))
				continue
			}
			g.edges[i].applyStyle(p)
		default:
			m := g.styles
			if f[0] == "classDef" {
				m = g.rules
			}
			q := m[id]
			q.merge(p)
			m[id] = q
		}
	}
}
