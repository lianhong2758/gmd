package mermaid

import (
	"strconv"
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

// Reserve a contiguous interval for each branch to prevent sibling crossings.
func (d *graphLayout) layoutTree() {
	widths := map[*layoutNode]float64{}
	var size func(*layoutNode) float64
	size = func(v *layoutNode) float64 {
		w := 0.
		for i, e := range v.outgoing {
			if i != 0 {
				w += d.NodeGap
			}
			w += size(e.to)
		}
		widths[v] = max(v.span, w)
		return widths[v]
	}
	var place func(*layoutNode, float64)
	place = func(v *layoutNode, x float64) {
		v.cross = x + widths[v]/2
		total := 0.
		for _, e := range v.outgoing {
			total += widths[e.to] + d.NodeGap
		}
		x = v.cross - (total-d.NodeGap)/2
		for _, e := range v.outgoing {
			place(e.to, x)
			x += widths[e.to] + d.NodeGap
		}
	}
	d.breadth = size(d.nodes[0]) + 16
	place(d.nodes[0], 8)
}
