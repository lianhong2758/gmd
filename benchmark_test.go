package gmd

import (
	"image/png"
	"io"
	"os"
	"strings"
	"testing"

	"golang.org/x/image/draw"
)

// GMD_BENCH_FONT selects a local CJK font; the other cases use bundled Go fonts.
//
// 通过 GMD_BENCH_FONT 指定本地中日韩字体，其他用例使用内置 Go 字体。
func benchmarkRenderer(b *testing.B, chinese bool) *Renderer {
	b.Helper()
	o := Options{Width: 1200, Strict: true, BaseDir: "example"}
	if chinese {
		path := os.Getenv("GMD_BENCH_FONT")
		if path == "" {
			b.Skip("set GMD_BENCH_FONT to a CJK font")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			b.Fatal(err)
		}
		o.Font = data
	}
	r, err := New(o)
	if err != nil {
		b.Fatal(err)
	}
	return r
}

var chineseText = strings.Repeat("渲染引擎在测量每段文字之后，按照字体和容器宽度计算换行位置。", 100)

func BenchmarkLayout(b *testing.B) {
	code := strings.Repeat("func sum(a, b int) int { return a + b }\n", 100)
	for _, tc := range []struct{ name, source string }{
		{"English", strings.Repeat("Markdown rendering in pure Go. ", 100)},
		{"Chinese", chineseText},
		{"Mixed", strings.Repeat("**Hello** _world_ and `code` or [link](https://example.org).\n\n", 60)},
		{"Plain", "```\n" + code + "```"}, {"Go", "```go\n" + code + "```"},
		{"Table", "|id|description|price|\n|---|---|---:|\n" + strings.Repeat("|42|the **quick** brown fox jumped over the `lazy` dog|1.00|\n", 50)},
		{"Nested", strings.Repeat("> > > > > "+strings.Repeat("long nested paragraph ", 10)+"\n\n", 40)},
		{"Math", strings.Repeat(`$$\sum_{i=1}^n \frac{1}{\sqrt{i}}$$`+"\n\n", 50)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			r := benchmarkRenderer(b, tc.name == "Chinese")
			src := []byte(tc.source)
			b.ReportAllocs()
			var doc *Document
			var err error
			for b.Loop() {
				doc, err = r.Layout(src)
				if err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(len(doc.ops)), "ops/doc")
		})
	}
}

func BenchmarkOutput(b *testing.B) {
	for _, tc := range []struct {
		name, source string
		chinese      bool
	}{
		{"English", strings.Repeat("Markdown rendering in pure Go. ", 100), false},
		{"Chinese", chineseText, true},
		{"Images", strings.Repeat("![chart](signal.png)\n\n", 10), false},
	} {
		b.Run(tc.name, func(b *testing.B) {
			r := benchmarkRenderer(b, tc.chinese)
			d, err := r.Layout([]byte(tc.source))
			if err != nil {
				b.Fatal(err)
			}
			b.Run("Draw", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					d.Image()
				}
			})
			for _, backend := range []struct {
				name  string
				write func(io.Writer) error
			}{{"PNG", d.WritePNG}, {"SVG", d.WriteSVG}} {
				b.Run(backend.name, func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						if err := backend.write(io.Discard); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}

// BenchmarkRaster isolates the drawing of slanted glyphs and block decorations.
//
// 单独测量斜体字形和块级装饰的绘制开销。
func BenchmarkRaster(b *testing.B) {
	for _, tc := range []struct{ name, source string }{
		{"Italic", strings.Repeat("*Italic text: AV, Wj and 123.* ***Bold italic.***\n\n", 40)},
		{"Shapes", strings.Repeat("> Quote with `code`\n\n---\n\n", 40)},
		{"Math", strings.Repeat(`$$\int_0^1 x^2 dx + \frac{a}{b}$$`+"\n\n", 40)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			r := benchmarkRenderer(b, false)
			d, err := r.Layout([]byte(tc.source))
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				d.Image()
			}
		})
	}
}

func BenchmarkStressPNG(b *testing.B) {
	src, err := os.ReadFile("example/stress.md")
	if err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		level  png.CompressionLevel
		scaler *draw.Kernel
	}{
		{"Default", png.DefaultCompression, draw.CatmullRom},
		{"Speed", png.BestSpeed, draw.CatmullRom},
		{"SpeedBiLinear", png.BestSpeed, draw.BiLinear},
	} {
		b.Run(tc.name, func(b *testing.B) {
			r, err := New(Options{BaseDir: "example", Strict: true, PNGCompression: tc.level, ImageScaler: tc.scaler})
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				if err := r.WritePNG(io.Discard, src); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
