package gmd

import (
	"image"

	"github.com/caelyreth/untie/geometry"
)

type operation struct {
	path               *geometry.Path
	points             []Point
	x, y, w, h, radius float64
	ink, text          string
	face               faceKey
	bold, italic       bool
	img                image.Image
}

type box struct {
	w, h, base float64
	drawing
}

type drawing struct {
	ops         []operation
	groups      []placement
	descendants int
	zoom        float64 // zero value represents 1 / 零值表示 1
}

// A placed subtree is immutable. at preserves interleaving with the parent's
// own rectangles (e.g. table backgrounds, fraction bars and borders).
//
// 放置后的子树不可变。at 记录子树在父级绘制序列中的插入位置，保证表格底色、分数线和边框的绘制顺序。
type placement struct {
	at    int
	x, y  float64
	child drawing
}

func (b *box) place(child box, x, y float64) { b.drawing.place(child.drawing, x, y) }

func (b *drawing) place(child drawing, x, y float64) {
	n := len(child.ops) + child.descendants
	if n == 0 {
		return
	}
	b.groups = append(b.groups, placement{len(b.ops), x, y, child})
	b.descendants += n
}

func (b *drawing) rect(x, y, w, h, r float64, c string) {
	if w > 0 && h > 0 {
		b.ops = append(b.ops, operation{x: x, y: y, w: w, h: h, radius: min(r, w/2, h/2), ink: c})
	}
}

func (b *box) scale(k float64) {
	b.w *= k
	b.h *= k
	b.base *= k
	b.drawing.scale(k)
}

func (b *drawing) scale(k float64) {
	if b.zoom == 0 {
		b.zoom = 1
	}
	b.zoom *= k
}

// Resolve offsets and scales just once, into an exactly sized display list.
//
// 只在展开时计算一次偏移和缩放，按实际指令数预分配空间。
func (b *drawing) flatten(dst []operation, x, y, k float64) []operation {
	if b.zoom != 0 {
		k *= b.zoom
	}
	next := 0
	for i := 0; i <= len(b.ops); i++ {
		for next < len(b.groups) && b.groups[next].at == i {
			g := &b.groups[next]
			dst = g.child.flatten(dst, x+k*g.x, y+k*g.y, k)
			next++
		}
		if i == len(b.ops) {
			break
		}
		o := b.ops[i]
		if o.points != nil {
			pts := make([]Point, len(o.points))
			for i, p := range o.points {
				pts[i] = Point{x + k*p.X, y + k*p.Y}
			}
			o.points = pts
		}
		o.x = x + k*o.x
		o.y = y + k*o.y
		o.w *= k
		o.h *= k
		o.radius *= k
		o.face.size *= k
		dst = append(dst, o)
	}
	return dst
}
