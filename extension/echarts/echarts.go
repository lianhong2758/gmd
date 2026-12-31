// Package echarts renders a static subset of Apache ECharts JSON options.
package echarts

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/lianhong2758/gmd"
)

type renderer struct{}

// New registers the echarts Markdown fence on a gmd renderer.
func New() gmd.FenceExtension { return renderer{} }

func (renderer) Name() string { return "echarts" }

func (renderer) Languages() []string { return []string{"echarts"} }

type chart struct {
	*gmd.Block
	ctx *gmd.RenderContext
	option
	fg, muted, rule, bg string
}

func (c *chart) text(x, y float64, s string, size float64, color string, align float64) {
	if s == "" {
		return
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		w, h := c.ctx.MeasureText(line, size)
		c.DrawText(x-w*align, y-h/2+(float64(i)-float64(len(lines)-1)/2)*size*1.3, line, size, color)
	}
}

func (c *chart) rect(x, y, w, h, r float64, color string) {
	if w > 0 && h > 0 {
		c.DrawRect(gmd.Rect{X: x, Y: y, Width: w, Height: h, Radius: min(r, w/2, h/2), Color: color})
	}
}

func (c *chart) line(x, y, u, v, width float64, color string) {
	c.DrawLine(gmd.Point{X: x, Y: y}, gmd.Point{X: u, Y: v}, width, color)
}

func (c *chart) ink(i int) string { return c.Color[i%len(c.Color)] }

func (c *chart) left(v any, w, def float64) (float64, error) {
	switch v {
	case nil:
		return def, nil
	case "center":
		return (c.Width - w) / 2, nil
	case "left":
		return 10, nil
	case "right":
		return c.Width - w - 10, nil
	}
	var l length
	b, _ := json.Marshal(v)
	if err := l.UnmarshalJSON(b); err != nil {
		return 0, err
	}
	return l.of(c.Width, def), nil
}

func (c *chart) header() (float64, error) {
	t := c.Title
	y := 12.
	var titleLeft, titleRight float64 = c.Width, 0
	if shown(t.Show, true) {
		y = t.Top.of(c.Height, y)
		for i, s := range []string{t.Text, t.Subtext} {
			if s == "" {
				continue
			}
			st := []style{t.TextStyle, t.SubtextStyle}[i]
			size := cmpSize(st.FontSize, []float64{20, 14}[i])
			w, _ := c.ctx.MeasureText(s, size)
			x, e := c.left(t.Left, w, 12)
			if e != nil {
				return 0, e
			}
			titleLeft = min(titleLeft, x)
			titleRight = max(titleRight, x+w)
			c.text(x, y+size*.7, s, size, cmp.Or(st.Color, []string{c.fg, c.muted}[i]), 0)
			y += size * 1.5
		}
	}
	l := c.Legend
	if l == nil || !shown(l.Show, true) {
		return y, nil
	}
	colors := map[string]string{}
	var names []string
	add := func(s, k string) {
		if s != "" && colors[s] == "" {
			names = append(names, s)
			colors[s] = k
		}
	}
	for i, s := range c.Series {
		if s.Type == "pie" || s.Type == "radar" {
			for j, v := range s.Data {
				add(v.Name, cmp.Or(v.ItemStyle.Color, c.ink(j)))
			}
		} else {
			add(s.Name, cmp.Or(s.ItemStyle.Color, s.LineStyle.Color, c.ink(i)))
		}
	}
	if l.Data != nil {
		names = l.Data
	}
	size := cmpSize(l.TextStyle.FontSize, 14)
	top := l.Top.of(c.Height, y+2)
	for len(names) > 0 {
		total := 0.
		var widths []float64
		for _, name := range names {
			w, _ := c.ctx.MeasureText(name, size)
			if total > 0 && total+w+40 > c.Width {
				break
			}
			widths = append(widths, w+40)
			total += w + 40
		}
		x, e := c.left(l.Left, total, (c.Width-total)/2)
		if e != nil {
			return 0, e
		}
		if x < titleRight+8 && x+total > titleLeft-8 && top+size > t.Top.of(c.Height, 12) {
			top = max(top, y+2)
		}
		for i, w := range widths {
			name := names[i]
			c.rect(x, top+size/2-5, 16, 10, 3, cmp.Or(colors[name], c.muted))
			c.text(x+22, top+size/2, name, size, cmp.Or(l.TextStyle.Color, c.fg), 0)
			x += w
		}
		names = names[len(widths):]
		top += size + 10
	}
	return max(y, top), nil
}

func cmpSize(n, def float64) float64 {
	if n > 0 {
		return n
	}
	return def
}

func (renderer) Render(ctx *gmd.RenderContext, src string) (*gmd.Block, error) {
	var o option
	if len(src) > 4<<20 {
		return nil, fmt.Errorf("echarts: option exceeds 4 MiB")
	}
	if !json.Valid([]byte(src)) {
		return nil, fmt.Errorf("echarts: expected JSON option")
	}
	if err := decode([]byte(src), &o); err != nil {
		return nil, fmt.Errorf("echarts: %w", err)
	}
	if len(o.Series) == 0 || len(o.Series) > 128 || len(o.Grid) > 64 {
		return nil, fmt.Errorf("echarts: expected 1–128 series and at most 64 grids")
	}
	if len(o.Color) == 0 {
		o.Color = []string{"#5470c6", "#18a38d", "#ee9e42", "#e36372", "#759fda", "#9972cd", "#87bc53"}
	}
	if len(o.Grid) == 0 {
		o.Grid = []grid{{}}
	}
	if len(o.XAxis) == 0 {
		o.XAxis = []axis{{}}
	}
	if len(o.YAxis) == 0 {
		o.YAxis = []axis{{}}
	}
	groups := make([][]int, len(o.Grid))
	count := 0
	for i, s := range o.Series {
		if s.Symbol != "" && s.Symbol != "circle" && s.Symbol != "rect" && s.Symbol != "none" && s.Symbol != "diamond" {
			return nil, fmt.Errorf("series[%d]: unsupported symbol %q", i, s.Symbol)
		}
		if s.Type != "bar" && s.Type != "line" && s.Stack != "" {
			return nil, fmt.Errorf("series[%d]: unsupported stack", i)
		}
		if s.Type == "pie" && len(s.Data) > 1024 {
			return nil, fmt.Errorf("too many pie sectors")
		}
		switch s.Label.Position {
		case "", "top", "bottom", "left", "right", "inside", "outside", "outer", "inner", "center":
		default:
			return nil, fmt.Errorf("series[%d]: unsupported label position %q", i, s.Label.Position)
		}
		count += len(s.Data)
		if count > 20000 || len(s.Data) == 0 {
			return nil, fmt.Errorf("series[%d]: missing data or more than 20000 total points", i)
		}
		switch s.Type {
		case "pie", "radar", "gauge":
			continue
		case "bar", "line", "scatter", "heatmap":
		default:
			return nil, fmt.Errorf("series[%d]: unsupported type %q", i, s.Type)
		}
		x, y := s.XAxisIndex, s.YAxisIndex
		if x < 0 || x >= len(o.XAxis) || y < 0 || y >= len(o.YAxis) {
			return nil, fmt.Errorf("series[%d]: invalid axis index", i)
		}
		g := o.XAxis[x].GridIndex
		if g < 0 || g >= len(groups) || g != o.YAxis[y].GridIndex {
			return nil, fmt.Errorf("series[%d]: inconsistent gridIndex", i)
		}
		groups[g] = append(groups[g], i)
	}
	w := max(560., ctx.Width)
	h := max(390., 100+300*float64(len(groups)))
	if len(groups) > 1 {
		bottom := 0.
		for _, g := range o.Grid {
			if !g.Top.set || !g.Height.set || g.Top.percent || g.Height.percent {
				bottom = 0
				break
			}
			bottom = max(bottom, g.Top.n+g.Height.n)
		}
		if bottom > 0 {
			h = bottom + 52
		}
	}
	t := ctx.Theme
	c := chart{ctx.NewBlock(w, h), ctx, o, t.Text, t.MutedText, t.Rule, cmp.Or(o.BackgroundColor, t.Background)}
	if o.BackgroundColor != "" {
		c.rect(0, 0, w, h, 0, c.bg)
	}
	top, e := c.header()
	if e != nil {
		return nil, e
	}
	for i, ids := range groups {
		if len(ids) == 0 {
			continue
		}
		if err := c.cartesian(i, ids, top); err != nil {
			return nil, fmt.Errorf("grid[%d]: %w", i, err)
		}
	}
	radarFrame := true
	for i, s := range o.Series {
		var err error
		switch s.Type {
		case "pie":
			err = c.pie(s, top)
		case "radar":
			err = c.radarPlot(s, top, radarFrame)
			radarFrame = false
		case "gauge":
			err = c.gauge(s, top, i)
		}
		if err != nil {
			return nil, fmt.Errorf("series[%d]: %w", i, err)
		}
	}
	return c.Block, nil
}
