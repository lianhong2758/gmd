package mermaid

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func parseFlowchart(src string) (*graph, error) {
	g := &graph{index: map[string]*node{}}
	for line, s := range strings.Split(src, "\n") {
		s = strings.TrimSpace(s)
		if s == "" || strings.HasPrefix(s, "%%") {
			continue
		}
		for _, stmt := range strings.Split(s, ";") {
			stmt = strings.TrimSpace(stmt)
			if stmt == "" {
				continue
			}
			if g.dir == "" {
				f := strings.Fields(stmt)
				if len(f) != 2 || (f[0] != "flowchart" && f[0] != "graph") {
					return nil, fmt.Errorf("expected flowchart or graph declaration")
				}
				switch dir := strings.ToUpper(f[1]); dir {
				case "TD", "TB", "LR", "RL", "BT":
					g.dir = dir
				default:
					return nil, fmt.Errorf("unknown direction %q", f[1])
				}
				continue
			}
			if err := g.statement(stmt); err != nil {
				return nil, fmt.Errorf("line %d: %w", line+1, err)
			}
		}
	}
	if len(g.nodes) == 0 {
		return nil, fmt.Errorf("empty flowchart")
	}
	return g, nil
}

func (g *graph) statement(s string) error {
	a, s, err := g.readNode(s)
	if err != nil {
		return err
	}
	for s != "" {
		if len(g.edges) >= 512 {
			return fmt.Errorf("too many edges")
		}
		var kind string
		for _, op := range []string{"-.->", "-->", "---"} {
			if strings.HasPrefix(s, op) {
				kind = op
				s = strings.TrimSpace(s[len(op):])
				break
			}
		}
		var label string
		if kind == "" {
			if !strings.HasPrefix(s, "--") {
				return fmt.Errorf("expected -->, --- or -.->")
			}
			var ok bool
			label, s, ok = strings.Cut(s[2:], "-->")
			if !ok || strings.TrimSpace(label) == "" {
				return fmt.Errorf("expected -- label -->")
			}
			kind = "-->"
		} else if strings.HasPrefix(s, "|") {
			var ok bool
			label, s, ok = strings.Cut(s[1:], "|")
			if !ok {
				return fmt.Errorf("unterminated edge label")
			}
		}
		label = strings.TrimSpace(label)
		if len(label) > 512 {
			return fmt.Errorf("edge label too long")
		}
		b, rest, err := g.readNode(strings.TrimSpace(s))
		if err != nil {
			return err
		}
		g.link(a, b, kind, label)
		a, s = b, rest
	}
	return nil
}

func (g *graph) readNode(s string) (*node, string, error) {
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
	if i > 512 {
		return nil, "", fmt.Errorf("node ID too long")
	}
	if i == 0 {
		return nil, "", fmt.Errorf("expected node ID")
	}
	id := s[:i]
	s = strings.TrimSpace(s[i:])
	if g.index[id] == nil && len(g.nodes) >= 256 {
		return nil, "", fmt.Errorf("too many nodes")
	}
	v := g.vertex(id, "[")
	for _, pair := range [][2]string{{"([", "])"}, {"((", "))"}, {"[", "]"}, {"(", ")"}, {"{", "}"}} {
		if !strings.HasPrefix(s, pair[0]) {
			continue
		}
		label, rest, ok := strings.Cut(s[len(pair[0]):], pair[1])
		if !ok {
			return nil, "", fmt.Errorf("unclosed node %s", id)
		}
		if len(label) > 1024 {
			return nil, "", fmt.Errorf("node label too long")
		}
		v.shape = pair[0]
		v.label = strings.TrimSpace(label)
		if len(v.label) >= 2 && v.label[0] == '"' && v.label[len(v.label)-1] == '"' {
			v.label = v.label[1 : len(v.label)-1]
		}
		s = strings.TrimSpace(rest)
		break
	}
	return v, s, nil
}
