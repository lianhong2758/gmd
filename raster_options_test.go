package gmd

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"golang.org/x/image/draw"
)

func TestRasterOptions(t *testing.T) {
	for _, o := range []Options{{PNGCompression: 42}, {ImageScaler: &draw.Kernel{}}} {
		if _, err := New(o); err == nil {
			t.Fatal("accepted invalid raster options")
		}
	}
	const md = "![plot](signal.png)"
	var baseline []byte
	for i, level := range []png.CompressionLevel{png.DefaultCompression, png.BestSpeed, png.NoCompression, png.BestCompression} {
		opts := Options{Width: 400, BaseDir: "example", Strict: true, PNGCompression: level}
		if i == 1 {
			opts.ImageScaler = draw.BiLinear
		}
		if i == 2 {
			opts.ImageScaler = draw.CatmullRom
		}
		if i == 3 {
			opts.Width = 320
		}
		d := document(t, renderer(t, opts), md)
		im := d.Image().(*image.RGBA)
		switch i {
		case 0:
			baseline = bytes.Clone(im.Pix)
		case 1:
			if bytes.Equal(baseline, im.Pix) {
				t.Fatal("bilinear had no effect")
			}
		case 2:
			if !bytes.Equal(baseline, im.Pix) {
				t.Fatal("default is not CatmullRom")
			}
		}
		enc := png.Encoder{CompressionLevel: level}
		var want, got bytes.Buffer
		if err := enc.Encode(&want, im); err != nil {
			t.Fatal(err)
		}
		if err := d.WritePNG(&got); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.Bytes(), want.Bytes()) {
			t.Fatalf("PNG mismatch at level %d", level)
		}
	}
}

func TestConcurrentPNGReuse(t *testing.T) {
	for _, width := range []int{320, 480, 650} {
		d := document(t, renderer(t, Options{Width: width}), "# Test\n\n**bold** and *italic*")
		im := d.Image().(*image.RGBA)
		var want bytes.Buffer
		if err := png.Encode(&want, im); err != nil {
			t.Fatal(err)
		}
		t.Run(d.Size().String(), func(t *testing.T) {
			t.Parallel()
			for range 5 {
				var got bytes.Buffer
				if err := d.WritePNG(&got); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got.Bytes(), want.Bytes()) {
					t.Fatal("unexpected canvas contents")
				}
			}
		})
	}
}

func TestOriginalSizeSkipsScaler(t *testing.T) {
	src := image.NewRGBA(image.Rect(7, 9, 9, 10))
	src.SetRGBA(7, 9, color.RGBA{R: 128, A: 128})
	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	dst.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	c := NewRasterCanvas(dst)
	defer c.Close()
	// Any call to Scale would fail with a nil kernel.
	// 不提供缩放器，确保原尺寸绘制不依赖缩放。
	c.scaler = nil
	if err := c.DrawImage(ImageOp{X: 0.5, Width: 2, Height: 1, Source: src}); err != nil {
		t.Fatal(err)
	}
	if got := dst.RGBAAt(1, 0); got != (color.RGBA{R: 128, B: 127, A: 255}) {
		t.Fatalf("unexpected composite: %v", got)
	}
}
