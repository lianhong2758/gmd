package gmd

import (
	"image"
	"image/png"
	"math"
	"os"
	"strings"
	"testing"

	"golang.org/x/image/font"
)

func TestMergedRuns(t *testing.T) {
	r := renderer(t, Options{Width: 500, Strict: true})
	d := document(t, r, "hello   world,\nagain!")
	if len(d.ops) != 2 || d.ops[1].text != "hello world, again!" {
		t.Fatal(d.ops)
	}
	d = document(t, r, "[hello world!](link) ~~a b~~ **bold text** *italic text*")
	link := find(t, d, "hello world!")
	strike := find(t, d, "a b")
	if link.ink != r.theme.Link || !find(t, d, "bold text").bold || !find(t, d, "italic text").italic {
		t.Fatal("style boundaries")
	}
	faces := make(map[faceKey]font.Face)
	defer closeFaces(faces)
	for _, o := range []operation{link, strike} {
		w := float64(font.MeasureString(o.face.get(faces), o.text)) / 64
		matched := false
		for _, line := range d.ops {
			if line.text == "" && line.x == o.x && line.w == w && line.ink == o.ink && (line.y > o.y) == (o.ink == r.theme.Link) {
				matched = true
			}
		}
		if !matched {
			t.Fatalf("missing full-width decoration on %q", o.text)
		}
	}
	d = document(t, r, "```\n\treturn x\n\nlast\n```")
	if find(t, d, "last").y-find(t, d, "    return x").y < 2*28 {
		t.Fatal("lost code indentation or empty lines")
	}
}

func TestOversizeWordAndLineBreaks(t *testing.T) {
	r := renderer(t, Options{Width: 250, Strict: true})
	src := strings.Repeat("Word_123", 20) + " end"
	d := document(t, r, src)
	faces := make(map[faceKey]font.Face)
	defer closeFaces(faces)
	var got strings.Builder
	var y float64
	for _, op := range d.ops[1:] {
		width := float64(font.MeasureString(op.face.get(faces), op.text)) / 64
		if op.y <= y || op.x+width > float64(d.width)-r.theme.Padding+.001 || strings.TrimSpace(op.text) != op.text {
			t.Fatal(op)
		}
		got.WriteString(op.text)
		y = op.y
	}
	if strings.ReplaceAll(got.String(), " ", "") != strings.ReplaceAll(src, " ", "") {
		t.Fatal(got.String())
	}
}

func TestPlacementOrderAndScale(t *testing.T) {
	var leaf, group, page box
	leaf.rect(1, 2, 10, 8, 3, "first")
	group.place(leaf, 2, 4)
	group.rect(0, 0, 20, 1, 0, "middle")
	group.place(leaf, 8, 10)
	group.scale(.5)
	page.place(group, 10, 15)
	page.place(leaf, 0, 0)
	ops := page.flatten(nil, 0, 0, 1)
	if page.descendants != 4 || len(ops) != 4 || ops[0].ink != "first" || ops[1].ink != "middle" || ops[2].ink != "first" {
		t.Fatal(ops)
	}
	if ops[0].x != 11.5 || ops[0].y != 18 || ops[0].radius != 1.5 || ops[2].x != 14.5 || ops[3].radius != 3 || ops[3].w != 10 {
		t.Fatal(ops)
	}
}

func TestTableMeasuresInlineContent(t *testing.T) {
	narrow := renderer(t, Options{Width: 300, Strict: true})
	d := document(t, narrow, "a|b|c|d\n---|---|---|---\n1|2|3|4")
	first, last := find(t, d, "1"), find(t, d, "4")
	if first.x >= narrow.theme.Padding+narrow.theme.CellPadding || math.Abs(last.x-first.x-153) > 1e-6 {
		t.Fatal(first, last)
	}
	calls, warnings := 0, 0
	r := renderer(t, Options{Width: 650, Warn: func(error) { warnings++ }, ImageLoader: func(_, _ string) (image.Image, error) { calls++; return image.NewRGBA(image.Rect(0, 0, 160, 32)), nil }})
	d = document(t, r, "|a|b|c|\n|---|---|---|\n|1|![img](sample)|`abcdefgh`|\n|2|$\\frac{x}{y}$|$\\unknown$|")
	if calls != 1 || warnings != 1 {
		t.Fatalf("loads=%d warnings=%d", calls, warnings)
	}
	a, b, c := find(t, d, "a"), find(t, d, "b"), find(t, d, "c")
	if c.x-b.x <= b.x-a.x || find(t, d, "x").y >= find(t, d, "y").y {
		t.Fatal("image ignored in width probe or formula not replayed")
	}
	find(t, d, "abcdefgh")
}

// Use only the bundled fonts. Compare decoded pixels (not encoder bytes),
// allowing a small number of antialiasing differences across platforms.
//
// 只使用内置字体。比较解码后的像素而非编码字节，允许不同平台产生少量抗锯齿差异。
func TestLayoutGolden(t *testing.T) {
	const path = "example/layout.png"
	const md = "# Quick AV\n\n> **bold text** and *italic*\n\n| Value | Code |\n| :--- | ---: |\n| $\\frac{a}{b}$ | `x + 1` |\n\n```go\nreturn 42\n```"
	d := document(t, renderer(t, Options{Width: 440, Strict: true}), md)
	if os.Getenv("GMD_UPDATE_GOLDEN") == "1" {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = d.WritePNG(f)
		closeErr := f.Close()
		if err != nil || closeErr != nil {
			t.Fatal(err, closeErr)
		}
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	want, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	got := d.Image()
	if got.Bounds() != want.Bounds() {
		t.Fatalf("got %v, want %v", got.Bounds(), want.Bounds())
	}
	var changed int
	for y := 0; y < d.height; y++ {
		for x := 0; x < d.width; x++ {
			r, g, b, a := got.At(x, y).RGBA()
			wantR, wantG, wantB, wantA := want.At(x, y).RGBA()
			if max(
				max(r, wantR)-min(r, wantR), max(g, wantG)-min(g, wantG),
				max(b, wantB)-min(b, wantB), max(a, wantA)-min(a, wantA),
			) > 8*257 {
				changed++
			}
		}
	}
	if changed > d.width*d.height/5000 {
		t.Fatalf("%d pixels differ from %s", changed, path)
	}
}
