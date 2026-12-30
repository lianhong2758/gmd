package example_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/lianhong2758/gmd"
	"golang.org/x/image/draw"
)

// Cross several strip boundaries with fractional edges, overlapping shapes,
// translucent pixels and a tall polygon. The last strip is deliberately short.
type stripFixture struct{}

func (stripFixture) Name() string        { return "stripfixture" }
func (stripFixture) Languages() []string { return []string{"stripfixture"} }
func (stripFixture) Render(c *gmd.RenderContext, _ string) (*gmd.Block, error) {
	b := c.NewBlock(c.Width, 8361)
	b.DrawRect(gmd.Rect{X: 4.25, Y: 20.75, Width: c.Width - 12.5, Height: 8300.5, Radius: 35, Color: "#cbd9ff"})
	b.DrawPolygon([]gmd.Point{{X: 6, Y: 13}, {X: c.Width - 8, Y: 8123.7}, {X: 33.5, Y: 8231}}, "#318390")
	im := image.NewRGBA(image.Rect(0, 0, 160, 95))
	for y := range 95 {
		for x := range 160 {
			im.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), 80, 191})
		}
	}
	for y := 2048.; y <= 8192; y += 2048 {
		b.DrawImage(gmd.ImageOp{X: 50, Y: y - 165.25, Width: 314.25, Height: 221.5, Source: im})
		b.DrawRect(gmd.Rect{X: 400, Y: y - 75.5, Width: 300, Height: 113, Radius: 49, Color: "#feef99"})
		b.DrawText(420, y-69, "Across rows", 40, "#152647")
	}
	return b, nil
}

// Compare the actual WritePNG path with the independent full-page renderer.
func checkPNG(t *testing.T, d *gmd.Document, level png.CompressionLevel) {
	t.Helper()
	var got, want bytes.Buffer
	if err := d.WritePNG(&got); err != nil {
		t.Fatal(err)
	}
	enc := png.Encoder{CompressionLevel: level}
	if err := enc.Encode(&want, d.Image()); err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(got.Bytes(), want.Bytes()) {
		return
	}
	a, err := png.Decode(&got)
	if err != nil {
		t.Fatal(err)
	}
	b, err := png.Decode(&want)
	if err != nil {
		t.Fatal(err)
	}
	if a.Bounds() != b.Bounds() {
		t.Fatalf("bounds %v, want %v", a.Bounds(), b.Bounds())
	}
	for y := range d.Size().Y {
		for x := range d.Size().X {
			if a.At(x, y) != b.At(x, y) {
				t.Fatalf("pixel (%d,%d): %v, want %v", x, y, a.At(x, y), b.At(x, y))
			}
		}
	}
}

func TestStripPNG(t *testing.T) {
	if testing.Short() {
		t.Skip("full-page reference bitmap")
	}
	src, err := os.ReadFile("stress.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		width  int
		src    []byte
		scaler *draw.Kernel
		level  png.CompressionLevel
	}{
		{"mixed", 1200, bytes.Repeat(append(src, 10, 10), 3), draw.CatmullRom, png.DefaultCompression},
		{"boundaries", 1024, []byte("~~~stripfixture\n~~~"), draw.BiLinear, png.BestSpeed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := gmd.New(gmd.Options{Width: tc.width, Extensions: append(allExtensions(), stripFixture{}), Strict: true, PNGCompression: tc.level, ImageScaler: tc.scaler})
			if err != nil {
				t.Fatal(err)
			}
			d, err := r.Layout(tc.src)
			if err != nil {
				t.Fatal(err)
			}
			if d.Size().X*d.Size().Y*4 <= 32<<20 {
				t.Fatalf("fixture too small: %v", d.Size())
			}
			checkPNG(t, d, tc.level)
		})
	}
}

type failedPNGWriter struct{}

func (failedPNGWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestPNGPools(t *testing.T) {
	for i, level := range []png.CompressionLevel{png.BestSpeed, png.NoCompression, png.DefaultCompression, png.BestCompression} {
		t.Run([]string{"speed", "none", "default", "best"}[i], func(t *testing.T) {
			t.Parallel()
			r, err := gmd.New(gmd.Options{Width: 360 + 41*i, PNGCompression: level})
			if err != nil {
				t.Fatal(err)
			}
			for _, n := range []int{5, 6, 1} {
				doc, err := r.Layout([]byte(strings.Repeat("**Bold** and *italic*\n\n", n)))
				if err != nil {
					t.Fatal(err)
				}
				if n == 6 {
					if err := doc.WritePNG(failedPNGWriter{}); err != io.ErrClosedPipe {
						t.Fatalf("writer error: %v", err)
					}
				}
				checkPNG(t, doc, level)
			}
		})
	}
}
