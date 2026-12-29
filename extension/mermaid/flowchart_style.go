package mermaid

import (
	"fmt"
	"strconv"
	"strings"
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

func cssColor(s string) string {
	s = strings.ToLower(s)
	if !strings.HasPrefix(s, "#") {
		return map[string]string{"red": "#ff0000", "green": "#008000", "blue": "#0000ff", "white": "#ffffff", "black": "#000000", "gray": "#808080", "grey": "#808080", "orange": "#ffa500", "yellow": "#ffff00", "purple": "#800080", "pink": "#ffc0cb", "lightblue": "#add8e6", "lightgreen": "#90ee90"}[s]
	}
	if len(s) == 4 {
		s = "#" + strings.Repeat(s[1:2], 2) + strings.Repeat(s[2:3], 2) + strings.Repeat(s[3:4], 2)
	}
	if len(s) != 7 {
		return ""
	}
	if _, err := strconv.ParseUint(s[1:], 16, 24); err != nil {
		return ""
	}
	return s
}

func (g *graph) directive(f []string) {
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
		col := cssColor(value)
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
					e.style.merge(p)
				}
				continue
			}
			i, err := strconv.Atoi(id)
			if err != nil || i < 0 || i >= len(g.edges) {
				g.warn(fmt.Errorf("invalid link index %s", id))
				continue
			}
			g.edges[i].style.merge(p)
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
