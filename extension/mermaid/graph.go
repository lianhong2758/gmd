package mermaid

type graph struct {
	dir   string
	tree  bool
	owner *node
	nodes []*node
	index map[string]*node
	edges []*edge
}

// Diagram-specific payloads are allocated only for their respective shapes.
type node struct {
	id, label, shape string
	group, subgraph  *graph
	icon             string
	style            *paint
	class            *classMembers
	entity           *entity
}

type edge struct {
	from, to                 *node
	originalFrom, originalTo *node
	style                    *paint
	relation                 *cardinality
	kind, label              string
}

// Class and state diagrams share the flowchart ranker and edge routing.
// 类图和状态图复用流程图的分层及连线路径。
func (g *graph) vertex(id, shape string) *node {
	if v := g.index[id]; v != nil {
		return v
	}
	v := &node{id: id, group: g, shape: shape, label: id}
	switch shape {
	case "class":
		v.class = &classMembers{}
	case "er":
		v.entity = &entity{}
	}
	g.index[id] = v
	g.nodes = append(g.nodes, v)
	return v
}

func (g *graph) link(a, z *node, kind, label string) *edge {
	e := &edge{from: a, to: z, kind: kind, label: label}
	g.edges = append(g.edges, e)
	return e
}
