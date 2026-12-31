package gmd

import (
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

type containerParser struct{ handlers map[string]ContainerExtension }
type containerMarker struct {
	ast.BaseBlock
	stretch      func(float64) *Block
	spec         ContainerNode
	raw          string
	start, count int
	paired       bool
	err          error
}

var containerSeen = parser.NewContextKey()
var containerKind = ast.NewNodeKind("Container")

func (*containerMarker) Kind() ast.NodeKind { return containerKind }
func (*containerMarker) IsRaw() bool        { return true }
func (n *containerMarker) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, map[string]string{"marker": n.raw}, nil)
}
func (containerParser) Trigger() []byte                             { return []byte{':'} }
func (containerParser) CanInterruptParagraph() bool                 { return true }
func (containerParser) CanAcceptIndentedLine() bool                 { return false }
func (containerParser) Close(ast.Node, text.Reader, parser.Context) {}
func (containerParser) Continue(ast.Node, text.Reader, parser.Context) parser.State {
	return parser.Close
}

func validContainerName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

func (p containerParser) Open(_ ast.Node, r text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, seg := r.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 || pos+3 > len(line) {
		return nil, parser.NoChildren
	}
	raw := strings.TrimSpace(string(line[pos:]))
	rest := strings.TrimLeft(raw, ":")
	count := len(raw) - len(rest)
	if count < 3 {
		return nil, parser.NoChildren
	}
	n := &containerMarker{raw: raw, count: count, start: seg.Start + pos}
	rest = strings.TrimSpace(rest)
	if rest != "" {
		i := strings.IndexAny(rest, " \t{")
		if i < 0 {
			i = len(rest)
		}
		n.spec.Name = strings.ToLower(rest[:i])
		if !validContainerName(n.spec.Name) {
			return nil, parser.NoChildren
		}
		args := rest[i:]
		if strings.HasSuffix(args, " "+raw[:count]) {
			if p.handlers[n.spec.Name] == nil {
				return nil, parser.NoChildren
			}
			n.paired = true
			args = args[:len(args)-count]
		}
		n.spec.Title, n.spec.Attrs, n.err = parseContainerArgs(strings.TrimSpace(args))
	}
	pc.Set(containerSeen, true)
	r.Advance(len(strings.TrimRight(string(line), "\r\n")))
	return n, parser.NoChildren
}

// Match sibling markers after Goldmark has resolved code fences, lists and quotes.
// Unpaired markers remain literal; a missing closer cannot consume the document.
func (p containerParser) Transform(doc *ast.Document, _ text.Reader, pc parser.Context) {
	if pc.Get(containerSeen) == nil {
		return
	}
	_ = ast.Walk(doc, func(parent ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering || !parent.HasChildren() {
			return ast.WalkContinue, nil
		}
		var stack []*containerMarker
		for node := parent.FirstChild(); node != nil; {
			next := node.NextSibling()
			if m, ok := node.(*containerMarker); ok && !m.paired {
				if m.spec.Name != "" {
					stack = append(stack, m)
				} else if len(stack) > 0 && stack[len(stack)-1].count == m.count {
					open := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					if p.handlers[open.spec.Name] != nil {
						open.paired = true
						for child := open.NextSibling(); child != m; child = open.NextSibling() {
							parent.RemoveChild(parent, child)
							open.AppendChild(open, child)
						}
						parent.RemoveChild(parent, m)
					}
				}
			}
			node = next
		}
		return ast.WalkContinue, nil
	})
}

// Arguments use a plain title followed by {key=value ...}. Quoted values
// may include spaces, braces, escaped quotes and backslashes.
func parseContainerArgs(s string) (string, map[string]string, error) {
	attrs := map[string]string{}
	title, body, found := strings.Cut(s, "{")
	if !found {
		return s, attrs, nil
	}
	if !strings.HasSuffix(body, "}") {
		return "", nil, fmt.Errorf("missing } in attributes")
	}
	body = strings.TrimSpace(body[:len(body)-1])
	for body != "" {
		i := strings.IndexAny(body, "= \t,")
		if i < 0 {
			i = len(body)
		}
		key := body[:i]
		if !validContainerName(strings.ToLower(key)) {
			return "", nil, fmt.Errorf("invalid attribute %q", key)
		}
		if _, ok := attrs[key]; ok {
			return "", nil, fmt.Errorf("duplicate attribute %q", key)
		}
		body = strings.TrimSpace(body[i:])
		val := "true"
		if strings.HasPrefix(body, "=") {
			body = strings.TrimSpace(body[1:])
			if body == "" || body[0] == ',' {
				return "", nil, fmt.Errorf("missing value for %s", key)
			}
			if q := body[0]; q == '"' || q == '\'' {
				var b strings.Builder
				i = 1
				for ; i < len(body) && body[i] != q; i++ {
					if body[i] == '\\' && i+1 < len(body) && (body[i+1] == q || body[i+1] == '\\') {
						i++
					}
					b.WriteByte(body[i])
				}
				if i == len(body) {
					return "", nil, fmt.Errorf("unterminated %s", key)
				}
				val = b.String()
				body = body[i+1:]
				if body != "" && !strings.ContainsRune(", \t", rune(body[0])) {
					return "", nil, fmt.Errorf("missing separator after %s", key)
				}
			} else {
				i = strings.IndexAny(body, " \t,")
				if i < 0 {
					i = len(body)
				}
				val, body = body[:i], body[i:]
			}
		}
		attrs[key] = val
		body = strings.TrimLeft(body, " \t,")
	}
	return strings.TrimSpace(title), attrs, nil
}
