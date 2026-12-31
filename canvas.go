package gmd

import (
	"fmt"
	"image"

	"golang.org/x/image/font/sfnt"
)

// Both backends use the same synthetic font transforms.
//
// 两个后端用相同的变换模拟粗体和斜体。
const (
	italicShear = -.18
	boldOffset  = .035
)

// Canvas receives positioned primitives in paint order, including the page
// background. Coordinates are pixels from the upper left. Colors are #RRGGBB.
// Fonts and image data belong to the document and must be treated as read-only.
//
// 画布按绘制顺序接收已定位的图元，包括页面背景。坐标以左上角为原点，单位为像素，颜色格式为 #RRGGBB。
// 字体和图片数据归文档所有，画布只能读取。
type Canvas interface {
	DrawRect(Rect) error
	DrawText(TextRun) error
	DrawImage(ImageOp) error
}

// Rect is a filled rectangle with an optional corner radius.
//
// 填充矩形，可指定圆角半径。
type Rect struct {
	X, Y, Width, Height, Radius float64
	Color                       string
}

// TextRun contains a single font and style. Y is the baseline, not the top.
// Size is in pixels. Advances include kerning, without hinting.
//
// 同一字体和样式的文本片段。Y 表示基线而非顶边，字号以像素为单位。
// 文字前进宽度计入字偶间距，不做字形微调。
type TextRun struct {
	X, Y, Size   float64
	Text, Color  string
	Font         *sfnt.Font
	Bold, Italic bool
}

// ImageOp places the entire source image into the given destination rectangle.
//
// 将完整的源图像绘制到指定的目标矩形中。
type ImageOp struct {
	X, Y, Width, Height float64
	Source              image.Image
}

// Draw replays the document on a canvas of d.Size(), stopping at the first error.
//
// 在尺寸为 d.Size() 的画布上重放文档，遇到第一个错误即停止。
func (d *Document) Draw(c Canvas) error {
	if c == nil {
		return fmt.Errorf("gmd: nil canvas")
	}
	if raster, ok := c.(*RasterCanvas); ok && d.imageScaler != nil {
		previous := raster.scaler
		raster.scaler = d.imageScaler
		defer func() { raster.scaler = previous }()
	}
	for i := range d.ops {
		if err := d.drawOp(c, &d.ops[i]); err != nil {
			return err
		}
	}
	return nil
}

func (d *Document) drawOp(c Canvas, o *operation) error {
	switch {
	case o.path != nil:
		return o.paintPath(c, image.Rectangle{Max: d.Size()})
	case o.points != nil:
		return paintPolygon(c, o.points, o.ink, image.Rectangle{Max: d.Size()})
	case o.img != nil:
		return c.DrawImage(ImageOp{o.x, o.y, o.w, o.h, o.img})
	case o.text != "":
		return c.DrawText(TextRun{o.x, o.y, o.face.size, o.text, o.ink, o.face.f, o.bold, o.italic})
	default:
		return c.DrawRect(Rect{o.x, o.y, o.w, o.h, o.radius, o.ink})
	}
}
