package gmd

import (
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

// Keep Goldmark's delimiter stack and nesting rules, but allow punctuation
// inside emphasis next to Han text, as in 中文**（说明）**正文.
type hanEmphasis struct{ parser.InlineParser }

func (p hanEmphasis) Parse(parent ast.Node, r text.Reader, pc parser.Context) ast.Node {
	before := r.PrecendingCharacter()
	line, _ := r.PeekLine()
	node := p.InlineParser.Parse(parent, r, pc)
	d, ok := node.(*parser.Delimiter)
	if !ok || d.OriginalLength >= len(line) {
		return node
	}
	after, _ := utf8.DecodeRune(line[d.OriginalLength:])
	if unicode.Is(unicode.Han, after) && unicode.IsPunct(before) {
		d.CanClose = true
	}
	if unicode.Is(unicode.Han, before) && unicode.IsPunct(after) {
		d.CanOpen = true
	}
	return d
}
