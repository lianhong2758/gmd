package gmd

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

// Document is an immutable, fully measured display list; reuse it for both formats.
//
// 文档保存排版完成的只读绘制指令，可复用于 PNG 和 SVG 输出。
type Document struct {
	width, height  int
	ops            []operation
	pngCompression png.CompressionLevel
	imageScaler    *draw.Kernel
}

// Size returns the page dimensions in pixels, including padding.
//
// 返回包含内边距的页面宽高，单位为像素。
func (d *Document) Size() image.Point { return image.Pt(d.width, d.height) }

// Render lays out Markdown and returns a new bitmap.
//
// 对 Markdown 排版并生成一张新位图。
func (r *Renderer) Render(src []byte) (image.Image, error) {
	d, err := r.Layout(src)
	if err != nil {
		return nil, err
	}
	return d.rasterize()
}

// WritePNG rasterizes the document and writes a PNG to w without closing it.
//
// 将排版结果绘制为位图并以 PNG 格式写入 w，不关闭 w。
func (d *Document) WritePNG(w io.Writer) error {
	if d.width*d.height > maxPooledPixelsBytes/4 {
		return d.writeStripPNG(w)
	}
	c := acquirePNGCanvas(d.Size(), false)
	defer releasePNGCanvas(c)
	if err := d.Draw(c); err != nil {
		return err
	}
	// The encoder can retain its input. Detach the pixel slice after encoding.
	img := *c.dst
	err := d.encodePNG(w, &img)
	img = image.RGBA{}
	return err
}

// WritePNG lays out Markdown and writes a PNG to w without closing it.
//
// 对 Markdown 排版并将 PNG 写入 w，不关闭 w。
func (r *Renderer) WritePNG(w io.Writer, src []byte) error {
	d, err := r.Layout(src)
	if err != nil {
		return err
	}
	return d.WritePNG(w)
}

// WriteSVG lays out Markdown and writes an SVG to w without closing it.
//
// 对 Markdown 排版并将 SVG 写入 w，不关闭 w。
func (r *Renderer) WriteSVG(w io.Writer, src []byte) error {
	d, err := r.Layout(src)
	if err != nil {
		return err
	}
	return d.WriteSVG(w)
}

// RenderToFile chooses SVG by suffix, PNG for .png or no suffix. Render to a
// temporary file first so errors do not truncate a pre-existing output.
//
// 按扩展名选择格式：.svg 输出 SVG，.png 或无扩展名输出 PNG。
// 先写临时文件，渲染失败时保留原文件。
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
