package mermaid

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var subgroup = regexp.MustCompile(`^subgraph\s+([^\[ ]+)\s*\[(.*)\]$`)

// Parser state is discarded once scopes and style references are resolved.
type flowParser struct {
	*graph
	scope         *graph
	hasGroups     bool
	styles, rules map[string]paint
	classes       map[string][]string
	warn          func(error)
}

func parseFlow(lines []sourceLine, warn func(error)) (*graph, error) {
	root := &flowParser{graph: &graph{index: map[string]*node{}}, styles: map[string]paint{}, classes: map[string][]string{}, rules: map[string]paint{}}
	root.scope = root.graph
	var here sourceLine
	root.warn = func(err error) {
		if warn != nil {
			warn(here.errorf("%w", err))
		}
	}
	var scopes []sourceLine
	for pos := range flowStatements(lines) {
		here = pos
		stmt := here.text
		f := strings.Fields(stmt)
		if len(f) == 0 {
			continue
		}
		if root.dir == "" || f[0] == "direction" {
			if len(f) != 2 || (root.dir == "" && f[0] != "flowchart" && f[0] != "graph") {
				return nil, here.errorf("expected flowchart or graph declaration")
			}
			switch dir := strings.ToUpper(f[1]); dir {
			case "TD", "TB", "LR", "RL", "BT":
				root.scope.dir = dir
			default:
				return nil, here.errorf("unknown direction %q", f[1])
			}
			continue
		}
		switch f[0] {
		case "subgraph":
			id := strings.TrimSpace(stmt[8:])
			title := id
			if m := subgroup.FindStringSubmatch(stmt); m != nil {
				id, title = m[1], m[2]
			}
			if id == "" || len(scopes) >= 12 || root.index[id] != nil || len(root.nodes) >= 256 {
				return nil, here.errorf("invalid or duplicate subgraph")
			}
			v := root.vertex(id, "group")
			v.group = root.scope
			v.label = labelText(title)
			root.scope = &graph{dir: root.scope.dir, owner: v}
			v.subgraph = root.scope
			root.hasGroups = true
			scopes = append(scopes, here)
		case "end":
			if root.scope == root.graph || len(f) != 1 {
				return nil, here.errorf("unexpected end")
			}
			root.scope = root.scope.owner.group
			scopes = scopes[:len(scopes)-1]
		case "style", "classDef", "class", "linkStyle", "click":
			root.directive(f)
		default:
			if err := root.statement(stmt); err != nil {
				return nil, here.errorf("%w", err)
			}
		}
	}
	if len(scopes) != 0 {
		return nil, scopes[len(scopes)-1].errorf("missing subgraph end")
	}
	if len(root.nodes) == 0 {
		return nil, lines[0].errorf("empty flowchart")
	}

	if len(root.styles)+len(root.rules)+len(root.classes) > 0 || root.hasGroups {
		root.organize()
	}
	return root.graph, nil
}

// Each subgraph is laid out independently. Route an external edge in the
// nearest common parent, retaining both real endpoints for the drawing.
func (g *flowParser) organize() {
	nodes, edges := g.nodes, g.edges
	g.nodes = nil
	g.edges = nil
	for _, v := range nodes {
		v.group.nodes = append(v.group.nodes, v)
		style := g.rules["default"]
		for _, name := range g.classes[v.id] {
			style.merge(g.rules[name])
		}
		style.merge(g.styles[v.id])
		if style != (paint{}) {
			v.style = &style
		}
	}
	for _, e := range edges {
		a, z := e.from, e.to
		e.originalFrom, e.originalTo = a, z
		ancestors := map[*graph]*node{}
		for ; a != nil; a = a.group.owner {
			ancestors[a.group] = a
		}
		for ancestors[z.group] == nil {
			z = z.group.owner
		}
		e.from, e.to = ancestors[z.group], z
		z.group.edges = append(z.group.edges, e)
	}
}

func (g *flowParser) statement(s string) error {
	a, s, err := g.nodeList(s)
	if err != nil {
		return err
	}
	for s != "" {
		kind, label := "", ""
		for _, op := range []string{"<-.->", "<-->", "<==>", "-.->", "-->", "---", "==>", "===", "-.-", "~~~"} {
			if strings.HasPrefix(s, op) {
				kind = op
				s = strings.TrimSpace(s[len(op):])
				break
			}
		}
		if kind == "" {
			if len(s) < 2 {
				return fmt.Errorf("expected connector")
			}
			end := map[string]string{"--": "-->", "==": "==>", "-.": ".->"}[s[:2]]
			if end == "" {
				return fmt.Errorf("expected connector")
			}
			var ok bool
			label, s, ok = cutOutside(s[2:], end)
			if !ok || strings.TrimSpace(label) == "" {
				return fmt.Errorf("invalid edge label")
			}
			kind = end
			if end == ".->" {
				kind = "-.->"
			}
		} else if strings.HasPrefix(s, "|") {
			var ok bool
			label, s, ok = cutOutside(s[1:], "|")
			if !ok {
				return fmt.Errorf("unterminated edge label")
			}
		}
		label = labelText(label)
		if len(label) > 512 {
			return fmt.Errorf("edge label too long")
		}
		b, rest, err := g.nodeList(strings.TrimSpace(s))
		if err != nil {
			return err
		}
		if len(g.edges)+len(a)*len(b) > 512 {
			return fmt.Errorf("too many edges")
		}
		for _, v := range a {
			for _, w := range b {
				g.link(v, w, kind, label)
			}
		}
		a, s = b, rest
	}
	return nil
}

func (g *flowParser) nodeList(s string) ([]*node, string, error) {
	var nodes []*node
	for {
		v, rest, err := g.readNode(s)
		if err != nil {
			return nil, "", err
		}
		nodes = append(nodes, v)
		if !strings.HasPrefix(rest, "&") {
			return nodes, rest, nil
		}
		s = strings.TrimSpace(rest[1:])
	}
}

func nodeID(s string) (string, string) {
	i := 0
	for i < len(s) {
		r, n := utf8.DecodeRuneInString(s[i:])
		if r == '-' {
			if strings.HasPrefix(s[i:], "--") || strings.HasPrefix(s[i:], "-.") {
				break
			}
		} else if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			break
		}
		i += n
	}
	return s[:i], strings.TrimSpace(s[i:])
}

var shapes = [][2]string{{"(((", ")))"}, {"([", "])"}, {"((", "))"}, {"[(", ")]"}, {"[[", "]]"}, {"{{", "}}"}, {"[/", "/]"}, {"[\\", "\\]"}, {"[", "]"}, {"(", ")"}, {"{", "}"}, {">", "]"}}

func (g *flowParser) readNode(s string) (*node, string, error) {
	id, s := nodeID(s)
	if id == "" || len(id) > 512 {
		return nil, "", fmt.Errorf("invalid node ID")
	}
	root := g
	v := root.index[id]
	if v == nil {
		if len(root.nodes) >= 256 {
			return nil, "", fmt.Errorf("too many nodes")
		}
		v = root.vertex(id, "[")
		v.group = g.scope
	}
	if strings.HasPrefix(s, "@{") {
		fields, rest, ok := cutOutside(s[2:], "}")
		if !ok {
			return nil, "", fmt.Errorf("unclosed shape")
		}
		for fields != "" {
			part, tail, _ := cutOutside(fields, ",")
			fields = tail
			key, value, _ := strings.Cut(part, ":")
			value = labelText(value)
			switch strings.TrimSpace(key) {
			case "label":
				v.label = value
			case "shape":
				shape := map[string]string{"rect": "[", "rounded": "(", "stadium": "([", "circle": "((", "dbl-circ": "(((", "diamond": "{", "diam": "{", "hex": "{{", "cyl": "[(", "cylinder": "[(", "database": "[(", "subproc": "[[", "lean-r": "[/", "lean-l": "[\\", "notch-rect": ">", "asymmetric": ">"}[value]
				if shape == "" {
					root.warn(fmt.Errorf("unknown shape %q, using rectangle", value))
					shape = "["
				}
				v.shape = shape
			default:
				root.warn(fmt.Errorf("ignored shape option %q", key))
			}
		}
		s = strings.TrimSpace(rest)
	} else {
		for _, pair := range shapes {
			if !strings.HasPrefix(s, pair[0]) {
				continue
			}
			label, rest, ok := cutOutside(s[len(pair[0]):], pair[1])
			if !ok {
				if pair[0] == "[/" || pair[0] == "[\\" || pair[0] == "[(" {
					continue
				}
				return nil, "", fmt.Errorf("unclosed node %s", id)
			}
			v.shape = pair[0]
			v.icon = ""
			v.label = labelText(label)
			s = strings.TrimSpace(rest)
			break
		}
	}
	if strings.HasPrefix(v.label, "fa:fa-") {
		icon, text, _ := strings.Cut(v.label[6:], " ")
		switch icon {
		case "user", "server", "database", "check", "times":
			v.icon = icon
			v.label = strings.TrimSpace(text)
		default:
			root.warn(fmt.Errorf("unsupported icon %q, retaining text", icon))
		}
	}
	if len(v.label) > 1024 {
		return nil, "", fmt.Errorf("node label too long")
	}
	for strings.HasPrefix(s, ":::") {
		name, rest := nodeID(s[3:])
		if name == "" {
			return nil, "", fmt.Errorf("missing class name")
		}
		root.classes[id] = append(root.classes[id], name)
		s = rest
	}
	return v, s, nil
}
