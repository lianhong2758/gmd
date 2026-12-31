package gmd

import (
	"bytes"
	"strconv"

	"github.com/lianhong2758/gmd/internal/emoji"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

func darkRGB(rgb uint64) bool {
	r, g, b := rgb>>16, rgb>>8&255, rgb&255
	return 299*r+587*g+114*b < 140000
}

func highlightFill(background string) string {
	rgb, _ := strconv.ParseUint(background[1:], 16, 24)
	if darkRGB(rgb) {
		return "#695316"
	}
	return "#ffed99"
}

const scriptScale = .7

type extraSpan struct {
	ast.BaseInline
	marker byte
	body   []byte
}

var kindExtraSpan = ast.NewNodeKind("ExtraSpan")

func (*extraSpan) Kind() ast.NodeKind { return kindExtraSpan }
func (n *extraSpan) Dump(src []byte, level int) {
	ast.DumpHelper(n, src, level, map[string]string{"marker": string(n.marker)}, nil)
}

// Use the delimiter stack for highlights so emphasis and links can nest.
type markProcessor struct{ marker byte }

func (m markProcessor) IsDelimiter(b byte) bool                 { return b == m.marker }
func (markProcessor) CanOpenCloser(a, b *parser.Delimiter) bool { return a.Char == b.Char }
func (m markProcessor) OnMatch(int) ast.Node                    { return &extraSpan{marker: m.marker} }

type inlineExtras struct{ strike parser.InlineParser }

func (inlineExtras) Trigger() []byte { return []byte{':', '=', '+', '^', '~'} }
func (p inlineExtras) Parse(parent ast.Node, r text.Reader, pc parser.Context) ast.Node {
	line, seg := r.PeekLine()
	marker := line[0]
	switch marker {
	case ':':
		tail := line[1:min(len(line), emoji.MaxNameLen+2)]
		if end := bytes.IndexByte(tail, ':'); end > 0 {
			if value := emoji.Lookup(string(tail[:end])); value != "" {
				r.Advance(end + 2)
				return ast.NewString([]byte(value))
			}
		}
		return nil
	case '=', '+':
		if len(line) < 2 || line[1] != marker || r.PrecendingCharacter() == rune(marker) {
			return nil
		}
		d := parser.ScanDelimiter(line, r.PrecendingCharacter(), 2, markProcessor{marker})
		if d == nil || d.OriginalLength != 2 {
			return nil
		}
		d.Segment = seg.WithStop(seg.Start + 2)
		r.Advance(2)
		pc.PushDelimiter(d)
		return d
	case '~':
		// Reserve double tildes for GFM strikethrough.
		if len(line) > 1 && line[1] == '~' {
			return p.strike.Parse(parent, r, pc)
		}
	}
	if r.PrecendingCharacter() == rune(marker) {
		return nil
	}
	// Scripts are single tokens. Do not pair operators across words.
	for i := 1; i < len(line); i++ {
		if line[i] <= ' ' || line[i] == '\x60' {
			break
		}
		if line[i] == marker {
			if i == 1 || i+1 < len(line) && line[i+1] == marker || line[i-1] == '\\' {
				break
			}
			r.Advance(i + 1)
			return &extraSpan{marker: marker, body: line[1:i]}
		}
	}
	return nil
}
