// Package gmd lays out Markdown once and paints it on GG or SVG canvases.
package gmd

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/image/font"
)

// Options is copied by New. Font slices must remain immutable. ImageLoader
// replaces the default file/data loader (use LoadImage for trusted HTTP input).
type Options struct {
	Width                                    int
	Theme                                    *Theme
	BaseDir                                  string
	Font, MonoFont, EmojiFont                []byte
	FontIndex, MonoFontIndex, EmojiFontIndex int
	ImageLoader                              func(baseDir, src string) (image.Image, error)
	Strict                                   bool // fail on missing images, unsupported math or missing glyphs
	Warn                                     func(error)
}

type Renderer struct {
	options Options
	theme   Theme
	fonts   fontSet
}

func New(o Options) (*Renderer, error) {
	if o.Width == 0 {
		o.Width = 1200
	}
	t, _ := Preset(ThemeWhite)
	if o.Theme != nil {
		t = *o.Theme
	}
	if err := t.validate(); err != nil {
		return nil, err
	}
	if o.Width > 16384 || float64(o.Width) < 2*t.Padding+4*t.BaseFontSize {
		return nil, fmt.Errorf("invalid width %d for font size and padding", o.Width)
	}
	if o.ImageLoader == nil {
		o.ImageLoader = localImage
	}
	fs, err := loadFonts(o)
	if err != nil {
		return nil, err
	}
	return &Renderer{options: o, theme: t, fonts: fs}, nil
}

// A layout owns all mutable state, including font.Face instances.
type layout struct {
	*Renderer
	src     []byte
	faces   map[faceKey]font.Face
	images  map[string]image.Image
	err     error
	missing map[rune]bool
}

func (l *layout) issue(err error) {
	if l.options.Strict {
		l.fail(err)
	} else if l.options.Warn != nil {
		l.options.Warn(err)
	}
}

func (l *layout) fail(err error) {
	if l.err == nil {
		l.err = err
	}
}

func (l *layout) checkHeight(h float64) {
	if h > 32767 || h*float64(l.options.Width) > 48e6 {
		l.fail(fmt.Errorf("document too tall; split into smaller documents"))
	}
}

// Document is an immutable, fully measured display list; reuse it for both formats.
type Document struct {
	width, height int
	ops           []operation
}

func (d *Document) Size() image.Point { return image.Pt(d.width, d.height) }

// Layout parses Markdown, resolves resources and computes all positions. No
// output canvas is allocated until the caller selects a backend.
func (r *Renderer) Layout(src []byte) (*Document, error) {
	src = bytes.TrimPrefix(src, []byte{0xef, 0xbb, 0xbf})
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	l := &layout{
		Renderer: r, src: src,
		faces:   make(map[faceKey]font.Face),
		images:  make(map[string]image.Image),
		missing: make(map[rune]bool),
	}
	defer closeFaces(l.faces)
	md := goldmark.New(goldmark.WithExtensions(extension.GFM), goldmark.WithParserOptions(parser.WithInlineParsers(util.Prioritized(mathParser{}, 150))))
	root := md.Parser().Parse(text.NewReader(src))
	pad := r.theme.Padding
	content := l.blocks(root, float64(r.options.Width)-2*pad, 0)
	h := max(1, math.Ceil(content.h+2*pad))
	l.checkHeight(h)
	if l.err != nil {
		return nil, l.err
	}
	var page box
	page.rect(0, 0, float64(r.options.Width), h, 0, r.theme.Background)
	page.place(content, pad, pad)
	return &Document{r.options.Width, int(h), page.ops}, nil
}

func (r *Renderer) Render(src []byte) (image.Image, error) {
	d, err := r.Layout(src)
	if err != nil {
		return nil, err
	}
	return d.Image(), nil
}

func (d *Document) WritePNG(w io.Writer) error { return png.Encode(w, d.Image()) }

func (r *Renderer) WritePNG(w io.Writer, src []byte) error {
	d, err := r.Layout(src)
	if err != nil {
		return err
	}
	return d.WritePNG(w)
}

func (r *Renderer) WriteSVG(w io.Writer, src []byte) error {
	d, err := r.Layout(src)
	if err != nil {
		return err
	}
	return d.WriteSVG(w)
}

// RenderToFile chooses SVG by suffix, PNG for .png or no suffix. Render to a
// temporary file first so errors do not truncate a pre-existing output.
func (r *Renderer) RenderToFile(src []byte, path string) error {
	ext := strings.ToLower(filepath.Ext(path))
	if ext != ".png" && ext != ".svg" && ext != "" {
		return fmt.Errorf("unsupported output format %q", ext)
	}
	d, err := r.Layout(src)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".gmd-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if ext == ".svg" {
		err = d.WriteSVG(f)
	} else {
		err = d.WritePNG(f)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
