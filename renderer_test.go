package gmd

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func renderer(t *testing.T, o Options) *Renderer {
	t.Helper()
	r, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func document(t *testing.T, r *Renderer, src string) *Document {
	t.Helper()
	d, err := r.Layout([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func find(t *testing.T, d *Document, word string) operation {
	t.Helper()
	for _, o := range d.ops {
		if o.text == word {
			return o
		}
	}
	t.Fatalf("missing %q", word)
	return operation{}
}

func renderSVG(t *testing.T, d *Document) string {
	t.Helper()
	var b bytes.Buffer
	if err := d.WriteSVG(&b); err != nil {
		t.Fatal(err)
	}
	dec := xml.NewDecoder(bytes.NewReader(b.Bytes()))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return b.String()
}

func TestTwoBackends(t *testing.T) {
	r := renderer(t, Options{Width: 430, Strict: true})
	d := document(t, r, "# Title\n\n> **bold** *italic* ~~strike~~ &amp; `a < b`\n\n3. three\n   - nested\n\n---\n\n[link](https://example.org)\n")
	if !find(t, d, "bold").bold || !find(t, d, "italic").italic || find(t, d, "nested").x <= find(t, d, "three").x {
		t.Fatal("style or indentation")
	}
	var pngData bytes.Buffer
	if err := d.WritePNG(&pngData); err != nil {
		t.Fatal(err)
	}
	im, e := png.Decode(&pngData)
	if e != nil || im.Bounds().Size() != d.Size() {
		t.Fatal("wrong image dimensions", e)
	}
	svg := renderSVG(t, d)
	for _, mark := range []string{fmt.Sprintf(`viewBox="0 0 %d %d"`, d.width, d.height), "<rect ", "<path ", "<use ", "&amp;", "&lt;"} {
		if !strings.Contains(svg, mark) {
			t.Error("missing", mark)
		}
	}
	if strings.Contains(svg, "<image") || strings.Contains(svg, "<script") {
		t.Fatal("text must stay vector")
	}
	if err := d.WriteSVG(badWriter{}); err == nil {
		t.Fatal("swallowed writer error")
	}
}

type badWriter struct{}

func (badWriter) Write([]byte) (int, error) { return 0, errors.New("writer closed") }

func TestWrappingAndLimits(t *testing.T) {
	r := renderer(t, Options{Width: 300})
	height := func(s string) int { return document(t, r, s).height }
	if height("") != 96 || height("a b") != height("a\nb") || height("a  \nb") <= height("a b") || height(strings.Repeat("A", 100)) <= height("A") {
		t.Fatal("height")
	}
	for _, s := range []string{strings.Repeat("> ", 30) + "a", strings.Repeat("a  \n", 1400), strings.Repeat("|a", 10) + "|\n" + strings.Repeat("|---", 10) + "|"} {
		if _, err := r.Layout([]byte(s)); err == nil {
			t.Error("expected layout error")
		}
	}
	for _, o := range []Options{{Width: 10}, {Width: -1}, {FontIndex: -1}, {MonoFontIndex: 4}, {Font: []byte("bad")}} {
		if _, err := New(o); err == nil {
			t.Fatal("invalid options accepted")
		}
	}
}

func TestThemes(t *testing.T) {
	names := ThemeNames()
	if strings.Join(names, ",") != "white,github,vscode" {
		t.Fatalf("unexpected presets: %v", names)
	}
	if document(t, renderer(t, Options{}), "test").ops[0].ink != "#ffffff" {
		t.Fatal("default should be pure white")
	}
	for alias, name := range map[string]string{"default": "white", "github-dark": "github", "vscode-dark": "vscode"} {
		old, err := Preset(alias)
		current, _ := Preset(name)
		if err != nil || old != current {
			t.Fatalf("alias %s does not match %s", alias, name)
		}
	}
	if _, err := Preset("ayu"); err == nil {
		t.Fatal("removed preset still accepted")
	}
	github, _ := Preset(ThemeGitHub)
	sample, err := LoadTheme("example/ocean.json")
	if err != nil || sample.Background != "#0e2230" || sample.CodeText != github.CodeText {
		t.Fatal("JSON inheritance failed", err)
	}
	for _, name := range names {
		preset, err := Preset(name)
		if err != nil {
			t.Fatal(err)
		}
		r := renderer(t, Options{Theme: &preset})
		d := document(t, r, "Hello")
		if d.ops[0].ink != preset.Background {
			t.Fatal(name)
		}
	}
	th, e := ParseTheme([]byte(`{"base":"github","Padding":8,"BaseFontSize":16,"Background":"#abc123","Highlight":"none"}`))
	if e != nil {
		t.Fatal(e)
	}
	d := document(t, renderer(t, Options{Theme: &th}), "hello")
	if find(t, d, "hello").x != 8 || d.ops[0].ink != "#abc123" {
		t.Fatal("theme not applied")
	}
	for _, bad := range []string{`{"Base":"other"}`, `{"Unknown":true}`, `{"Text":"red"}`, `{"Padding":-1}`, `{"Highlight":"not-a-style"}`, `{"HeadingScale":[1]}`, `null`} {
		if _, err := ParseTheme([]byte(bad)); err == nil {
			t.Error("accepted", bad)
		}
	}
}

func TestGFMTableAlignment(t *testing.T) {
	r := renderer(t, Options{Width: 600, Strict: true})
	src := "| a | b | c |\n|:---|:---:|---:|\n| X | X | X |\n"
	d := document(t, r, src)
	var xs []float64
	for _, o := range d.ops {
		if o.text == "X" {
			xs = append(xs, o.x)
		}
	}
	if len(xs) != 3 || math.Abs(xs[0]-59) > 1 || math.Abs(xs[1]-293) > 2 || math.Abs(xs[2]-527) > 2 {
		t.Fatal(xs)
	}
	long := document(t, r, strings.Replace(src, "X | X", strings.Repeat("word ", 40)+"| `code`", 1))
	if long.height <= d.height {
		t.Fatal("row did not expand")
	}
	find(t, long, "code")
}

func TestHighlight(t *testing.T) {
	r := renderer(t, Options{Strict: true})
	for _, lang := range []string{"go", "python", "unrecognized"} {
		d := document(t, r, "```"+lang+"\nif x > 0:\n    return 2\n```")
		if lang == "unrecognized" {
			first := find(t, d, "if x > 0:")
			second := find(t, d, "    return 2")
			if first.ink != r.theme.CodeText || second.ink != first.ink || first.x != second.x || first.y >= second.y {
				t.Fatal("plain code indentation or color")
			}
			continue
		}
		keyword := find(t, d, "if")
		if keyword.ink == r.theme.CodeText {
			t.Error(lang, keyword.ink)
		}
		if find(t, d, "return").x <= keyword.x {
			t.Fatal("lost indentation")
		}
	}
}

func TestFormula(t *testing.T) {
	r := renderer(t, Options{Strict: true})
	for _, s := range []string{`$\frac{a}{b}$`, `\(\frac{a}{b}\)`, `\[\frac{a}{b}\]`, "$$\n\\frac{a}{b}\n$$", "```math\n\\frac{a}{b}\n```"} {
		d := document(t, r, s)
		if find(t, d, "a").y >= find(t, d, "b").y {
			t.Fatal("fraction", s)
		}
	}
	d := document(t, r, `$x_i^n$`)
	if !(find(t, d, "i").y > find(t, d, "x").y && find(t, d, "n").y < find(t, d, "x").y) {
		t.Fatal("scripts")
	}
	for _, s := range []string{`$$\int_0^1 \sqrt[3]{\pi x}\,dx + \sum_{i=1}^n i$$`, `$$\begin{pmatrix} a&b\\c&d\end{pmatrix}$$`, `$$\begin{aligned}a&=b\\c&=d\end{aligned}$$`, `$\left(\frac{1}{2}\right) \in \mathbb{R}$`, `$\hat{x}+\vec{v}+\overline{x}$`} {
		renderSVG(t, document(t, r, s))
	}
	for _, s := range []string{`$\frac{a}$`, `$\badcommand{x}$`, `$x^{2$`, `$\begin{matrix}oops$`} {
		if _, e := r.Layout([]byte(s)); e == nil {
			t.Error("accepted", s)
		}
	}
	document(t, r, "`$\\unsupported$` and \\$5")
}

func TestImages(t *testing.T) {
	dir := t.TempDir()
	im := image.NewRGBA(image.Rect(0, 0, 800, 400))
	im.Set(1, 1, color.Black)
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	if e := os.WriteFile(filepath.Join(dir, "a b.png"), buf.Bytes(), 0644); e != nil {
		t.Fatal(e)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(buf.Bytes()) }))
	defer srv.Close()
	r := renderer(t, Options{Width: 496, BaseDir: dir, ImageLoader: LoadImage, Strict: true})
	for _, url := range []string{"a%20b.png", srv.URL, "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())} {
		d := document(t, r, "![chart]("+url+")")
		if d.height != 296 || d.ops[1].img == nil {
			t.Fatal(d.Size())
		}
		if !strings.Contains(renderSVG(t, d), "data:image/png;base64,") {
			t.Fatal("missing embedded image")
		}
		_ = d.Image()
	}
	if _, err := localImage(dir, srv.URL); err == nil {
		t.Fatal("implicit network load")
	}
	if _, err := r.Layout([]byte("![missing](no.png)")); err == nil {
		t.Fatal("missing image should fail in strict mode")
	}
	calls := 0
	r = renderer(t, Options{ImageLoader: func(_, src string) (image.Image, error) { calls++; return nil, errors.New("not found") }})
	d := document(t, r, "![fallback](a) ![again](a)")
	find(t, d, "[fallback]")
	find(t, d, "[again]")
	if calls != 1 {
		t.Fatal(calls)
	}
}

func TestConcurrentRender(t *testing.T) {
	r := renderer(t, Options{Width: 400})
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			src := []byte("$$\\sqrt{x^2}$$\n\n```go\nreturn 42\n```")
			d, err := r.Layout(src)
			if err != nil {
				t.Error(err)
				return
			}
			if err = d.WriteSVG(io.Discard); err != nil {
				t.Error(err)
			}
			_ = d.Image()
		}()
	}
	wg.Wait()
}

func TestOutputAndFallback(t *testing.T) {
	var warnings []error
	r := renderer(t, Options{Width: 460, Warn: func(err error) { warnings = append(warnings, err) }})
	d := document(t, r, `$\unknown{x}$`)
	find(t, d, `\unknown{x}`)
	if len(warnings) != 1 {
		t.Fatal(warnings)
	}
	for _, md := range []string{`Price: $5 and $10`, "$$\nnot closed", `\$`, "```txt\n$not_math$\n```"} {
		document(t, r, md)
	}
	src := []byte("Hello")
	var out bytes.Buffer
	if err := r.WriteSVG(&out, src); err != nil {
		t.Fatal(err)
	}
	if err := r.WritePNG(badWriter{}, src); err == nil {
		t.Error("expected write error")
	}
	if im, err := r.Render(src); err != nil || im.Bounds().Dx() != 460 {
		t.Fatal("image", err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "file.svg")
	if err := r.RenderToFile(src, path); err != nil {
		t.Fatal(err)
	}
	if err := r.RenderToFile([]byte(strings.Repeat("a  \n", 2000)), path); err == nil {
		t.Fatal("expected size cap")
	}
	data, e := os.ReadFile(path)
	if e != nil || !bytes.Equal(out.Bytes(), data) {
		t.Fatal("lost original output")
	}
	if err := r.RenderToFile(src, filepath.Join(dir, "file.png")); err != nil {
		t.Fatal(err)
	}
	if err := r.RenderToFile(src, filepath.Join(dir, "file.xxx")); err == nil {
		t.Fatal("unknown format")
	}
}

func TestBuiltinCodeColors(t *testing.T) {
	for _, tc := range []struct{ name, keyword, number string }{
		{ThemeWhite, "#cf222e", "#0550ae"},
		{ThemeGitHub, "#ff7b72", "#a5d6ff"},
		{ThemeVSCode, "#569cd6", "#b5cea8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			th, err := Preset(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			d := document(t, renderer(t, Options{Theme: &th}), "```go\nreturn 42\n```")
			for word, want := range map[string]string{"return": tc.keyword, "42": tc.number} {
				if got := find(t, d, word).ink; got != want {
					t.Errorf("%s color = %s, want %s", word, got, want)
				}
			}
		})
	}
}
