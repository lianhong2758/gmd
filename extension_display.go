package gmd

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Standalone markers protect blank lines and Markdown-looking content.
// 独占一行的起止标记保护内部空行和类似 Markdown 的内容。
type displayParser struct{ extensionRegistry }
type displayNode struct {
	ast.BaseBlock
	rule   syntaxRule
	closed bool
}

var displayKind = ast.NewNodeKind("ExtensionBlock")

func (*displayNode) Kind() ast.NodeKind           { return displayKind }
func (*displayNode) IsRaw() bool                  { return true }
func (n *displayNode) Dump(src []byte, level int) { ast.DumpHelper(n, src, level, nil, nil) }
func (p displayParser) Open(parent ast.Node, r text.Reader, pc parser.Context) (ast.Node, parser.State) {
	line, seg := r.PeekLine()
	pos := pc.BlockOffset()
	if pos < 0 || pos >= len(line) {
		return nil, parser.NoChildren
	}
	for _, rule := range p.rules[line[pos]] {
		if !rule.display || strings.TrimSpace(string(line)) != rule.Open {
			continue
		}
		// Leave unmatched openers in Markdown so they cannot consume the document.
		// 未配对的起始标记留给 Markdown，避免吞掉后续文档。
		src := r.Source()
		depth := 0
		for n := parent; n != nil; n = n.Parent() {
			if n.Kind() == ast.KindBlockquote {
				depth++
			}
		}
		if !hasClosingLine(src[seg.Stop:], rule.Close, depth) {
			continue
		}
		r.Advance(pos + len(rule.Open))
		return &displayNode{rule: rule}, parser.NoChildren
	}
	return nil, parser.NoChildren
}
func hasClosingLine(src []byte, close string, depth int) bool {
	remaining := maxSyntaxBytes
	for line := range bytes.Lines(src) {
		if len(line) > remaining+len(close)+2 {
			return false
		}
		remaining -= len(line)
		line = bytes.TrimSpace(line)
		for range depth {
			if len(line) == 0 || line[0] != '>' {
				return false
			}
			line = bytes.TrimSpace(line[1:])
		}
		if bytes.Equal(line, []byte(close)) {
			return true
		}
		if remaining < 0 || bytes.Contains(line, []byte(close)) {
			return false
		}
	}
	return false
}

func (displayParser) Continue(node ast.Node, r text.Reader, _ parser.Context) parser.State {
	n := node.(*displayNode)
	line, seg := r.PeekLine()
	if strings.TrimSpace(string(line)) == n.rule.Close {
		n.closed = true
		r.Advance(len(bytes.TrimSuffix(line, []byte{'\n'})))
		return parser.Close
	}
	n.Lines().Append(seg)
	r.Advance(max(0, len(line)-1))
	return parser.Continue | parser.NoChildren
}
func (displayParser) Close(ast.Node, text.Reader, parser.Context) {}
func (displayParser) CanInterruptParagraph() bool                 { return true }
func (displayParser) CanAcceptIndentedLine() bool                 { return false }

func (p *flow) displayExtension(n *displayNode, s style) {
	src := strings.TrimSuffix(string(n.Lines().Value(p.src)), "\n")
	if !n.closed || n.rule.Accept != nil && !n.rule.Accept(src, "") {
		p.add(n.rule.Open+"\n"+src, s)
		if n.closed {
			p.add("\n"+n.rule.Close, s)
		}
		return
	}
	p.extension(&extensionNode{rule: n.rule, src: src}, s)
}
