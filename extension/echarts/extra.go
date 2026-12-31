package echarts

import (
	"cmp"
	"fmt"
	"math"

	"github.com/lianhong2758/gmd"
)

func (c *chart) polar(center []length, radius length, top float64) (func(float64, float64) gmd.Point, float64, error) {
	x, y := c.Width/2, (c.Height+top)/2
	if len(center) == 2 {
		x = center[0].of(c.Width, x)
		y = center[1].of(c.Height, y)
	} else if len(center) > 0 {
		return nil, 0, fmt.Errorf("expected [x,y] center")
	}
	r := radius.of(min(c.Height, c.Width)/2, (c.Height-top)*.37)
	if r <= 0 {
		return nil, 0, fmt.Errorf("invalid radius")
	}
	return func(angle, dist float64) gmd.Point {
		return gmd.Point{X: x + math.Cos(angle)*dist, Y: y - math.Sin(angle)*dist}
	}, r, nil
}

func (c *chart) radarPlot(s series, top float64, frame bool) error {
	a := c.Radar
	n := len(a.Indicator)
	if n < 3 || n > 64 || a.Shape != "" && a.Shape != "polygon" {
		return fmt.Errorf("expected polygon radar with 3–64 indicators")
	}
	at, r, e := c.polar(a.Center, a.Radius, top)
	if e != nil {
		return e
	}
	angle := func(i int) float64 { return math.Pi/2 + float64(i)*2*math.Pi/float64(n) }
	for i, k := range a.Indicator {
		if k.Max <= k.Min {
			return fmt.Errorf("indicator[%d] requires max > min", i)
		}
		if !frame {
			continue
		}
		for j := 1; j <= 5; j++ {
			d := r * float64(j) / 5
			c.DrawLine(at(angle(i), d), at(angle(i+1), d), 1, c.rule)
		}
		c.DrawLine(at(0, 0), at(angle(i), r), 1, c.rule)
		pos := at(angle(i), r+22)
		c.text(pos.X, pos.Y, k.Name, 14, c.fg, .5)
	}
	for j, d := range s.Data {
		values, ok := d.Value.([]any)
		if !ok || len(values) != n {
			return fmt.Errorf("expected %d radar values", n)
		}
		pts := make([]gmd.Point, n)
		for i, k := range a.Indicator {
			v, ok := values[i].(float64)
			if !ok {
				return fmt.Errorf("expected numeric radar data")
			}
			pts[i] = at(angle(i), r*min(1, max(0, (v-k.Min)/(k.Max-k.Min))))
		}
		ink := cmp.Or(d.ItemStyle.Color, s.ItemStyle.Color, c.ink(j))
		if st := cmp.Or(d.AreaStyle, s.AreaStyle); st != nil {
			c.DrawPolygon(pts, blend(cmp.Or(st.Color, ink), c.bg, st.Opacity, .22))
		}
		for i, v := range pts {
			c.DrawLine(v, pts[(i+1)%n], cmpSize(s.LineStyle.Width, 2), cmp.Or(s.LineStyle.Color, ink))
		}
	}
	return nil
}

func (c *chart) gauge(s series, top float64, id int) error {
	if len(s.Data) != 1 || len(s.Radius) > 1 {
		return fmt.Errorf("gauge expects one value and one radius")
	}
	var radius length
	if len(s.Radius) == 1 {
		radius = s.Radius[0]
	}
	at, r, e := c.polar(s.Center, radius, top)
	if e != nil {
		return e
	}
	lo, hi, start, end := 0., 100., 225., -45.
	if s.Min != nil {
		lo = *s.Min
	}
	if s.Max != nil {
		hi = *s.Max
	}
	if s.StartAngle != nil {
		start = *s.StartAngle
	}
	if s.EndAngle != nil {
		end = *s.EndAngle
	}
	d := s.Data[0]
	v, ok := d.Value.(float64)
	n := cmp.Or(s.SplitNumber, 10)
	if !ok || hi <= lo || n < 1 || n > 50 {
		return fmt.Errorf("invalid gauge range, splitNumber or value")
	}
	angle := func(t float64) float64 { return (start + (end-start)*t) * math.Pi / 180 }
	ratio := min(1, max(0, (v-lo)/(hi-lo)))
	ink := cmp.Or(d.ItemStyle.Color, s.ItemStyle.Color, c.ink(id))
	for i := 0; i < 180; i++ {
		k := c.rule
		if float64(i)/180 < ratio {
			k = ink
		}
		c.DrawLine(at(angle(float64(i)/180), r), at(angle(float64(i+1)/180), r), 12, k)
	}
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		p := at(angle(t), r-23)
		c.text(p.X, p.Y, number(lo+t*(hi-lo)), 12, c.muted, .5)
	}
	center := at(0, 0)
	c.DrawLine(center, at(angle(ratio), r*.65), 5, ink)
	c.DrawEllipse(gmd.Rect{X: center.X - 7, Y: center.Y - 7, Width: 14, Height: 14, Color: ink})
	c.text(center.X, center.Y+r*.32, d.Name, 14, c.fg, .5)
	if shown(s.Detail.Show, true) {
		c.text(center.X, center.Y+r*.57, s.Detail.format(s.Name, d.Name, number(v), ""), cmpSize(s.Detail.FontSize, 24), cmp.Or(s.Detail.Color, ink), .5)
	}
	return nil
}

func (c *chart) heatmap(index int, s series, x, y axis, top float64) error {
	m := c.VisualMap
	if m == nil || m.Max <= m.Min || m.Type != "" && m.Type != "continuous" {
		return fmt.Errorf("heatmap requires continuous visualMap and max > min")
	}
	colors := m.InRange.Color
	if len(colors) == 0 {
		colors = []string{"#e6f3ff", "#2165bb"}
	}
	if len(colors) < 2 {
		return fmt.Errorf("expected two or more visualMap colors")
	}
	p := plot{chart: c, cat: scale{axis: x, n: len(x.Data), gap: true}, val: scale{axis: y, n: len(y.Data), gap: true}}
	for _, a := range []*scale{&p.cat, &p.val} {
		if a.Type != "category" || a.n < 1 || a.n > 20000 {
			return fmt.Errorf("heatmap needs two category axes with data")
		}
		if e := a.finish(); e != nil {
			return e
		}
	}
	if e := p.layout(index, top); e != nil {
		return e
	}
	if shown(m.Show, true) {
		p.w -= 56
		if p.w <= 0 {
			return fmt.Errorf("insufficient visualMap space")
		}
		x := p.x + p.w + 18
		for j := 0; j < 100; j++ {
			t := float64(j) * float64(len(colors)-1) / 99
			i := min(int(t), len(colors)-2)
			c.rect(x, p.y+p.h*float64(99-j)/100, 10, p.h/100+.5, 0, blend(colors[i+1], colors[i], nil, t-float64(i)))
		}
		c.text(x+16, p.y, number(m.Max), 12, c.fg, 0)
		c.text(x+16, p.y+p.h, number(m.Min), 12, c.fg, 0)
	}
	w, h := p.w/float64(p.cat.n), p.h/float64(p.val.n)
	for _, d := range s.Data {
		a, ok := d.Value.([]any)
		if !ok || len(a) != 3 {
			return fmt.Errorf("expected [x,y,value]")
		}
		u, okX := a[0].(float64)
		v, okY := a[1].(float64)
		f, okF := a[2].(float64)
		if !okX || !okY || !okF || u < 0 || v < 0 || u >= float64(p.cat.n) || v >= float64(p.val.n) || math.Trunc(u) != u || math.Trunc(v) != v {
			return fmt.Errorf("invalid heatmap cell")
		}
		pos := p.point(u, v)
		t := max(0, min(1, (f-m.Min)/(m.Max-m.Min))) * float64(len(colors)-1)
		if math.IsNaN(t) {
			return fmt.Errorf("invalid visualMap range")
		}
		i := min(int(t), len(colors)-2)
		ink := blend(colors[i+1], colors[i], nil, t-float64(i))
		p.rect(pos.X-w/2, pos.Y-h/2, w, h, 0, cmp.Or(d.ItemStyle.Color, ink))
		l := s.annotation(d)
		if shown(l.Show, false) {
			c.text(pos.X, pos.Y, l.format(s.Name, d.Name, number(f), ""), l.FontSize, cmp.Or(l.Color, c.fg), .5)
		}
	}
	p.ticks(p.cat, false)
	p.ticks(p.val, true)
	return nil
}
