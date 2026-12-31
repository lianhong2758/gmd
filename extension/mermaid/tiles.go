package mermaid

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type tile struct {
	label    string
	weight   float64
	children []*tile
	indent   int
}
type tiles struct {
	title  string
	packet bool
	root   tile
}

func parseTiles(lines []sourceLine, title string) (*tiles, error) {
	d := &tiles{title: title, packet: strings.HasPrefix(lines[0].text, "packet")}
	stack := []*tile{&d.root}
	d.root.indent = -1
	if len(lines) > 257 {
		return nil, lines[0].errorf("too many entries")
	}
	for _, ln := range lines[1:] {
		if strings.HasPrefix(ln.text, "title ") {
			d.title = chartLabel(ln.text[6:])
			continue
		}
		a, v, ok := cutOutside(ln.text, ":")
		a = strings.TrimSpace(a)
		item := &tile{label: chartLabel(a), indent: ln.indent}
		if d.packet {
			start := int(d.root.weight)
			item.label = chartLabel(v)
			var length int
			var err error
			if strings.HasPrefix(a, "+") {
				length, err = strconv.Atoi(a[1:])
			} else {
				first, last, span := strings.Cut(a, "-")
				lo, e := strconv.Atoi(first)
				if e != nil || lo != start {
					return nil, ln.errorf("expected bit %d", start)
				}
				end := lo
				if span {
					end, err = strconv.Atoi(last)
				}
				length = end - lo + 1
			}
			if !ok || item.label == "" || err != nil || length < 1 || length > 4096-start {
				return nil, ln.errorf("invalid packet field")
			}
			item.weight = float64(length)
		} else {
			for stack[len(stack)-1].indent >= ln.indent {
				if stack[len(stack)-1].weight == 0 {
					return nil, ln.errorf("empty treemap group")
				}
				stack = stack[:len(stack)-1]
			}
			if len(stack) > 12 || item.label == "" {
				return nil, ln.errorf("invalid tree depth or label")
			}
			if ok {
				n, err := xyNumber(v)
				if err != nil || n <= 0 {
					return nil, ln.errorf("expected positive leaf weight")
				}
				item.weight = n
			}
		}
		parent := stack[len(stack)-1]
		if !d.packet && len(parent.children) > 0 && parent.children[0].indent != item.indent {
			return nil, ln.errorf("inconsistent indentation")
		}
		parent.children = append(parent.children, item)
		if item.weight == 0 {
			stack = append(stack, item)
		} else {
			for _, t := range stack {
				t.weight += item.weight
			}
		}
	}
	if d.root.weight == 0 || stack[len(stack)-1].weight == 0 {
		return nil, lines[0].errorf("empty chart")
	}
	return d, nil
}

func (d *tiles) draw(c *gmd.RenderContext, _ Options) (*gmd.Block, error) {
	z := c.Theme.BaseFontSize * .82
	tw, _ := c.MeasureText(d.title, 1.25*z)
	w := max(c.Width, tw+20, 420.)
	top := z * .4
	if d.title != "" {
		top += z * 2.2
	}
	h := max(300., w*.52)
	if d.packet {
		w = max(w, z*64)
		h = float64((int(d.root.weight)+31)/32) * z * 4.25
	}
	if w > 5000 || z*c.Width/w < 3 || h > 30000 {
		return nil, fmt.Errorf("chart too large")
	}
	b := c.NewBlock(w, h+top)
	draw.Centered(b, c, d.title, w/2, 1.2*z, 1.25*z, c.Theme.Text)
	if d.packet {
		bit := 0
		for i, item := range d.root.children {
			for remain := int(item.weight); remain > 0; {
				count := min(remain, 32-bit%32)
				x, y := w*float64(bit%32)/32, top+float64(bit/32)*z*4.25
				width := w * float64(count) / 32
				col := draw.PieColor(i)
				for _, k := range []int{0, count - 1} {
					draw.Centered(b, c, strconv.Itoa(bit+k), x+(float64(k)+.5)*w/32, y+.6*z, z*.72, c.Theme.MutedText)
					if count == 1 {
						break
					}
				}
				b.DrawRect(gmd.Rect{X: x + 1, Y: y + 1.25*z, Width: width - 2, Height: 2.65 * z, Color: col, Radius: 3})
				lw, _ := c.MeasureText(item.label, z)
				draw.Centered(b, c, item.label, x+width/2, y+2.55*z, z*min(1., (width-5)/max(lw, 1)), "#ffffff")
				bit += count
				remain -= count
			}
		}
		return b, nil
	}
	var paint func(*tile, float64, float64, float64, float64, int) error
	paint = func(parent *tile, x, y, width, height float64, depth int) error {
		horizontal := width >= height
		for i, node := range parent.children {
			wi, hi := width, height
			if horizontal {
				wi *= node.weight / parent.weight
			} else {
				hi *= node.weight / parent.weight
			}
			if wi < 5 || hi < 5 {
				return fmt.Errorf("treemap cell too small for %q", node.label)
			}
			col := draw.PieColor(i + depth)
			b.DrawRect(gmd.Rect{X: x + 1, Y: y + 1, Width: wi - 2, Height: hi - 2, Radius: 4, Color: col})
			if len(node.children) > 0 {
				lw, _ := c.MeasureText(node.label, z)
				draw.Centered(b, c, node.label, x+wi/2, y+z, z*min(1., (wi-4)/max(1., lw)), "#ffffff")
				if err := paint(node, x+3, y+2*z, wi-6, hi-2*z-3, depth+1); err != nil {
					return err
				}
			} else {
				str := node.label + "\n" + numberLabel(node.weight)
				lw, lh := draw.MeasureLines(c, str, z)
				draw.Centered(b, c, str, x+wi/2, y+hi/2, z*min(1., (wi-4)/max(lw, 1), (hi-4)/lh), "#ffffff")
			}
			if horizontal {
				x += wi
			} else {
				y += hi
			}
		}
		return nil
	}
	return b, paint(&d.root, 0, top, w, h, 0)
}
