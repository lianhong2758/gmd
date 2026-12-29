package mermaid

import (
	"fmt"
	"strconv"
	"strings"
)

// Indentation, rather than a fixed number of spaces, defines the tree.
func parseMindmap(src string) (*graph, error) {
	g := &graph{dir: "TD", index: map[string]*node{}, tree: true}
	type level struct {
		indent int
		v      *node
	}
	var stack []level
	header := false
	for i, line := range strings.Split(src, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "%%") {
			continue
		}
		if !header {
			if s != "mindmap" {
				return nil, fmt.Errorf("line %d: expected mindmap", i+1)
			}
			header = true
			continue
		}
		if len(g.nodes) >= 256 || len(s) > 1024 {
			return nil, fmt.Errorf("line %d: mindmap too large", i+1)
		}
		indent := 0
		for _, r := range line {
			if r == ' ' {
				indent++
			} else if r == '\t' {
				indent += 4
			} else {
				break
			}
		}
		for len(stack) > 0 && stack[len(stack)-1].indent >= indent {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 && len(g.nodes) > 0 {
			return nil, fmt.Errorf("line %d: multiple mindmap roots", i+1)
		}
		v := g.vertex(strconv.Itoa(i), "(")
		v.label = labelText(s)
		id, rest := nodeID(s)
		if id != "" && rest != "" && !strings.ContainsAny(s[len(id):len(id)+1], " \t") {
			for _, pair := range shapes {
				if !strings.HasPrefix(rest, pair[0]) {
					continue
				}
				if !strings.HasSuffix(rest, pair[1]) || len(rest) < len(pair[0])+len(pair[1]) {
					return nil, fmt.Errorf("line %d: unclosed mindmap node", i+1)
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
		return nil, fmt.Errorf("empty mindmap")
	}
	return g, nil
}

// Reserve a contiguous interval for each branch to prevent sibling crossings.
func (d *diagram) layoutTree() {
	widths := map[*node]float64{}
	var size func(*node) float64
	size = func(v *node) float64 {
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
	var place func(*node, float64)
	place = func(v *node, x float64) {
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
