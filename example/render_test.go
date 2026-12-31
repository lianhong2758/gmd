package example_test

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/lianhong2758/gmd"
	markfont "github.com/lianhong2758/gmd/font"
)

func TestRenderBuiltinThemes(t *testing.T) { previews(t, "sample.md", "themes", 1200) }
func TestRenderDiagrams(t *testing.T)      { previews(t, "diagrams.md", "diagrams", 850) }
func TestRenderFlowcharts(t *testing.T)    { previews(t, "flowchart_cases.md", "flowcharts", 800) }

// Both backends draw the same document. Use local fonts when available.
// 两种后端绘制同一份排版结果，优先使用可用的本地字体。
func previews(t *testing.T, file, group string, width int) {
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "output", group)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	body, _ := markfont.LoadFirstWindowsFont("msyh.ttc", "simsun.ttc")
	emoji, _ := markfont.LoadFirstWindowsFont("seguiemj.ttf", "seguisym.ttf")
	render := func(name, preset string, w int) {
		t.Run(name, func(t *testing.T) {
			theme, err := gmd.Preset(preset)
			if err != nil {
				t.Fatal(err)
			}
			r, err := gmd.New(gmd.Options{Theme: &theme, Width: w, Font: body, EmojiFont: emoji, Extensions: allExtensions()})
			if err != nil {
				t.Fatal(err)
			}
			doc, err := r.Layout(src)
			if err != nil {
				t.Fatal(err)
			}
			var bitmap, vector bytes.Buffer
			if err := doc.WritePNG(&bitmap); err != nil {
				t.Fatal(err)
			}
			if err := doc.WriteSVG(&vector); err != nil {
				t.Fatal(err)
			}
			img, err := png.Decode(bytes.NewReader(bitmap.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			var svg struct {
				XMLName xml.Name `xml:"svg"`
				Width   int      `xml:"width,attr"`
				Height  int      `xml:"height,attr"`
			}
			if err := xml.Unmarshal(vector.Bytes(), &svg); err != nil {
				t.Fatal(err)
			}
			if svg.Width != w || img.Bounds().Dx() != w || img.Bounds().Dy() != svg.Height {
				t.Fatalf("PNG %v, SVG %dx%d", img.Bounds(), svg.Width, svg.Height)
			}
			red, green, blue, _ := img.At(0, 0).RGBA()
			if got := fmt.Sprintf("#%02x%02x%02x", red>>8, green>>8, blue>>8); got != theme.Background {
				t.Fatalf("background %s, want %s", got, theme.Background)
			}
			if group != "themes" && (!bytes.Contains(vector.Bytes(), []byte("<polygon")) || bytes.Contains(vector.Bytes(), []byte("MERMAID")) || bytes.Contains(vector.Bytes(), []byte("FLOWCHART"))) {
				t.Fatal("expected vector diagrams without code fallback")
			}
			for suffix, data := range map[string][]byte{".png": bitmap.Bytes(), ".svg": vector.Bytes()} {
				if err := os.WriteFile(filepath.Join(dir, name+suffix), data, 0644); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
	for _, name := range gmd.ThemeNames() {
		render(name, name, width)
	}
	if group == "flowcharts" {
		render("narrow", gmd.ThemeWhite, 420)
	}
}

func TestRenderMarkdown(t *testing.T) {
	r, err := gmd.New(gmd.Options{Strict: true, Extensions: allExtensions()})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, src, want, absent string }{
		{"prices", "Price $5 and $10, then $x^2$", "Price $5 and $10", "$x^2$"},
		{"power", "$2^{10}$", `aria-label="2^{10}"`, "$"},
		{"unclosed", "$$\nx\n> $$\n\n# Title", `aria-label="Title"`, "# Title"},
		{"quote", "> $$\n> x\n>\n> + y\n> $$", `aria-label="x + y"`, "$$"},
		{"escape", "Cost \\$5 and $y$", "Cost $5", "$y$"},
		{"diagram", "```mermaid\nflowchart LR\nA-->B\n```", "<polygon", "MERMAID"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			doc, err := r.Layout([]byte(tc.src))
			if err != nil {
				t.Fatal(err)
			}
			var svg bytes.Buffer
			if err := doc.WriteSVG(&svg); err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(svg.Bytes(), []byte(tc.want)) || bytes.Contains(svg.Bytes(), []byte(tc.absent)) {
				t.Fatalf("expected %q without %q", tc.want, tc.absent)
			}
		})
	}
}
