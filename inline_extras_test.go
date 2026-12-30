package gmd

import (
	"bytes"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
	"strings"
	"testing"
)

func TestInlineExtras(t *testing.T) {
	r := newMarkdownRenderer(t)
	for src, want := range map[string]string{
		"H~2~O x^2^ ~~gone~~":             "H2Ox2gone",
		"==a **bold** word==":             "aboldword",
		":unknown: ==open x^2 H~2":        ":unknown:==openx^2H~2",
		"a == b && c == d":                "a==b&&c==d",
		"\\:smile: \\^2^ \\~2~ \\==txt==": ":smile:^2^~2~==txt==",
		"`==hi== x^2^ H~2~ :smile:`":      "==hi==x^2^H~2~:smile:",
	} {
		if got, _ := renderMarkdownText(t, r, src); got != want {
			t.Errorf("%q: got %q want %q", src, got, want)
		}
	}
	doc := r.parser.Parse(text.NewReader([]byte(":smile::+1:")))
	var emojis string
	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if v, ok := n.(*ast.String); ok && entering {
			emojis += string(v.Value)
		}
		return ast.WalkContinue, nil
	})
	if emojis != "😄👍" {
		t.Errorf("shortcodes: %q", emojis)
	}
	_, ops := renderMarkdownText(t, r, "a^2^b~3~")
	y := map[string]float64{}
	for _, op := range ops {
		y[op.text] = op.y
	}
	if !(y["2"] < y["a"] && y["3"] > y["b"] && y["a"] == y["b"]) {
		t.Errorf("baselines %v", y)
	}
}

func TestHighlightWrap(t *testing.T) {
	for _, name := range []string{"white", "github", "vscode"} {
		theme, err := Preset(name)
		if err != nil {
			t.Fatal(err)
		}
		r, err := New(Options{Width: 320, Theme: &theme, Strict: true})
		if err != nil {
			t.Fatal(err)
		}
		d, err := r.Layout([]byte("==" + strings.Repeat("word ", 18) + "end== H~2~O x^2^"))
		if err != nil {
			t.Fatal(err)
		}
		rows := map[float64]bool{}
		for _, op := range d.ops {
			if op.ink == highlightFill(theme.Background) {
				rows[op.y] = true
			}
		}
		if len(rows) < 2 {
			t.Errorf("%s: expected wrapped highlight", name)
		}
		var out bytes.Buffer
		if err := d.WritePNG(&out); err != nil {
			t.Fatal(err)
		}
		out.Reset()
		if err := d.WriteSVG(&out); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), highlightFill(theme.Background)) {
			t.Error("missing SVG highlight")
		}
	}
}
