package mermaid

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/lianhong2758/gmd"
)

const benchFlow = "flowchart td\nsubgraph S[Group]\ndirection LR\nA[\"read; a]<br/>b\"]:::ok ==> B[(DB)]\nend\nA & B <-->|yes| C{{test}} & D[[run]]\nclassDef ok fill:#abc,stroke:#aabbcc\nstyle A color:#111\nlinkStyle 0 stroke:#fff"

func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		if _, err := parseDiagram(benchFlow, func(error) {}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkLayout(b *testing.B) {
	r, err := gmd.New(gmd.Options{Width: 850, Strict: true, Extensions: []gmd.Extension{New()}})
	if err != nil {
		b.Fatal(err)
	}
	src := []byte("```mermaid\n" + benchFlow + "\n```")
	b.ReportAllocs()
	for b.Loop() {
		if _, err := r.Layout(src); err != nil {
			b.Fatal(err)
		}
	}
}

type fixedRoot struct {
	renderer
	root *Diagram
}

func (f fixedRoot) Render(c *gmd.RenderContext, _ string) (*gmd.Block, error) {
	return f.root.Render(c, f.options)
}

func renderTest(t *testing.T, ext gmd.Extension, src string, w int) []byte {
	t.Helper()
	r, err := gmd.New(gmd.Options{Width: w, Extensions: []gmd.Extension{ext}, Warn: func(err error) {
		if !strings.HasPrefix(err.Error(), "missing glyph") {
			t.Error(err)
		}
	}})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := r.Layout([]byte("```mermaid\n" + src + "\n```"))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = doc.WriteSVG(&out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestReuse(t *testing.T) {
	for _, file := range []string{"diagrams", "mermaid_extended", "flowchart_cases"} {
		data, err := os.ReadFile("../../example/" + file + ".md")
		if err != nil {
			t.Fatal(err)
		}
		blocks := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "```mermaid\n")
		if len(blocks) < 2 {
			t.Fatal("no diagrams", file)
		}
		for _, block := range blocks[1:] {
			src, _, _ := strings.Cut(block, "```")
			root, err := Parse(src)
			if err != nil {
				t.Fatal(err)
			}
			for _, width := range []int{850, 680, 850} {
				want := renderTest(t, New(), src, width)
				got := renderTest(t, fixedRoot{root: root}, src, width)
				if !bytes.Equal(got, want) {
					t.Fatalf("repeated layout differs at %d: %s", width, src)
				}
			}
		}
	}
}

func TestConcurrentLayout(t *testing.T) {
	root, err := Parse(benchFlow)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"small", "medium", "large", "default"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			size := map[string]float64{"small": 12, "medium": 16, "large": 24}[name]
			opt := Options{FontSize: size}
			want := renderTest(t, New(opt), benchFlow, 850)
			for range 5 {
				got := renderTest(t, fixedRoot{renderer: renderer{opt}, root: root}, benchFlow, 850)
				if !bytes.Equal(want, got) {
					t.Fatal("concurrent layout changed the diagram")
				}
			}
		})
	}
}

func TestSourcePositions(t *testing.T) {
	for _, tc := range []struct {
		src       string
		line, col int
	}{
		{"%% comment\r\n---\r\ntitle: abc\r\n---\r\nflowchart TD\r\n  A[中文];  B -->", 6, 11},
		{"flowchart TD\n  A[\"first\n  second\"]; B -->", 3, 13},
		{"sequenceDiagram\n  loop x\nA->>B: message", 2, 3},
		{"gantt\n  work : after missing, 2d", 2, 3},
		{"erDiagram\n E {\n  invalid", 3, 3},
		{"xychart-beta\n x-axis [a,b]\n bar [1]", 2, 2},
		{"mindmap\n root\n root2", 3, 2},
		{"classDiagram\n  class A {", 2, 3},
		{"stateDiagram-v2\n  A --> ?", 2, 3},
		{"pie\n  \"Bad\" : -1", 2, 3},
		{"  %%{init: {", 1, 3},
	} {
		_, err := parseDiagram(tc.src, nil)
		var pos *SyntaxError
		if !errors.As(err, &pos) || pos.Line != tc.line || pos.Column != tc.col {
			t.Errorf("want %d:%d for %q, got %v", tc.line, tc.col, tc.src, err)
		}
	}
}

func TestMarkdownDiagnostic(t *testing.T) {
	var warnings []error
	r, err := gmd.New(gmd.Options{Extensions: []gmd.Extension{New()}, Warn: func(err error) { warnings = append(warnings, err) }})
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.Layout([]byte("# Heading\n\n```mermaid\n%% test\nflowchart TD\n  A --> B; style B opacity:1\n```"))
	if err != nil || len(warnings) != 1 {
		t.Fatal(warnings, err)
	}
	var pos *SyntaxError
	if !errors.As(warnings[0], &pos) || pos.Line != 3 || pos.Column != 12 || !strings.Contains(warnings[0].Error(), "Markdown line 6") {
		t.Fatal(warnings)
	}
}

func TestQuotedContinuation(t *testing.T) {
	root, err := parseDiagram("flowchart TD\nA[\"one\n\n%% literal\ntwo\"] --> B", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := root.(*graph).index["A"].label; got != "one\n\n%% literal\ntwo" {
		t.Fatalf("unexpected label %q", got)
	}
}

func TestReusedWarningPosition(t *testing.T) {
	src := "flowchart TD\nA --> B\nstyle B opacity:0.2"
	parsed, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	var warnings []error
	r, err := gmd.New(gmd.Options{Extensions: []gmd.Extension{fixedRoot{root: parsed}}, Warn: func(err error) { warnings = append(warnings, err) }})
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Markdown line 4", "Markdown line 7"} {
		md := strings.Repeat("\n", i*3) + "```mermaid\n" + src + "\n```"
		if _, err = r.Layout([]byte(md)); err != nil {
			t.Fatal(err)
		}
		var pos *SyntaxError
		if len(warnings) != i+1 || !strings.Contains(warnings[i].Error(), want) || !errors.As(warnings[i], &pos) || pos.Line != 3 {
			t.Fatalf("unexpected warnings: %v", warnings)
		}
		pos.Line = 0 // A caller must not mutate the next render's warning.
	}
}
