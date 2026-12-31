package container

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"

	"github.com/lianhong2758/gmd"
)

type style struct {
	fill, border, accent, align, valign                          string
	paddingX, paddingY, gap, radius, stroke, minHeight, minWidth float64
	columns                                                      int
	shadow, equal                                                bool
}

func dimension(s string, total float64) (float64, error) {
	if s == "" || s == "auto" {
		return total, nil
	}
	percent := strings.HasSuffix(s, "%")
	unit := "px"
	if percent {
		unit = "%"
	}
	n, err := strconv.ParseFloat(strings.TrimSuffix(s, unit), 64)
	if err != nil || !(n > 0 && n <= 100000) || percent && n > 100 {
		return 0, fmt.Errorf("invalid width %q", s)
	}
	if percent {
		return total * n / 100, nil
	}
	return min(total, n), nil
}

func color(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	_, err := strconv.ParseUint(s[1:], 16, 24)
	return err == nil
}

func parse(c *gmd.ContainerContext, n gmd.ContainerNode) (style, error) {
	t := &c.Theme
	em := t.BaseFontSize
	s := style{align: cmp.Or(c.Align, "left"), valign: "top", gap: em * .65, columns: 2, minWidth: em * 7, equal: true}
	switch n.Name {
	case "row":
		s.minWidth = em * 12
	case "timeline":
		s.accent = t.Link
	case "center":
		s.align = "center"
	case "card", "details", "stat":
		s.paddingX, s.paddingY, s.radius, s.stroke = em*.85, em*.7, em*.65, 1
		s.fill, s.border = t.Background, t.Rule
		if n.Name == "stat" {
			s.align = "center"
			s.fill = t.QuoteFill
			s.stroke = 0
		}
	case "hero":
		s.paddingX, s.paddingY, s.radius = em*1.25, em, em*.75
		s.fill, t.Text = "#2555a5", "#ffffff"
	case "badge":
		s.paddingX, s.paddingY, s.radius = em*.55, em*.18, em
		s.fill = t.QuoteFill
	case "info", "tip", "success", "warning", "danger", "note", "important", "caution":
		s.paddingX, s.paddingY, s.radius = em, em*.65, em*.4
		s.fill = t.QuoteFill
		switch n.Name {
		case "tip", "success":
			s.accent = "#15966a"
		case "warning":
			s.accent = "#d28a14"
		case "danger", "caution":
			s.accent = "#d84e59"
		case "important":
			s.accent = "#895acd"
		default:
			s.accent = "#3677d4"
		}
	case "progress":
		s.accent = t.Link
	}
	a := n.Attrs
	for key, v := range a {
		switch key {
		case "background", "color", "border", "accent":
			if !color(v) {
				return s, fmt.Errorf("expected #RRGGBB for %s", key)
			}
			switch key {
			case "background":
				s.fill = v
			case "color":
				t.Text = v
			case "border":
				s.border = v
			case "accent":
				s.accent = v
			}
		case "align":
			if v != "left" && v != "right" && v != "center" {
				return s, fmt.Errorf("invalid align %q", v)
			}
			s.align = v
		case "valign":
			if v != "top" && v != "middle" && v != "bottom" {
				return s, fmt.Errorf("invalid valign %q", v)
			}
			s.valign = v
		case "columns":
			k, e := strconv.Atoi(v)
			if e != nil || k < 1 || k > 64 {
				return s, fmt.Errorf("columns must be 1..64")
			}
			s.columns = k
		case "equalHeight", "shadow":
			b, e := strconv.ParseBool(v)
			if e != nil {
				return s, e
			}
			if key == "shadow" {
				s.shadow = b
			} else {
				s.equal = b
			}
		case "width":
			if _, e := dimension(v, c.Width); e != nil {
				return s, e
			}
		case "value", "max":
			if n.Name != "progress" && (n.Name != "stat" || key == "max") {
				return s, fmt.Errorf("unexpected %s", key)
			}
		case "title":
		case "padding", "paddingX", "paddingY", "gap", "radius", "borderWidth", "fontSize", "minWidth", "minHeight", "lineHeight":
			f, e := strconv.ParseFloat(strings.TrimSuffix(v, "px"), 64)
			if e != nil || !(f >= 0 && f <= 1024) {
				return s, fmt.Errorf("invalid %s", key)
			}
			switch key {
			case "padding":
				if _, ok := a["paddingX"]; !ok {
					s.paddingX = f
				}
				if _, ok := a["paddingY"]; !ok {
					s.paddingY = f
				}
			case "paddingX":
				s.paddingX = f
			case "paddingY":
				s.paddingY = f
			case "gap":
				s.gap = f
				t.BlockGap = f
				t.ParagraphGap = f
			case "radius":
				s.radius = f
			case "borderWidth":
				s.stroke = f
			case "fontSize":
				t.BaseFontSize = f
			case "lineHeight":
				t.BaseLineHeight = f
			case "minWidth":
				s.minWidth = f
			case "minHeight":
				s.minHeight = f
			}
		default:
			return s, fmt.Errorf("unknown attribute %q", key)
		}
	}
	if a["border"] != "" && a["borderWidth"] == "" {
		s.stroke = 1
	}
	if s.stroke > 0 {
		s.border = cmp.Or(s.border, t.Rule)
		s.fill = cmp.Or(s.fill, t.Background)
	}
	if s.shadow {
		s.fill = cmp.Or(s.fill, t.Background)
	}
	if s.fill != "" {
		t.Background = s.fill
	}
	c.Align = s.align
	return s, t.Validate()
}
