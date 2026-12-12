package gmd_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/lianhong2758/gmd"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/sfnt"
)

func TestRasterReplay(t *testing.T) {
	r, err := gmd.New(gmd.Options{Width: 400, Strict: true})
	if err != nil {
		t.Fatal(err)
	}
	d, err := r.Layout([]byte("> **bold** *italic* ***both***\n\n$\\frac{x}{y}$"))
	if err != nil {
		t.Fatal(err)
	}
	want := d.Image().(*image.RGBA)
	dst := image.NewRGBA(want.Bounds())
	c := gmd.NewRasterCanvas(dst)
	for i := 0; i < 2; i++ {
		clear(dst.Pix)
		if err := d.Draw(c); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(dst.Pix, want.Pix) {
			t.Fatal("replaying to an existing canvas changed the pixels")
		}
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dst.Pix, want.Pix) {
		t.Fatal("Close modified caller's image")
	}
}

func TestRasterShapes(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 100, 190))
	c := gmd.NewRasterCanvas(dst)
	defer c.Close()
	paint := func(r gmd.Rect) {
		t.Helper()
		if err := c.DrawRect(r); err != nil {
			t.Fatal(err)
		}
	}
	paint(gmd.Rect{X: 2, Y: 1, Width: 33, Height: 20, Color: "#abcdef"})
	if dst.RGBAAt(2, 1) != (color.RGBA{0xab, 0xcd, 0xef, 255}) || dst.RGBAAt(35, 1).A != 0 {
		t.Fatal("incorrect fill or bounds")
	}
	paint(gmd.Rect{X: 0, Y: 24.75, Width: 50, Height: .5, Color: "#ffffff"})
	for _, y := range []int{24, 25} {
		if a := dst.RGBAAt(25, y).A; a < 62 || a > 65 {
			t.Fatalf("line y=%d alpha=%d", y, a)
		}
	}
	paint(gmd.Rect{X: 10.5, Y: 30.25, Width: 79, Height: 151, Radius: 18, Color: "#aaccee"})
	if dst.RGBAAt(11, 31).A != 0 || dst.RGBAAt(11, 180).A != 0 {
		t.Fatal("rounded corners filled in")
	}
	for y := 50; y < 160; y++ {
		if a := dst.RGBAAt(10, y).A; a < 126 || a > 129 {
			t.Fatalf("edge seam at y=%d, alpha=%d", y, a)
		}
		if dst.RGBAAt(50, y).A != 255 {
			t.Fatalf("gap at y=%d", y)
		}
	}
}

func TestRasterClip(t *testing.T) {
	full := image.NewRGBA(image.Rect(0, 0, 240, 240))
	clip := image.Rect(20, 25, 205, 180)
	small := image.NewRGBA(clip)
	for _, dst := range []*image.RGBA{full, small} {
		c := gmd.NewRasterCanvas(dst)
		defer c.Close()
		for _, r := range []gmd.Rect{
			{X: 10, Y: 12.25, Width: 215, Height: 217.5, Radius: 89, Color: "#aa5522"},
			{X: 18.5, Y: 30, Width: 240, Height: 4.5, Radius: 50, Color: "#005588"},
			{X: -10, Y: 80, Width: 300, Height: 20, Color: "#201080"},
		} {
			if err := c.DrawRect(r); err != nil {
				t.Fatal(err)
			}
		}
	}
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		for x := clip.Min.X; x < clip.Max.X; x++ {
			a, b := full.RGBAAt(x, y), small.RGBAAt(x, y)
			if max(a.A, b.A)-min(a.A, b.A) > 2 || max(a.B, b.B)-min(a.B, b.B) > 2 {
				t.Fatalf("clipping at (%d,%d): %v vs %v", x, y, a, b)
			}
		}
	}
}

func TestRasterItalic(t *testing.T) {
	f, err := sfnt.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	render := func(italic, bold bool) *image.RGBA {
		dst := image.NewRGBA(image.Rect(0, 0, 200, 100))
		c := gmd.NewRasterCanvas(dst)
		defer c.Close()
		if err := c.DrawText(gmd.TextRun{X: 15, Y: 70, Size: 64, Text: "I I", Font: f, Color: "#224466", Italic: italic, Bold: bold}); err != nil {
			t.Fatal(err)
		}
		return dst
	}
	plain, slant, both := render(false, false), render(true, false), render(true, true)
	// The top shifts right around the baseline, the bottom stays in place,
	// and the advance through a space is unchanged.
	// 以基线为轴倾斜后，顶部右移、底部不动，空格的前进宽度不变。
	span := func(dst *image.RGBA, y int) (int, int) {
		left, right := 200, -1
		for x := 0; x < 200; x++ {
			if dst.RGBAAt(x, y).A > 127 {
				left = min(left, x)
				right = x
			}
		}
		if right < left {
			t.Fatalf("missing ink at y=%d", y)
		}
		return left, right
	}
	for _, y := range []int{29, 67} {
		x0, x1 := span(plain, y)
		i0, i1 := span(slant, y)
		_, b1 := span(both, y)
		shift := int(.18 * float64(70-y))
		if i0-x0 < shift-1 || i0-x0 > shift+1 || i1-x1 < shift-1 || i1-x1 > shift+1 || b1 <= i1 {
			t.Fatalf("y=%d plain %d:%d italic %d:%d bold end %d", y, x0, x1, i0, i1, b1)
		}
	}
}

func TestRasterInvalidInput(t *testing.T) {
	c := gmd.NewRasterCanvas(image.NewRGBA(image.Rect(0, 0, 32, 32)))
	defer c.Close()
	for _, s := range []string{"", "red", "#xxyyzz"} {
		if c.DrawRect(gmd.Rect{Width: 10, Height: 10, Color: s}) == nil {
			t.Fatalf("accepted %q", s)
		}
	}
	if c.DrawText(gmd.TextRun{Text: "x", Size: 12}) == nil || c.DrawImage(gmd.ImageOp{}) == nil {
		t.Fatal("missing font or image accepted")
	}
}
