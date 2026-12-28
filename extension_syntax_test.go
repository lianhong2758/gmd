package gmd_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/lianhong2758/gmd"
)

type spanTest struct{ calls int }

func (*spanTest) Delimiters() []gmd.Delimiter { return []gmd.Delimiter{{Open: "@", Close: "@"}} }
func (s *spanTest) RenderInline(c *gmd.RenderContext, src string) (*gmd.InlineBox, error) {
	s.calls++
	if src == "err" {
		return nil, fmt.Errorf("invalid span")
	}
	part := c.TextBox("span:"+src, gmd.TextStyle{Size: c.FontSize, InkBounds: true})
	part.Scale(.8)
	out := c.NewBlock(part.Width+4, part.Height+4)
	out.Baseline = part.Baseline + 2
	out.Place(*part, 2, 2)
	return out, nil
}

type displayTest struct{}

func (displayTest) BlockDelimiters() []gmd.Delimiter {
	return []gmd.Delimiter{{Open: "@@", Close: "@@"}}
}
func (displayTest) RenderBlock(c *gmd.RenderContext, s string) (*gmd.Block, error) {
	return c.TextBox("display:"+strings.ReplaceAll(s, "\n", "/"), gmd.TextStyle{Size: c.FontSize}), nil
}

func TestExtensionSyntax(t *testing.T) {
	span := &spanTest{}
	for _, list := range [][]gmd.Extension{{span, span}, {displayTest{}, displayTest{}}, {struct{}{}}, {(*spanTest)(nil)}} {
		if _, err := gmd.New(gmd.Options{Extensions: list}); err == nil {
			t.Fatal("invalid registration")
		}
	}
	var warnings int
	r, err := gmd.New(gmd.Options{Extensions: []gmd.Extension{span, displayTest{}}, Warn: func(error) { warnings++ }})
	if err != nil {
		t.Fatal(err)
	}
	src := "before @value@ after `@literal@`\n\n@@inline@@\n\n@@\n# raw\n\n* text\n@@\n\n|x|y|\n|---|---|\n|@table@|@err@|"
	doc, err := r.Layout([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = doc.WriteSVG(&out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"span:value", "@literal@", "display:inline", "display:# raw//* text", "span:table"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
	if warnings != 1 || span.calls != 3 {
		t.Fatal(warnings, span.calls)
	}
}
