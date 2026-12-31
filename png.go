package gmd

import (
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"sync"

	"golang.org/x/image/font"
)

// Hand a private encoder buffer to each write. Recycle only successful writes
// so an error retained by the standard encoder cannot keep caller data alive.
var pngBuffers sync.Pool

type pngBuffer struct {
	io.Writer
	buf *png.EncoderBuffer
}

func (p *pngBuffer) Get() *png.EncoderBuffer  { return p.buf }
func (p *pngBuffer) Put(b *png.EncoderBuffer) { p.buf = b }

func (d *Document) encodePNG(w io.Writer, src image.Image) error {
	b, _ := pngBuffers.Get().(*pngBuffer)
	if b == nil {
		b = &pngBuffer{}
	}
	enc := png.Encoder{CompressionLevel: d.pngCompression, BufferPool: b}
	b.Writer = w
	err := enc.Encode(b, src)
	b.Writer = nil
	if err == nil {
		pngBuffers.Put(b)
	}
	return err
}

const (
	pngStripBytes = 8 << 20
	// Match the largest internal vector rasterization band (polygons).
	vectorGuard = 128
)

// Keep the original 64/128-row rasterization grid even when clipping. The
// discarded leading rows fit in the guard; no output scanline is skipped.
func alignedBand(start, origin, step int) int {
	origin = max(0, origin)
	return origin + ((start-origin+step-1)/step)*step
}

// stripImage is used only by the synchronous, scanline-ordered PNG encoder.
// Each strip retains document coordinates; only its central rows are encoded.
type stripImage struct {
	doc     *Document
	canvas  *RasterCanvas
	rows    int
	index   [][]int
	current int
	y       int
	row     []byte
	pixel   color.RGBA
	err     error
}

func (d *Document) writeStripPNG(w io.Writer) error {
	rows := min(2048, pngStripBytes/(4*d.width))
	c := acquirePNGCanvas(image.Pt(d.width, rows+2*vectorGuard), true)
	defer releasePNGCanvas(c)
	if d.imageScaler != nil {
		c.scaler = d.imageScaler
	}
	s := &stripImage{doc: d, canvas: c, rows: rows, current: -1, y: -1}
	s.buildIndex()
	err := d.encodePNG(w, s)
	if s.err != nil {
		err = s.err
	}
	*s = stripImage{}
	return err
}

// Keep painter order within each strip. Only the operation indices are
// duplicated, never the image data, paths, or text.
func (s *stripImage) buildIndex() {
	d := s.doc
	s.index = make([][]int, (d.height+s.rows-1)/s.rows)
	for i := range d.ops {
		o := &d.ops[i]
		top, bottom := int(math.Floor(o.y)), int(math.Ceil(o.y+o.h))
		switch {
		case o.points != nil:
			r := polygonBounds(o.points)
			top, bottom = r.Min.Y, r.Max.Y
		case o.path == nil && o.text != "":
			// Font-wide ink bounds include overhangs above/below the baseline.
			bounds, err := o.face.f.Bounds(nil, o.face.ppem(), font.HintingNone)
			if err != nil {
				top, bottom = 0, d.height
			} else {
				top = int(math.Floor(o.y)) + bounds.Min.Y.Floor() - 1
				bottom = int(math.Ceil(o.y)) + bounds.Max.Y.Ceil() + 1
			}
		}
		top = max(0, top)
		bottom = min(d.height, bottom)
		if bottom <= top {
			continue
		}
		for n := top / s.rows; n <= (bottom-1)/s.rows; n++ {
			s.index[n] = append(s.index[n], i)
		}
	}
}

func (s *stripImage) Bounds() image.Rectangle { return image.Rectangle{Max: s.doc.Size()} }
func (s *stripImage) ColorModel() color.Model { return color.RGBAModel }
func (s *stripImage) Opaque() bool            { return true }

func (s *stripImage) renderStrip(n int) error {
	start := max(0, n*s.rows-vectorGuard)
	end := min(s.doc.height, (n+1)*s.rows+vectorGuard)
	s.canvas.dst.Rect = image.Rect(0, start, s.doc.width, end)
	for _, i := range s.index[n] {
		if err := s.doc.drawOp(s.canvas, &s.doc.ops[i]); err != nil {
			return err
		}
	}
	s.current = n
	return nil
}

func (s *stripImage) At(x, y int) color.Color {
	if y != s.y {
		if n := y / s.rows; n != s.current && s.err == nil {
			s.err = s.renderStrip(n)
		}
		if s.err != nil {
			return color.Black
		}
		dst := s.canvas.dst
		i := dst.PixOffset(0, y)
		s.row = dst.Pix[i : i+dst.Stride]
		s.y = y
	}
	// image/png immediately consumes RGBA(); avoid boxing a color per pixel.
	i := 4 * x
	p := s.row[i : i+4]
	s.pixel = color.RGBA{R: p[0], G: p[1], B: p[2], A: p[3]}
	return &s.pixel
}
