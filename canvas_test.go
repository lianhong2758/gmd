package gmd_test

import (
	"errors"
	"image"
	"reflect"
	"testing"

	"github.com/lianhong2758/gmd"
)

type recorder struct {
	calls   []any
	textErr error
}

func (c *recorder) DrawRect(r gmd.Rect) error     { c.calls = append(c.calls, r); return nil }
func (c *recorder) DrawText(r gmd.TextRun) error  { c.calls = append(c.calls, r); return c.textErr }
func (c *recorder) DrawImage(r gmd.ImageOp) error { c.calls = append(c.calls, r); return nil }

func TestCustomCanvas(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 20, 12))
	r, err := gmd.New(gmd.Options{Width: 320, Strict: true, ImageLoader: func(_, _ string) (image.Image, error) { return src, nil }})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := r.Layout([]byte("**hello world**\n\n![x](local)"))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Draw(nil) == nil {
		t.Fatal("accepted nil canvas")
	}
	stop := errors.New("stop")
	failed := recorder{textErr: stop}
	if doc.Draw(&failed) != stop || len(failed.calls) != 2 {
		t.Fatal("did not stop at first error")
	}
	var out recorder
	if err := doc.Draw(&out); err != nil || len(out.calls) != 3 {
		t.Fatal(out.calls, err)
	}
	background := out.calls[0].(gmd.Rect)
	run := out.calls[1].(gmd.TextRun)
	im := out.calls[2].(gmd.ImageOp)
	if background.Width != 320 || background.Height != float64(doc.Size().Y) || background.Color != "#ffffff" {
		t.Fatal(background)
	}
	if run.Text != "hello world" || !run.Bold || run.Italic || run.Font == nil || run.Size != 22 || run.Y <= 48 || run.X != 48 {
		t.Fatal(run)
	}
	if im.X != 150 || im.Y <= run.Y || im.Width != 20 || im.Height != 12 || im.Source != src {
		t.Fatal(im)
	}
	var again recorder
	if err := doc.Draw(&again); err != nil || !reflect.DeepEqual(out.calls, again.calls) {
		t.Fatal("unstable replay", err)
	}
}
