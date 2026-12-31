package gmd

import (
	"fmt"
	"image"
	"image/color"
	"sync"

	"github.com/xo/okage"
	"github.com/xo/okage/svg"
)

// SVGs may use local fragment references but cannot load arbitrary files,
// network resources or recursively embedded images.
var svgReader = sync.OnceValue(func() *svg.Renderer {
	return svg.New(svg.WithMaxDepth(128), svg.WithImageHrefResolver(svg.ImageHrefResolver{
		ResolveString: func(string) (svg.ImageKind, bool) { return nil, false },
		ResolveData:   func(string, []byte) (svg.ImageKind, bool) { return nil, false },
	}))
})

// Keep the parsed tree for vector output. Only image.Image callers using At
// need a full bitmap at the intrinsic size.
type svgImage struct {
	tree   *svg.Tree
	size   image.Point
	native func() *image.RGBA
}

func decodeSVG(data []byte) (image.Image, error) {
	doc, err := svgReader().Parse(data)
	if err != nil {
		return nil, fmt.Errorf("SVG: %w", err)
	}
	cfg, err := doc.Config()
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 24000000/cfg.Height {
		return nil, fmt.Errorf("invalid or oversized SVG dimensions")
	}
	v := &svgImage{tree: doc.Tree(), size: image.Pt(cfg.Width, cfg.Height)}
	v.native = sync.OnceValue(func() *image.RGBA {
		// Config and the pixel limit already validated the intrinsic dimensions.
		im, err := v.raster(v.size)
		if err != nil {
			return &image.RGBA{}
		}
		return im
	})
	return v, nil
}

func (v *svgImage) Bounds() image.Rectangle { return image.Rectangle{Max: v.size} }
func (v *svgImage) ColorModel() color.Model { return color.RGBAModel }
func (v *svgImage) At(x, y int) color.Color { return v.native().At(x, y) }

func (v *svgImage) raster(size image.Point) (*image.RGBA, error) {
	if size.X <= 0 || size.Y <= 0 || size.X > 24000000/size.Y {
		return nil, fmt.Errorf("invalid SVG raster size")
	}
	pix, ok := okage.NewPixmap(uint32(size.X), uint32(size.Y))
	if !ok {
		return nil, fmt.Errorf("invalid SVG pixmap")
	}
	mut := pix.AsMut()
	svg.Render(v.tree, okage.TransformFromScale(float32(size.X)/float32(v.size.X), float32(size.Y)/float32(v.size.Y)), &mut)
	return pix.AsRGBA(), nil
}

// SVGFence renders an svg code fence through the same isolated loader as
// Markdown SVG images. Register it explicitly to opt in to diagram rendering.
type SVGFence struct{}

func (SVGFence) Name() string        { return "svg" }
func (SVGFence) Languages() []string { return []string{"svg"} }
func (SVGFence) Render(c *RenderContext, src string) (*Block, error) {
	if len(src) > imageLimit {
		return nil, fmt.Errorf("SVG exceeds 16 MiB")
	}
	im, err := decodeSVG([]byte(src))
	if err != nil {
		return nil, err
	}
	size := im.Bounds().Size()
	b := c.NewBlock(float64(size.X), float64(size.Y))
	b.DrawImage(ImageOp{Source: im, Width: b.Width, Height: b.Height})
	return b, nil
}
