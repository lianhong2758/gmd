package gmd

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"sync"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/vector"
)

// RasterCanvas paints directly into an RGBA image. Coordinates are absolute
// image coordinates. Its scratch space and font faces are not shared between
// canvases; use a separate canvas for each concurrent draw.
//
// 使用图像的绝对坐标直接在 RGBA 位图上绘制。各画布独立管理临时缓冲区和字体实例，
// 并发绘制时请为每个任务单独创建画布。
type RasterCanvas struct {
	dst    *image.RGBA
	scaler *draw.Kernel
	faces  map[faceKey]font.Face
	colors map[string]*image.Uniform
	shapes vector.Rasterizer
	italic italicFace
	strip  bool // PNG strip with vector guard rows
}

// NewRasterCanvas wraps dst without clearing it. Document.Draw paints the
// background first. Call Close when finished; dst remains owned by the caller.
//
// 包装目标位图 dst，不清空像素。Document.Draw 会先绘制背景。
// 绘制结束后请调用 Close，位图仍归调用方所有。
func NewRasterCanvas(dst *image.RGBA) *RasterCanvas {
	return &RasterCanvas{dst: dst, scaler: draw.CatmullRom, faces: make(map[faceKey]font.Face), colors: make(map[string]*image.Uniform)}
}

// Close releases cached font faces and scratch space, not the destination.
//
// 释放缓存的字体实例和临时缓冲区，不影响目标位图。
func (c *RasterCanvas) Close() error {
	closeFaces(c.faces)
	clear(c.faces)
	clear(c.colors)
	c.shapes = vector.Rasterizer{}
	c.italic = italicFace{}
	return nil
}

// Image renders a fresh bitmap, independent of earlier calls.
//
// 每次调用都生成一张独立的新位图。
func (d *Document) Image() image.Image {
	// Keep the original image-only API. Layout validates all input primitives.
	// 排版阶段已校验所有输入图元，这里保留只返回图像的原有接口。
	dst, _ := d.rasterize()
	return dst
}

func (d *Document) rasterize() (*image.RGBA, error) {
	dst := image.NewRGBA(image.Rect(0, 0, d.width, d.height))
	c := NewRasterCanvas(dst)
	defer c.Close()
	return dst, d.Draw(c)
}

// Only pool private PNG canvases. Draw repaints the opaque background first.
// 仅复用 PNG 编码内部的画布。Draw 会先用不透明背景覆盖整个页面。
var pngCanvases, pngStrips sync.Pool

const maxPooledPixelsBytes = 32 << 20

func acquirePNGCanvas(size image.Point, strip bool) *RasterCanvas {
	pool := &pngCanvases
	if strip {
		pool = &pngStrips
	}
	c, _ := pool.Get().(*RasterCanvas)
	if c == nil {
		c = NewRasterCanvas(&image.RGBA{})
	}
	n := 4 * size.X * size.Y
	if cap(c.dst.Pix) < n {
		// Leave space for slightly taller pages without retaining oversized buffers.
		capacity := max(n, min(n+n/4, maxPooledPixelsBytes))
		c.dst.Pix = make([]byte, n, capacity)
	}
	c.dst.Pix = c.dst.Pix[:n]
	c.dst.Stride = 4 * size.X
	c.dst.Rect = image.Rectangle{Max: size}
	c.strip = strip
	return c
}

func releasePNGCanvas(c *RasterCanvas) {
	c.Close()
	if cap(c.dst.Pix) > maxPooledPixelsBytes {
		return
	}
	if c.strip {
		pngStrips.Put(c)
	} else {
		pngCanvases.Put(c)
	}
}

func (c *RasterCanvas) ink(hex string) (*image.Uniform, error) {
	if c.dst == nil {
		return nil, fmt.Errorf("gmd: nil raster destination")
	}
	if src := c.colors[hex]; src != nil {
		return src, nil
	}
	if len(hex) != 7 || hex[0] != '#' {
		return nil, fmt.Errorf("gmd: expected #RRGGBB, got %q", hex)
	}
	v, err := strconv.ParseUint(hex[1:], 16, 24)
	if err != nil {
		return nil, fmt.Errorf("gmd: invalid color %q", hex)
	}
	src := image.NewUniform(color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255})
	c.colors[hex] = src
	return src, nil
}

// DrawImage scales the source only when its pixel dimensions change and
// composites it over the existing pixels.
//
// 仅在像素尺寸变化时缩放源图，再叠加到已有像素上。
func (c *RasterCanvas) DrawImage(o ImageOp) error {
	if c.dst == nil {
		return fmt.Errorf("gmd: nil raster destination")
	}
	if o.Source == nil {
		return fmt.Errorf("gmd: missing image source")
	}
	if o.Width <= 0 || o.Height <= 0 {
		return nil
	}
	dst := image.Rect(int(math.Round(o.X)), int(math.Round(o.Y)), int(math.Round(o.X+o.Width)), int(math.Round(o.Y+o.Height)))
	if dst.Empty() || !dst.Overlaps(c.dst.Bounds()) {
		return nil
	}
	if v, ok := o.Source.(*svgImage); ok {
		im, err := v.raster(dst.Size())
		if err != nil {
			return err
		}
		o.Source = im
	}
	src := o.Source.Bounds()
	if dst.Size() == src.Size() {
		draw.Draw(c.dst, dst, o.Source, src.Min, draw.Over)
		return nil
	}
	c.scaler.Scale(c.dst, dst, o.Source, src, draw.Over, nil)
	return nil
}
