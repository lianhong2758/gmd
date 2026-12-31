package echarts

import (
	"cmp"
	"fmt"
	"github.com/lianhong2758/gmd"
	"math"
	"slices"
)

type scale struct {
	axis
	lo, hi, step float64
	n            int
	gap          bool
}

func (a *scale) include(v float64) { a.lo = min(a.lo, v); a.hi = max(a.hi, v) }

func (a *scale) finish() error {
	if a.Type == "category" {
		a.lo, a.hi = 0, float64(a.n-1)
		if a.gap || a.n == 1 {
			a.lo -= .5
			a.hi += .5
		}
		return nil
	}
	if a.Type != "" && a.Type != "value" {
		return fmt.Errorf("unsupported axis %q", a.Type)
	}
	if a.Min != nil {
		a.lo = *a.Min
	}
	if a.Max != nil {
		a.hi = *a.Max
	}
	if a.lo == a.hi && a.Max != nil && a.Min == nil {
		a.lo--
	}
	if a.lo == a.hi && a.Max == nil {
		a.hi++
	}
	if a.lo >= a.hi || a.SplitNumber < 0 || a.SplitNumber > 100 {
		return fmt.Errorf("invalid value axis range or splitNumber")
	}
	k := cmp.Or(a.SplitNumber, 5)
	a.step = (a.hi - a.lo) / float64(k)
	if a.Min == nil && a.Max == nil {
		base := math.Pow(10, math.Floor(math.Log10(a.step)))
		for _, m := range []float64{1, 2, 2.5, 5, 10} {
			if base*m >= a.step {
				a.step = base * m
				break
			}
		}
		a.lo = math.Floor(a.lo/a.step) * a.step
		a.hi = math.Ceil(a.hi/a.step) * a.step
	}
	if !(a.step > 0 && a.hi-a.lo < math.MaxFloat64) {
		return fmt.Errorf("invalid axis scale")
	}
	return nil
}

func (a scale) pos(v float64) float64 {
	p := (max(a.lo, min(v, a.hi)) - a.lo) / (a.hi - a.lo)
	if a.Inverse {
		return 1 - p
	}
	return p
}

func (a scale) name(i int) string {
	if i < len(a.Data) {
		return fmt.Sprint(a.Data[i])
	}
	return fmt.Sprint(i)
}

type plot struct {
	*chart
	x, y, w, h float64
	horizontal bool
	cat, val   scale
}

func (p plot) point(a, b float64) gmd.Point {
	x, y := p.cat.pos(a), p.val.pos(b)
	if p.horizontal {
		x, y = y, x
	}
	return gmd.Point{X: p.x + x*p.w, Y: p.y + (1-y)*p.h}
}

func (p plot) ticks(a scale, vertical bool) {
	if !shown(a.Show, true) {
		return
	}
	category := a.Type == "category"
	size := cmpSize(a.AxisLabel.FontSize, 13)
	x, y := p.x, p.y+p.h
	sign := -1.
	if vertical && a.Position == "right" {
		x += p.w
		sign = 1
	}
	if !vertical && a.Position == "top" {
		y -= p.h
		sign = 1
	}
	if shown(a.AxisLine.Show, category) {
		color := cmp.Or(a.AxisLine.LineStyle.Color, p.muted)
		if vertical {
			p.line(x, p.y, x, p.y+p.h, cmpSize(a.AxisLine.LineStyle.Width, 1), color)
		} else {
			p.line(p.x, y, p.x+p.w, y, cmpSize(a.AxisLine.LineStyle.Width, 1), color)
		}
	}
	n := a.n
	if !category {
		n = int(math.Round((a.hi-a.lo)/a.step)) + 1
	}
	last := -math.MaxFloat64
	for i := 0; i < n; i++ {
		v := float64(i)
		label := a.name(i)
		if !category {
			v = a.lo + v*a.step
			if math.Abs(v) < a.step*1e-9 {
				v = 0
			}
			label = number(v)
		}
		label = a.AxisLabel.format("", "", label, "")
		u, z := x, y
		if vertical {
			z = p.y + p.h*(1-a.pos(v))
		} else {
			u = p.x + p.w*a.pos(v)
		}
		if shown(a.SplitLine.Show, !category) {
			st := a.SplitLine.LineStyle
			if vertical {
				p.line(p.x, z, p.x+p.w, z, cmpSize(st.Width, 1), cmp.Or(st.Color, p.rule))
			} else {
				p.line(u, p.y, u, p.y+p.h, cmpSize(st.Width, 1), cmp.Or(st.Color, p.rule))
			}
		}
		if shown(a.AxisTick.Show, false) {
			st := a.AxisTick.LineStyle
			color := cmp.Or(st.Color, p.muted)
			if vertical {
				p.line(u, z, u+sign*4, z, cmpSize(st.Width, 1), color)
			} else {
				p.line(u, z, u, z-sign*4, cmpSize(st.Width, 1), color)
			}
		}
		if !shown(a.AxisLabel.Show, true) {
			continue
		}
		color := cmp.Or(a.AxisLabel.Color, p.muted)
		w, _ := p.ctx.MeasureText(label, size)
		if vertical {
			if math.Abs(z-last) < size+3 {
				continue
			}
			p.text(u+sign*9, z, label, size, color, (1-sign)/2)
			last = z
		} else {
			if math.Abs(u-last) < w/2+5 {
				continue
			}
			p.text(u, z-sign*(size+4), label, size, color, .5)
			last = u + w/2
			if a.Inverse {
				last = u - w/2
			}
		}
	}
	if vertical {
		p.text(x, p.y-16, a.Name, 14, p.fg, .5)
	} else {
		p.text(x+p.w/2, y-sign*38, a.Name, 14, p.fg, .5)
	}
}

type sample struct {
	a, base, v float64
	missing    bool
}

// Normalize horizontal charts so the first coordinate always runs along categories.
func (c *chart) cartesian(index int, ids []int, top float64) error {
	s := c.Series[ids[0]]
	x, y := c.XAxis[s.XAxisIndex], c.YAxis[s.YAxisIndex]
	if x.Type == "" && len(x.Data) > 0 {
		x.Type = "category"
	}
	if y.Type == "" && len(y.Data) > 0 {
		y.Type = "category"
	}
	if s.Type == "heatmap" {
		if len(ids) != 1 {
			return fmt.Errorf("heatmap requires a separate grid")
		}
		return c.heatmap(index, s, x, y, top)
	}
	horizontal := y.Type == "category"
	if horizontal {
		x, y = y, x
	}
	if y.Type == "category" {
		return fmt.Errorf("two category axes unsupported")
	}
	if len(x.Data) > 20000 {
		return fmt.Errorf("too many categories")
	}
	p := plot{chart: c, horizontal: horizontal, cat: scale{axis: x, n: len(x.Data)}, val: scale{axis: y}}
	// Share the category coordinates, keeping independent ranges for a second Y axis.
	secondary := -1
	var right scale
	data := make([][]sample, len(ids))
	// Positive and negative stacks grow independently from zero.
	type stackKey struct {
		kind, name string
		axis       int
		negative   bool
		at         float64
	}
	sums := map[stackKey]float64{}
	var slots []string
	var bw, bmax, gap, cgap length
	for j, id := range ids {
		r := c.Series[id]
		if r.XAxisIndex != s.XAxisIndex {
			return fmt.Errorf("multiple X axes unsupported")
		}
		values := &p.val
		if r.YAxisIndex != s.YAxisIndex {
			if horizontal || secondary >= 0 && secondary != r.YAxisIndex {
				return fmt.Errorf("expected up to two value Y axes")
			}
			if secondary < 0 {
				secondary = r.YAxisIndex
				right.axis = c.YAxis[secondary]
				if right.Type != "" && right.Type != "value" || len(right.Data) > 0 {
					return fmt.Errorf("second Y axis must be numeric")
				}
				if right.Position == "" {
					right.Position = "right"
					if p.val.Position == "right" {
						right.Position = "left"
					}
				}
				if right.SplitLine.Show == nil {
					right.SplitLine.Show = new(bool)
				}
			}
			values = &right
		}
		if r.Type == "heatmap" {
			return fmt.Errorf("heatmap requires a separate grid")
		}
		if r.Type == "bar" {
			if x.Type != "category" || !shown(x.BoundaryGap, true) {
				return fmt.Errorf("bar requires category axis with boundaryGap")
			}
			key := barKey(id, r)
			if !slices.Contains(slots, key) {
				slots = append(slots, key)
			}
			if r.BarWidth.set {
				bw = r.BarWidth
			}
			if r.BarMaxWidth.set {
				bmax = r.BarMaxWidth
			}
			if r.BarGap.set {
				gap = r.BarGap
			}
			if r.BarCategoryGap.set {
				cgap = r.BarCategoryGap
			}
		}
		p.cat.n = max(p.cat.n, len(r.Data))
		for i, d := range r.Data {
			a, v := float64(i), d.Value
			if pair, ok := v.([]any); ok {
				if len(pair) != 2 {
					return fmt.Errorf("expected [x,y]")
				}
				if horizontal {
					pair = []any{pair[1], pair[0]}
				}
				var valid bool
				a, valid = pair[0].(float64)
				if !valid {
					return fmt.Errorf("expected numeric coordinate")
				}
				v = pair[1]
			} else if x.Type != "category" {
				return fmt.Errorf("value axes require [x,y]")
			}
			if x.Type == "category" && (a < 0 || a >= float64(p.cat.n) || math.Trunc(a) != a) {
				return fmt.Errorf("category index outside axis")
			}
			if v == nil || v == "-" {
				data[j] = append(data[j], sample{missing: true})
				continue
			}
			f, ok := v.(float64)
			if !ok {
				return fmt.Errorf("series[%d].data[%d]: expected number", id, i)
			}
			base := 0.
			if r.Stack != "" {
				key := stackKey{r.Type, r.Stack, r.YAxisIndex, f < 0, a}
				base = sums[key]
				sums[key] += f
			}
			p.cat.include(a)
			values.include(base + f)
			data[j] = append(data[j], sample{a, base, base + f, false})
		}
	}
	if x.Type == "category" && len(x.Data) > 0 && p.cat.n > len(x.Data) {
		return fmt.Errorf("more data than categories")
	}
	p.cat.gap = shown(x.BoundaryGap, true)
	if err := p.cat.finish(); err != nil {
		return err
	}
	if err := p.val.finish(); err != nil {
		return err
	}
	if err := p.layout(index, top); err != nil {
		return err
	}
	if secondary >= 0 {
		if err := right.finish(); err != nil {
			return err
		}
		p.ticks(right, true)
	}
	p.ticks(p.val, !horizontal)
	p.ticks(p.cat, horizontal)
	band := p.w
	if horizontal {
		band = p.h
	}
	band /= p.cat.hi - p.cat.lo
	n := float64(max(1, len(slots)))
	ratio := gap.of(1, .2)
	width := min(bmax.of(band, band), bw.of(band, (band-cgap.of(band, .28*band))/(n+(n-1)*ratio)))
	if !(width > 0 && ratio >= -1) {
		return fmt.Errorf("invalid bar spacing")
	}
	for _, kind := range []string{"bar", "line", "scatter"} {
		for j, id := range ids {
			r := c.Series[id]
			if r.Type != kind {
				continue
			}
			slot := slices.Index(slots, barKey(id, r))
			offset := (float64(slot) - (n-1)/2) * width * (1 + ratio)
			target := p
			if r.YAxisIndex == secondary {
				target.val = right
			}
			target.drawSeries(id, r, data[j], width, offset)
		}
	}
	return nil
}

func barKey(id int, s series) string {
	if s.Stack != "" {
		return "stack:" + s.Stack
	}
	return fmt.Sprint(id)
}

func (p *plot) layout(index int, top float64) error {
	c, x := p.chart, p.cat.axis
	g := c.Grid[index]
	row := (c.Height - top) / float64(len(c.Grid))
	left := 64.
	if p.horizontal && shown(x.Show, true) && shown(x.AxisLabel.Show, true) {
		for _, v := range x.Data {
			w, _ := c.ctx.MeasureText(fmt.Sprint(v), cmpSize(x.AxisLabel.FontSize, 13))
			left = max(left, w+20)
		}
	}
	p.x = g.Left.of(c.Width, left)
	p.y = g.Top.of(c.Height, top+float64(index)*row+30)
	p.w = g.Width.of(c.Width, c.Width-p.x-g.Right.of(c.Width, 50))
	p.h = g.Height.of(c.Height, c.Height-p.y-g.Bottom.of(c.Height, 55+row*float64(len(c.Grid)-index-1)))
	if g.ContainLabel {
		p.x += left
		p.w -= left
		p.h -= 32
	}
	if p.w <= 0 || p.h <= 0 {
		return fmt.Errorf("insufficient grid space")
	}
	return nil
}
