package mermaid

type graph struct {
	dir   string
	nodes []*node
	index map[string]*node
	edges []*edge
}
type node struct {
	attributes, methods       []string
	lineHeight                float64
	rowDepth                  float64
	outer                     bool
	label, shape              string
	outgoing                  []*edge
	parents                   []*node
	rank                      int
	cross, along, span, depth float64
	tw, th                    float64
}
type edge struct {
	from, to    *node
	kind, label string
	back        bool
	tw, th      float64
}

// Class and state diagrams share the flowchart ranker and edge routing.
// 类图和状态图复用流程图的分层及连线路径。
func (g *graph) vertex(id, shape string) *node {
	if v := g.index[id]; v != nil {
		return v
	}
	v := &node{shape: shape, label: id}
	g.index[id] = v
	g.nodes = append(g.nodes, v)
	return v
}

func (g *graph) link(a, z *node, kind, label string) {
	e := &edge{from: a, to: z, kind: kind, label: label}
	a.outgoing = append(a.outgoing, e)
	g.edges = append(g.edges, e)
}
