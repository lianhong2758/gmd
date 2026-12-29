package mermaid

import (
	"fmt"
	"regexp"
	"strings"
)

func parseUML(lines []sourceLine) (*graph, error) {
	g := &graph{dir: "TD", index: map[string]*node{}}
	var mode string
	var current *node
	var opening sourceLine
	for _, ln := range lines {
		s := ln.text
		s = strings.TrimSpace(strings.TrimSuffix(s, ";"))
		if s == "" {
			continue
		}

		if len(s) > 1024 {
			return nil, ln.errorf("line too long")
		}
		if mode == "" {
			mode = s
			if mode != "classDiagram" && mode != "stateDiagram" && mode != "stateDiagram-v2" {
				return nil, ln.errorf("invalid diagram declaration")
			}
			continue
		}
		if current != nil {
			if s == "}" {
				current = nil
				continue
			}
			if strings.ContainsAny(s, "{}") {
				return nil, ln.errorf("nested class")
			}
			current.member(s)
			continue
		}
		if dir, ok := strings.CutPrefix(s, "direction "); ok {
			g.dir = strings.TrimSpace(dir)
			switch g.dir {
			case "TB", "TD", "BT", "LR", "RL":
				continue
			}
			return nil, ln.errorf("invalid direction")
		}
		var err error
		if mode == "classDiagram" {
			current, err = g.classLine(s)
			if current != nil {
				opening = ln
			}
		} else {
			err = g.stateLine(s)
		}
		if err != nil {
			return nil, ln.errorf("%w", err)
		}
		if len(g.nodes) > 256 || len(g.edges) > 512 {
			return nil, ln.errorf("diagram too large")
		}
	}
	if current != nil {
		return nil, opening.errorf("unclosed class")
	}
	if len(g.nodes) == 0 {
		return nil, lines[0].errorf("empty diagram")
	}
	return g, nil
}

var identifier = regexp.MustCompile(`^[\pL\pN_-]+$`)
var classDecl = regexp.MustCompile(`^class\s+([\pL\pN_-]+)(?:\["([^"]+)"\])?\s*(\{)?$`)
var relation = regexp.MustCompile(`^([\pL\pN_-]+?)\s*(?:"([^"]+)"\s*)?(<\|--|--\|>|<\|\.\.|\.\.\|>|\*--|--\*|o--|--o|<--|-->|<\.\.|\.\.>|--|\.\.)\s*(?:"([^"]+)"\s*)?([\pL\pN_-]+)$`)

type classMembers struct{ attributes, methods []string }

func (v *node) member(s string) {
	if strings.Contains(s, "(") {
		v.class.methods = append(v.class.methods, s)
	} else {
		v.class.attributes = append(v.class.attributes, s)
	}
}

func (g *graph) classLine(s string) (*node, error) {
	if m := classDecl.FindStringSubmatch(s); m != nil {
		v := g.vertex(m[1], "class")
		if m[2] != "" {
			v.label = m[2]
		}
		if m[3] != "" {
			return v, nil
		}
		return nil, nil
	}
	left, label, _ := strings.Cut(s, ":")
	left, label = strings.TrimSpace(left), strings.TrimSpace(label)
	if m := relation.FindStringSubmatch(left); m != nil {
		a, z := g.vertex(m[1], "class"), g.vertex(m[5], "class")
		if m[2] != "" || m[4] != "" {
			label = strings.TrimSpace(m[2] + "  " + label + "  " + m[4])
		}
		g.link(a, z, m[3], label)
		return nil, nil
	}
	if identifier.MatchString(left) && label != "" {
		g.vertex(left, "class").member(label)
		return nil, nil
	}
	return nil, fmt.Errorf("unsupported class statement")
}

var stateAlias = regexp.MustCompile(`^state\s+"([^"]+)"\s+as\s+([\pL\pN_-]+)$`)

func (g *graph) stateLine(s string) error {
	if m := stateAlias.FindStringSubmatch(s); m != nil {
		g.vertex(m[2], "(").label = m[1]
		return nil
	}
	left, label, _ := strings.Cut(s, ":")
	label = strings.TrimSpace(label)
	from, to, ok := strings.Cut(left, "-->")
	from, to = strings.TrimSpace(from), strings.TrimSpace(to)
	if !ok {
		id := strings.TrimSpace(strings.TrimPrefix(from, "state "))
		if !identifier.MatchString(id) {
			return fmt.Errorf("unsupported state declaration")
		}
		v := g.vertex(id, "(")
		if label != "" {
			v.label = label
		}
		return nil
	}
	vertex := func(id, role string) *node {
		if id == "[*]" {
			return g.vertex("[*]"+role, role)
		}
		return g.vertex(id, "(")
	}
	if (from != "[*]" && !identifier.MatchString(from)) || (to != "[*]" && !identifier.MatchString(to)) {
		return fmt.Errorf("invalid transition")
	}
	g.link(vertex(from, "initial"), vertex(to, "final"), "-->", label)
	return nil
}
