package example_test

import (
	"bytes"
	"encoding/xml"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid"
	"github.com/lianhong2758/gmd/internal/cli"
)

func TestDiagramDispatch(t *testing.T) {
	exts := []gmd.Extension{mermaid.New()}
	if _, err := gmd.New(gmd.Options{Extensions: append(exts, mermaid.New())}); err == nil {
		t.Fatal("duplicate registration")
	}
	r, err := gmd.New(gmd.Options{Width: 420, Strict: true, Extensions: exts})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ lang, src string }{
		{"sequence", "sequenceDiagram\nA->>B: hello"},
		{"gantt", "gantt\nTask :2026-01-01, 2d"},
		{"flowchart", "graph LR\nA-->B"},
		{"classDiagram", "classDiagram\nA <|-- B"},
		{"stateDiagram-v2", "stateDiagram-v2\n[*] --> Active\nActive --> [*]"},
		{"pie", "pie showData title Test\n\"A\" : 3\n\"B\" : 1"},
	} {
		for _, lang := range []string{tc.lang, "mermaid"} {
			doc, err := r.Layout([]byte("```" + lang + "\n%% comment\n" + tc.src + "\n```"))
			if err != nil {
				t.Fatal(err)
			}
			var b bytes.Buffer
			if err := doc.WriteSVG(&b); err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(b.Bytes(), []byte("<image")) || bytes.Contains(b.Bytes(), []byte("MERMAID")) {
				t.Fatal("expected vector diagram")
			}
		}
	}
	if _, err := r.Layout([]byte("```mermaid\nunknown\n```")); err == nil {
		t.Fatal("unsupported directive")
	}
}

func TestRenderDiagrams(t *testing.T) {
	for _, name := range gmd.ThemeNames() {
		t.Run(name, func(t *testing.T) {
			base := filepath.Join("..", "output", "diagrams", name)
			for _, suffix := range []string{".png", ".svg"} {
				if err := cli.Run([]string{"-in", "diagrams.md", "-width", "850", "-theme", name, "-out", base + suffix}); err != nil {
					t.Fatal(err)
				}
			}
			data, err := os.ReadFile(base + ".svg")
			if err != nil {
				t.Fatal(err)
			}
			var svg struct {
				Width  int `xml:"width,attr"`
				Height int `xml:"height,attr"`
			}
			if err := xml.Unmarshal(data, &svg); err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(data, []byte("MERMAID")) || !bytes.Contains(data, []byte("12-14")) || !bytes.Contains(data, []byte("<polygon")) || !bytes.Contains(data, []byte("OrderItem")) || !bytes.Contains(data, []byte("54.0%")) {
				t.Fatal("expected mixed diagrams")
			}
			f, err := os.Open(base + ".png")
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			im, err := png.Decode(f)
			if err != nil {
				t.Fatal(err)
			}
			if im.Bounds().Dx() != svg.Width || im.Bounds().Dy() != svg.Height {
				t.Fatal("output dimensions differ")
			}
		})
	}
}
