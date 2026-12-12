package gmd

import (
	"image"
	"math"

	"github.com/FloatTech/gg"
	"golang.org/x/image/draw"
	"golang.org/x/image/font"
)

// Coordinates are relative to the top left, except the text y (baseline).
type operation struct {
	x, y, w, h, radius float64
	ink, text          string
	face               faceKey
	bold, italic       bool
	img                image.Image
}

type box struct {
	w, h, base float64
	ops        []operation
}

func (b *box) place(child box, x, y float64) {
	for _, op := range child.ops {
		op.x += x
		op.y += y
		b.ops = append(b.ops, op)
	}
}

func (b *box) rect(x, y, w, h, r float64, c string) {
	if w > 0 && h > 0 {
		b.ops = append(b.ops, operation{x: x, y: y, w: w, h: h, radius: min(r, w/2, h/2), ink: c})
	}
}

func (b *box) scale(k float64) {
	b.w *= k
	b.h *= k
	b.base *= k
	for i := range b.ops {
		o := &b.ops[i]
		o.x *= k
		o.y *= k
		o.w *= k
		o.h *= k
		o.face.size *= k
	}
}

// Both canvases consume exactly the same positioned primitives.
type canvas interface{ paint(operation) error }

func (d *Document) draw(c canvas) error {
	for _, op := range d.ops {
		if err := c.paint(op); err != nil {
			return err
		}
	}
	return nil
}

type ggCanvas struct {
	*gg.Context
	faces map[faceKey]font.Face
}

func (d *Document) Image() image.Image {
	c := ggCanvas{gg.NewContext(d.width, d.height), make(map[faceKey]font.Face)}
	defer closeFaces(c.faces)
	_ = d.draw(&c) // the in-memory backend has no fallible I/O
	return c.Context.Image()
}

func (c *ggCanvas) paint(o operation) error {
	if o.img != nil {
		dst := image.Rect(int(math.Round(o.x)), int(math.Round(o.y)), int(math.Round(o.x+o.w)), int(math.Round(o.y+o.h)))
		draw.CatmullRom.Scale(c.Image().(draw.Image), dst, o.img, o.img.Bounds(), draw.Over, nil)
		return nil
	}
	c.SetHexColor(o.ink)
	if o.text == "" {
		if o.radius == 0 {
			c.DrawRectangle(o.x, o.y, o.w, o.h)
		} else {
			c.DrawRoundedRectangle(o.x, o.y, o.w, o.h, o.radius)
		}
		c.Fill()
		return nil
	}
	c.SetFontFace(o.face.get(c.faces))
	if o.italic {
		c.Push()
		c.ShearAbout(-.18, 0, o.x, o.y)
		defer c.Pop()
	}
	c.DrawString(o.text, o.x, o.y)
	if o.bold {
		c.DrawString(o.text, o.x+o.face.size*.035, o.y)
	}
	return nil
}
