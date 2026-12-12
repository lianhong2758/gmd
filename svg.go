package gmd

import (
	"bufio"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image/png"
	"io"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// Use glyph outlines, not system <text> substitution: CJK, formulas and code
// keep their exact advances on machines without the original fonts.
type svgCanvas struct {
	*bufio.Writer
	glyphs map[glyphKey]int
	buf    sfnt.Buffer
}

type glyphKey struct {
	font  *sfnt.Font
	index sfnt.GlyphIndex
}

func (d *Document) WriteSVG(w io.Writer) error {
	c := &svgCanvas{Writer: bufio.NewWriter(w), glyphs: make(map[glyphKey]int)}
	fmt.Fprintf(c, `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", d.width, d.height, d.width, d.height)
	if err := d.draw(c); err != nil {
		return err
	}
	c.WriteString("</svg>\n")
	return c.Flush()
}

func (c *svgCanvas) paint(o operation) error {
	if o.img != nil {
		fmt.Fprintf(c, `<image x="%.3f" y="%.3f" width="%.3f" height="%.3f" xlink:href="data:image/png;base64,`, o.x, o.y, o.w, o.h)
		enc := base64.NewEncoder(base64.StdEncoding, c)
		if err := png.Encode(enc, o.img); err != nil {
			return err
		}
		if err := enc.Close(); err != nil {
			return err
		}
		_, err := c.WriteString("\"/>\n")
		return err
	}
	if o.text == "" {
		_, err := fmt.Fprintf(c, `<rect x="%.3f" y="%.3f" width="%.3f" height="%.3f" rx="%.3f" fill="%s"/>`+"\n", o.x, o.y, o.w, o.h, o.radius, o.ink)
		return err
	}
	shear := 0.
	if o.italic {
		shear = -.18
	}
	fmt.Fprintf(c, `<g fill="%s" transform="matrix(1 0 %.2f 1 %.3f %.3f)" aria-label="`, o.ink, shear, o.x, o.y)
	if err := xml.EscapeText(c, []byte(o.text)); err != nil {
		return err
	}
	c.WriteString(`">`)
	f := o.face.f
	var last sfnt.GlyphIndex
	var x fixed.Int26_6
	size := o.face.ppem()
	for i, r := range o.text {
		idx, err := f.GlyphIndex(&c.buf, r)
		if err != nil {
			return err
		}
		if i > 0 {
			k, _ := f.Kern(&c.buf, last, idx, size, font.HintingNone)
			x += k
		}
		id, err := c.glyph(glyphKey{f, idx})
		if err != nil {
			return err
		}
		use := func(dx float64) {
			fmt.Fprintf(c, `<use xlink:href="#g%d" transform="translate(%.4f 0) scale(%.8f)"/>`, id, float64(x)/64+dx, o.face.size/1024)
		}
		use(0)
		if o.bold {
			use(o.face.size * .035)
		}
		a, err := f.GlyphAdvance(&c.buf, idx, size, font.HintingNone)
		if err != nil {
			return err
		}
		x += a
		last = idx
	}
	_, err := c.WriteString("</g>\n")
	return err
}

func (c *svgCanvas) glyph(k glyphKey) (int, error) {
	if id, ok := c.glyphs[k]; ok {
		return id, nil
	}
	segs, err := k.font.LoadGlyph(&c.buf, k.index, fixed.I(1024), nil)
	if err != nil {
		return 0, err
	}
	var b strings.Builder
	for _, s := range segs {
		count := 1
		switch s.Op {
		case sfnt.SegmentOpMoveTo:
			b.WriteByte('M')
		case sfnt.SegmentOpLineTo:
			b.WriteByte('L')
		case sfnt.SegmentOpQuadTo:
			b.WriteByte('Q')
			count = 2
		case sfnt.SegmentOpCubeTo:
			b.WriteByte('C')
			count = 3
		}
		for _, pt := range s.Args[:count] {
			fmt.Fprintf(&b, "%.3f %.3f ", float64(pt.X)/64, float64(pt.Y)/64)
		}
	}
	id := len(c.glyphs) + 1
	c.glyphs[k] = id
	_, err = fmt.Fprintf(c, `<defs><path id="g%d" d="%s"/></defs>`, id, b.String())
	return id, err
}
