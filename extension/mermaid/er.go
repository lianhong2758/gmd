package mermaid

import (
	"regexp"
	"strings"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type entity struct{ fields [][4]string }
type cardinality struct{ left, right string }

var erRelation = regexp.MustCompile(`^("[^"]+"|[\pL\pN_-]+)\s*(\|o|\|\||\}o|\}\|)(--|\.\.)(o\||\|\||o\{|\|\{)\s*("[^"]+"|[\pL\pN_-]+)\s*:\s*(.+)$`)
var erEntity = regexp.MustCompile(`^("[^"]+"|[\pL\pN_-]+)\s*(?:\[([^\]]+)\])?\s*(\{)?$`)
var erAttribute = regexp.MustCompile(`^([\pL\pN_()[\]-]+)\s+([\pL\pN_*-]+)(?:\s+((?:PK|FK|UK)(?:\s*,\s*(?:PK|FK|UK))*))?(?:\s+"([^"]*)")?$`)

func parseER(lines []sourceLine) (*graph, error) {
	g := &graph{dir: "TD", index: map[string]*node{}}
	var current *node
	var opening sourceLine
	header := false
	for _, ln := range lines {
		s := ln.text

		if !header {
			if s != "erDiagram" {
				return nil, ln.errorf("expected erDiagram")
			}
			header = true
			continue
		}
		if len(s) > 1024 {
			return nil, ln.errorf("line too long")
		}
		if current != nil {
			if s == "}" {
				current = nil
				continue
			}
			m := erAttribute.FindStringSubmatch(s)
			if m == nil {
				return nil, ln.errorf("invalid attribute")
			}
			current.entity.fields = append(current.entity.fields, [4]string{m[1], m[2], strings.ReplaceAll(m[3], " ", ""), m[4]})
		} else if strings.HasPrefix(s, "direction ") {
			g.dir = strings.TrimSpace(s[10:])
			switch g.dir {
			case "TD", "TB", "LR", "BT", "RL":
			default:
				return nil, ln.errorf("invalid direction")
			}
		} else if m := erRelation.FindStringSubmatch(s); m != nil {
			a, z := g.vertex(labelText(m[1]), "er"), g.vertex(labelText(m[5]), "er")
			kind := "---"
			if m[3] == ".." {
				kind = "dashed"
			}
			g.link(a, z, kind, labelText(m[6])).relation = &cardinality{m[2], m[4]}
		} else if m := erEntity.FindStringSubmatch(s); m != nil {
			v := g.vertex(labelText(m[1]), "er")
			if m[2] != "" {
				v.label = labelText(m[2])
			}
			if m[3] != "" {
				current = v
				opening = ln
			}
		} else {
			return nil, ln.errorf("invalid ER statement")
		}
		if len(g.nodes) > 256 || len(g.edges) > 512 {
			return nil, ln.errorf("ER diagram too large")
		}
	}
	if current != nil {
		return nil, opening.errorf("unclosed entity %s", current.label)
	}
	if len(g.nodes) == 0 {
		return nil, lines[0].errorf("empty ER diagram")
	}
	return g, nil
}

func (v *layoutNode) erSize(c *gmd.RenderContext, size float64) (float64, float64) {
	v.cols = new([4]float64)
	v.lineHeight = size * 1.6
	for _, row := range v.entity.fields {
		for j, col := range row {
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
	return max(w, 120, v.tw+32), v.th + 20 + float64(len(v.entity.fields))*v.lineHeight
}

func (v *layoutNode) drawER(b *gmd.Block, c *gmd.RenderContext, p point, w, h, size float64) {
	t := c.Theme
	x, y := p.X-w/2, p.Y-h/2
	draw.Frame(b, gmd.Rect{X: x, Y: y, Width: w, Height: h, Radius: 4, Color: t.Link}, 1.5, 3, t.CodeFill)
	draw.Centered(b, c, v.label, p.X, y+10+v.th/2, size, t.Link)
	y += v.th + 18
	for i, row := range v.entity.fields {
		fill := t.Background
		if i%2 != 0 {
			fill = t.CodeFill
		}
		b.DrawRect(gmd.Rect{X: x + 1.5, Y: y, Width: w - 3, Height: v.lineHeight, Color: fill})
		b.DrawLine(point{X: x + 1.5, Y: y}, point{X: x + w - 1.5, Y: y}, 1, t.Rule)
		left := x
		for j, col := range row {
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
				draw.Label(b, c, col, left+9, y+v.lineHeight/2, size*.82, ink)
			}
			left += v.cols[j]
		}
		y += v.lineHeight
	}
}

func (d *graphLayout) erConnector(b *gmd.Block, pts []point, e *layoutEdge, ink, bg string) {
	draw.Connector(b, pts, e.kind, ink, d.LineWidth, false)
	for i, marker := range []string{e.relation.left, e.relation.right} {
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
				draw.Circle(b, p, r, col)
			}
		} else {
			b.DrawLine(at(15, -7), at(15, 7), 1.8, ink)
		}
	}
}
