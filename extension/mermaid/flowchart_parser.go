package mermaid

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

func parseFlowchart(src string) (*graph, error) { return parseFlow(src, func(error) {}) }

var subgroup = regexp.MustCompile("^subgraph\\s+([^\\[ ]+)\\s*\\[(.*)\\]$")
var br = regexp.MustCompile("(?i)<br\\s*/?>")

var unescapeLabel = strings.NewReplacer("\\\"", "\"", "\\n", "\n", "\\;", ";", "\\]", "]")

func labelText(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
	}
	if strings.Contains(s, "\\") {
		s = unescapeLabel.Replace(s)
	}
	if strings.Contains(s, "<") {
		s = br.ReplaceAllString(s, "\n")
	}
	return s
}

// Ignore separators within quoted strings, escaped text and node delimiters.
func cutOutside(s, sep string) (string, string, bool) {
	quote := false
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && !strings.HasPrefix(s[i:], sep) {
			i++
			continue
		}
		if s[i] == '"' {
			quote = !quote
			continue
		}
		if !quote && strings.HasPrefix(s[i:], sep) {
			return s[:i], s[i+len(sep):], true
		}
	}
	return s, "", false
}

func statements(s string) []string {
	if !strings.Contains(s, ";") {
		return []string{s}
	}
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == ';' {
			out = append(out, s[start:i])
			start = i + 1
			continue
		}
		var end string
		switch s[i] {
		case '"', '|':
			end = s[i : i+1]
		case '[':
			end = "]"
		case '(':
			end = ")"
		case '{':
			end = "}"
		default:
			continue
		}
		if end == "\"" {
			for i++; i < len(s); i++ {
				if s[i] == '\\' {
					i++
					continue
				}
				if s[i] == '"' {
					break
				}
			}
		} else if _, tail, ok := cutOutside(s[i+1:], end); ok {
			i = len(s) - len(tail) - 1
		}
	}
	return append(out, s[start:])
}

func openQuote(s string) bool {
	open := false
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == '"' {
			open = !open
		}
	}
	return open
}

func parseFlow(src string, warn func(error)) (*graph, error) {
	root := &graph{index: map[string]*node{}, styles: map[string]paint{}, classes: map[string][]string{}, rules: map[string]paint{}}
	root.root = root
	line := 0
	root.warn = func(err error) { warn(fmt.Errorf("line %d: %w", line, err)) }
	g := root
	depth := 0
	lines := strings.Split(src, "\n")
	for i := 0; i < len(lines); i++ {
		line = i + 1
		s := strings.TrimSpace(lines[i])
		if s == "" || strings.HasPrefix(s, "%%") {
			continue
		}
		for openQuote(s) && i+1 < len(lines) && len(s) < 4096 {
			i++
			s += "\n" + strings.TrimSpace(lines[i])
		}

		for _, stmt := range statements(s) {
			stmt = strings.TrimSpace(stmt)
			f := strings.Fields(stmt)
			if len(f) == 0 {
				continue
			}
			if root.dir == "" || f[0] == "direction" {
				if len(f) != 2 || (root.dir == "" && f[0] != "flowchart" && f[0] != "graph") {
					return nil, fmt.Errorf("line %d: expected flowchart or graph declaration", line)
				}
				switch dir := strings.ToUpper(f[1]); dir {
				case "TD", "TB", "LR", "RL", "BT":
					g.dir = dir
				default:
					return nil, fmt.Errorf("line %d: unknown direction %q", line, f[1])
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
				if id == "" || depth >= 12 || root.index[id] != nil || len(root.nodes) >= 256 {
					return nil, fmt.Errorf("line %d: invalid or duplicate subgraph", line)
				}
				v := root.vertex(id, "group")
				v.group = g
				v.label = labelText(title)
				g = &graph{dir: g.dir, owner: v, root: root}
				v.child = &diagram{graph: g}
				root.hasGroups = true
				depth++
			case "end":
				if g == root || len(f) != 1 {
					return nil, fmt.Errorf("line %d: unexpected end", line)
				}
				g = g.owner.group
				depth--
			case "style", "classDef", "class", "linkStyle", "click":
				root.directive(f)
			default:
				if err := g.statement(stmt); err != nil {
					return nil, fmt.Errorf("line %d: %w", line, err)
				}
			}
		}
	}
	if depth != 0 {
		return nil, fmt.Errorf("line %d: missing subgraph end", len(lines))
	}
	if len(root.nodes) == 0 {
		return nil, fmt.Errorf("empty flowchart")
	}
	root.warn = nil
	if len(root.styles)+len(root.rules)+len(root.classes) > 0 || root.hasGroups {
		root.organize()
	}
	return root, nil
}

// Each subgraph is laid out independently. Route an external edge in the
// nearest common parent, retaining both real endpoints for the drawing.
func (g *graph) organize() {
	nodes, edges := g.nodes, g.edges
	g.nodes = nil
	g.edges = nil
	for _, v := range nodes {
		v.outgoing = nil
		v.group.nodes = append(v.group.nodes, v)
		v.style = g.rules["default"]
		for _, name := range g.classes[v.id] {
			v.style.merge(g.rules[name])
		}
		v.style.merge(g.styles[v.id])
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
		e.from.outgoing = append(e.from.outgoing, e)
	}
}

func (g *graph) statement(s string) error {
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
		if len(g.root.edges)+len(a)*len(b) > 512 {
			return fmt.Errorf("too many edges")
		}
		for _, v := range a {
			for _, w := range b {
				g.root.link(v, w, kind, label)
			}
		}
		a, s = b, rest
	}
	return nil
}

func (g *graph) nodeList(s string) ([]*node, string, error) {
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

func (g *graph) readNode(s string) (*node, string, error) {
	id, s := nodeID(s)
	if id == "" || len(id) > 512 {
		return nil, "", fmt.Errorf("invalid node ID")
	}
	root := g.root
	v := root.index[id]
	if v == nil {
		if len(root.nodes) >= 256 {
			return nil, "", fmt.Errorf("too many nodes")
		}
		v = root.vertex(id, "[")
		v.group = g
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
