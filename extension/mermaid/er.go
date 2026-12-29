package mermaid

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/lianhong2758/gmd"
)

var erRelation = regexp.MustCompile(`^("[^"]+"|[\pL\pN_-]+)\s*(\|o|\|\||\}o|\}\|)(--|\.\.)(o\||\|\||o\{|\|\{)\s*("[^"]+"|[\pL\pN_-]+)\s*:\s*(.+)$`)
var erEntity = regexp.MustCompile(`^("[^"]+"|[\pL\pN_-]+)\s*(?:\[([^\]]+)\])?\s*(\{)?$`)
var erAttribute = regexp.MustCompile(`^([\pL\pN_()[\]-]+)\s+([\pL\pN_*-]+)(?:\s+((?:PK|FK|UK)(?:\s*,\s*(?:PK|FK|UK))*))?(?:\s+"([^"]*)")?$`)

func parseER(src string) (*graph, error) {
	g := &graph{dir: "TD", index: map[string]*node{}}
	var current *node
	header := false
	for i, line := range strings.Split(src, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "%%") {
			continue
		}
		if !header {
			if s != "erDiagram" {
				return nil, fmt.Errorf("line %d: expected erDiagram", i+1)
			}
			header = true
			continue
		}
		if len(s) > 1024 {
			return nil, fmt.Errorf("line %d too long", i+1)
		}
		if current != nil {
			if s == "}" {
				current = nil
				continue
			}
			m := erAttribute.FindStringSubmatch(s)
			if m == nil {
				return nil, fmt.Errorf("line %d: invalid attribute", i+1)
			}
			current.attributes = append(current.attributes, strings.Join([]string{m[1], m[2], strings.ReplaceAll(m[3], " ", ""), m[4]}, "\t"))
		} else if strings.HasPrefix(s, "direction ") {
			g.dir = strings.TrimSpace(s[10:])
			switch g.dir {
			case "TD", "TB", "LR", "BT", "RL":
			default:
				return nil, fmt.Errorf("line %d: invalid direction", i+1)
			}
		} else if m := erRelation.FindStringSubmatch(s); m != nil {
			a, z := g.vertex(labelText(m[1]), "er"), g.vertex(labelText(m[5]), "er")
			kind := "---"
			if m[3] == ".." {
				kind = "dashed"
			}
			g.link(a, z, kind, labelText(m[6]))
			e := g.edges[len(g.edges)-1]
			e.left = m[2]
			e.right = m[4]
		} else if m := erEntity.FindStringSubmatch(s); m != nil {
			v := g.vertex(labelText(m[1]), "er")
			if m[2] != "" {
				v.label = labelText(m[2])
			}
			if m[3] != "" {
				current = v
			}
		} else {
			return nil, fmt.Errorf("line %d: invalid ER statement", i+1)
		}
		if len(g.nodes) > 256 || len(g.edges) > 512 {
			return nil, fmt.Errorf("ER diagram too large")
		}
	}
	if current != nil {
		return nil, fmt.Errorf("unclosed entity %s", current.label)
	}
	if len(g.nodes) == 0 {
		return nil, fmt.Errorf("empty ER diagram")
	}
	return g, nil
}

func (v *node) erSize(c *gmd.RenderContext, size float64) (float64, float64) {
	v.lineHeight = size * 1.6
	for _, row := range v.attributes {
		for j, col := range strings.Split(row, "\t") {
			if col == "" {
				continue
			}
			w, h := c.MeasureText(col, size*.82)
			v.cols[j] = max(v.cols[j], w+18)
			v.lineHeight = max(v.lineHeight, h+8)
		}
	}
	w := 0.
	for _, width := range v.cols {
		w += width
	}
	return max(w, 120, v.tw+32), v.th + 20 + float64(len(v.attributes))*v.lineHeight
}

func (v *node) drawER(b *gmd.Block, c *gmd.RenderContext, p point, w, h, size float64) {
	t := c.Theme
	x, y := p.X-w/2, p.Y-h/2
	b.DrawRect(gmd.Rect{X: x, Y: y, Width: w, Height: h, Color: t.Link, Radius: 4})
	b.DrawRect(gmd.Rect{X: x + 1.5, Y: y + 1.5, Width: w - 3, Height: h - 3, Color: t.CodeFill, Radius: 3})
	centered(b, c, v.label, p.X, y+10+v.th/2, size, t.Link)
	y += v.th + 18
	for i, row := range v.attributes {
		fill := t.Background
		if i%2 != 0 {
			fill = t.CodeFill
		}
		b.DrawRect(gmd.Rect{X: x + 1.5, Y: y, Width: w - 3, Height: v.lineHeight, Color: fill})
		b.DrawLine(point{X: x + 1.5, Y: y}, point{X: x + w - 1.5, Y: y}, 1, t.Rule)
		left := x
		for j, col := range strings.Split(row, "\t") {
			if v.cols[j] == 0 {
				continue
			}
			if j > 0 {
				b.DrawLine(point{X: left, Y: y}, point{X: left, Y: y + v.lineHeight}, 1, t.Rule)
			}
			if col != "" {
				ink := t.Text
				if j == 2 {
					ink = t.Link
				}
				_, lh := c.MeasureText(col, size*.82)
				b.DrawText(left+9, y+(v.lineHeight-lh)/2, col, size*.82, ink)
			}
			left += v.cols[j]
		}
		y += v.lineHeight
	}
}

func (d *diagram) erConnector(b *gmd.Block, pts []point, e *edge, ink, bg string) {
	d.connect(b, pts, e.kind, ink)
	for i, marker := range []string{e.left, e.right} {
		a, z := pts[0], pts[1]
		if i != 0 {
			a, z = pts[len(pts)-1], pts[len(pts)-2]
		}
		dx, dy := 0., 0.
		if z.X > a.X {
			dx = 1
		} else if z.X < a.X {
			dx = -1
		}
		if z.Y > a.Y {
			dy = 1
		} else if z.Y < a.Y {
			dy = -1
		}
		at := func(u, v float64) point { return point{X: a.X + u*dx - v*dy, Y: a.Y + u*dy + v*dx} }
		if strings.ContainsAny(marker, "{}") {
			for _, k := range []float64{-7, 7} {
				b.DrawLine(at(0, k), at(11, 0), 1.8, ink)
			}
		} else {
			b.DrawLine(at(6, -7), at(6, 7), 1.8, ink)
		}
		if strings.Contains(marker, "o") {
			p := at(16, 0)
			for j, col := range []string{ink, bg} {
				r := 5. - float64(j)*1.6
				b.DrawEllipse(gmd.Rect{X: p.X - r, Y: p.Y - r, Width: 2 * r, Height: 2 * r, Color: col})
			}
		} else {
			b.DrawLine(at(15, -7), at(15, 7), 1.8, ink)
		}
	}
}
