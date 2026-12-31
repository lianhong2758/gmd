package mermaid

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	"github.com/lianhong2758/gmd"
	"strings"
)

// Indentation, rather than a fixed number of spaces, defines the tree.
func parseMindmap(lines []sourceLine) (*graph, error) {
	g := &graph{dir: "TD", index: map[string]*node{}, tree: true}
	type level struct {
		indent int
		v      *node
	}
	var stack []level
	header := false
	for _, ln := range lines {
		s := ln.text

		if !header {
			if s != "mindmap" {
				return nil, ln.errorf("expected mindmap")
			}
			header = true
			continue
		}
		if len(g.nodes) >= 256 || len(s) > 1024 {
			return nil, ln.errorf("mindmap too large")
		}
		indent := ln.indent
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 && len(g.nodes) > 0 {
			return nil, ln.errorf("multiple mindmap roots")
		}
		v := g.vertex(strconv.Itoa(ln.number), "(")
		v.label = labelText(s)
		id, rest := nodeID(s)
		if id != "" && rest != "" && !strings.ContainsAny(s[len(id):len(id)+1], " \t") {
			for _, pair := range shapes {
				if !strings.HasPrefix(rest, pair[0]) {
					continue
				}
				if !strings.HasSuffix(rest, pair[1]) || len(rest) < len(pair[0])+len(pair[1]) {
					return nil, ln.errorf("unclosed mindmap node")
				}
				v.shape = pair[0]
				v.label = labelText(rest[len(pair[0]) : len(rest)-len(pair[1])])
				break
			}
		}
		if len(stack) > 0 {
			g.link(stack[len(stack)-1].v, v, "---", "")
		}
		stack = append(stack, level{indent, v})
	}
	if len(g.nodes) == 0 {
		return nil, lines[0].errorf("empty mindmap")
	}
	return g, nil
}

// Reserve disjoint vertical intervals for subtrees. Assign the tallest
// branches first, then keep source order on each side of the root.
func (d *graphLayout) layoutTree() {
	root := d.nodes[0]
	gap := max(d.NodeGap*.55, d.FontSize*.65)
	step := max(d.RankGap, d.FontSize*2)
	height := map[*layoutNode]float64{}
	var measure func(*layoutNode) float64
	measure = func(v *layoutNode) float64 {
		h := 0.
		for i, e := range v.outgoing {
			if i > 0 {
				h += gap
			}
			h += measure(e.to)
		}
		height[v] = max(h, v.depth)
		return height[v]
	}
	measure(root)
	order := slices.Clone(root.outgoing)
	slices.SortStableFunc(order, func(a, b *layoutEdge) int { return cmp.Compare(height[b.to], height[a.to]) })
	var totals [2]float64
	side := map[*layoutNode]int{}
	for _, e := range order {
		i := 0
		if totals[1] < totals[0] {
			i = 1
		}
		side[e.to] = i
		if totals[i] > 0 {
			totals[i] += d.NodeGap
		}
		totals[i] += height[e.to]
	}
	const pad = 12.
	d.length = max(root.depth, totals[0], totals[1]) + 2*pad
	root.cross, root.along = 0, d.length/2
	left, right := -root.span/2, root.span/2
	var place func(*layoutNode, float64, float64, float64)
	place = func(v *layoutNode, edge, y, sign float64) {
		v.cross = edge + sign*(step+v.span/2)
		v.along = y + height[v]/2
		left = min(left, v.cross-v.span/2)
		right = max(right, v.cross+v.span/2)
		h := -gap
		for _, e := range v.outgoing {
			h += height[e.to] + gap
		}
		top := v.along - h/2
		for _, e := range v.outgoing {
			place(e.to, v.cross+sign*v.span/2, top, sign)
			top += height[e.to] + gap
		}
	}
	cursor := [2]float64{(d.length - totals[0]) / 2, (d.length - totals[1]) / 2}
	for _, e := range root.outgoing {
		i := side[e.to]
		sign := float64(i*2 - 1)
		place(e.to, sign*root.span/2, cursor[i], sign)
		cursor[i] += height[e.to] + d.NodeGap
	}
	for _, v := range d.nodes {
		v.cross += pad - left
	}
	d.breadth = right - left + 2*pad
}

func (d *graphLayout) drawTree(c *gmd.RenderContext) *gmd.Block {
	b := c.NewBlock(d.breadth, d.length)
	root := d.nodes[0]
	colors := []string{"#21845b", "#b86a0b", "#c94753", "#346dc1", "#8556b3", "#12828c"}
	styles := map[*layoutNode]paint{root: {fill: "#324866", stroke: "#324866", text: "#ffffff"}}
	var connect func(*layoutNode, int)
	connect = func(v *layoutNode, branch int) {
		for i, e := range v.outgoing {
			if v == root {
				branch = i % len(colors)
			}
			z := e.to
			ink := colors[branch]
			st := paint{fill: c.Theme.Background, stroke: ink, text: c.Theme.Text, width: 1.6}
			if len(z.outgoing) > 0 || v == root {
				st.fill = ink
				st.text = "#ffffff"
			}
			styles[z] = st
			sign := 1.
			if z.cross < v.cross {
				sign = -1
			}
			// All turns stay in the gap between columns, away from sibling labels.
			x1, x2 := v.cross+sign*v.span/2, z.cross-sign*z.span/2
			width := d.LineWidth * max(1., 3.5-float64(v.rank)*1.25)
			// Draw one continuous ribbon so adjacent line segments have no raster seams.
			const steps = 32
			var ribbon [2 * (steps + 3)]point
			pair := func(j int, x, y, dx, dy float64) {
				k := width / (2 * math.Hypot(dx, dy))
				ribbon[j] = point{X: x - dy*k, Y: y + dx*k}
				ribbon[len(ribbon)-1-j] = point{X: x + dy*k, Y: y - dx*k}
			}
			pair(0, v.cross, v.along, sign, 0)
			for j := 0; j <= steps; j++ {
				t := float64(j) / steps
				dy := z.along - v.along
				pair(j+1, x1+(x2-x1)*t, v.along+dy*t*t*(3-2*t), x2-x1, dy*6*t*(1-t))
			}
			pair(steps+2, z.cross, z.along, sign, 0)
			b.DrawPolygon(ribbon[:], ink)
			connect(z, branch)
		}
	}
	connect(root, 0)
	for _, v := range d.nodes {
		item, nodeCopy := *v, *v.node
		style := styles[v]
		nodeCopy.style = &style
		item.node = &nodeCopy
		d.drawNode(b, c, &item, point{X: v.cross, Y: v.along}, v.span, v.depth)
	}
	return b
}
