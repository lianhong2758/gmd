package mermaid

// Only layout objects own mutable data. A single lookup spans nested groups
// so cross-group connectors still target the original node.
type layoutNode struct {
	*node
	group, child              *graphLayout
	outgoing                  []*layoutEdge
	parents                   []*layoutNode
	cols                      *[4]float64
	lineHeight, rowDepth      float64
	outer                     bool
	visit                     uint8
	rank                      int
	cross, along, span, depth float64
	tw, th                    float64
}

type layoutEdge struct {
	*edge
	route                    *edgeRoute
	from, to                 *layoutNode
	originalFrom, originalTo *layoutNode
	back                     bool
	tw, th                   float64
}

func newGraphLayout(g *graph, owner *layoutNode, index map[*node]*layoutNode) *graphLayout {
	d := &graphLayout{dir: g.dir, tree: g.tree, owner: owner, nodes: make([]*layoutNode, len(g.nodes)), edges: make([]*layoutEdge, len(g.edges))}
	nodes := make([]layoutNode, len(g.nodes))
	for i, v := range g.nodes {
		n := &nodes[i]
		n.node, n.group = v, d
		d.nodes[i], index[v] = n, n
		if v.subgraph != nil {
			n.child = newGraphLayout(v.subgraph, n, index)
		}
	}
	edges := make([]layoutEdge, len(g.edges))
	for i, link := range g.edges {
		e := &edges[i]
		e.edge = link
		e.from, e.to = index[link.from], index[link.to]
		e.originalFrom, e.originalTo = index[link.originalFrom], index[link.originalTo]
		e.from.outgoing = append(e.from.outgoing, e)
		d.edges[i] = e
	}
	return d
}
