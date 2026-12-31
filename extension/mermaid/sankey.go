package mermaid

import (
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type streamNode struct {
	name    string
	in, out float64
	rank    int
}
type streamLink struct {
	from, to int
	weight   float64
}
type sankey struct {
	title string
	nodes []streamNode
	links []streamLink
	ranks int
}

func parseSankey(lines []sourceLine, title string) (*sankey, error) {
	d := &sankey{title: title}
	if len(lines) < 2 || len(lines) > 257 {
		return nil, lines[0].errorf("expected 1 to 256 flows")
	}
	index := map[string]int{}
	id := func(s string) int {
		if i, ok := index[s]; ok {
			return i
		}
		i := len(d.nodes)
		index[s] = i
		d.nodes = append(d.nodes, streamNode{name: s})
		return i
	}
	for _, ln := range lines[1:] {
		r := csv.NewReader(strings.NewReader(ln.text))
		r.FieldsPerRecord = 3
		r.TrimLeadingSpace = true
		f, err := r.Read()
		if err != nil || strings.TrimSpace(f[0]) == "" || strings.TrimSpace(f[1]) == "" {
			return nil, ln.errorf("expected source,target,value")
		}
		v, err := xyNumber(f[2])
		if err != nil || v <= 0 || v < 1e-100 {
			return nil, ln.errorf("expected positive flow")
		}
		a, b := id(strings.TrimSpace(f[0])), id(strings.TrimSpace(f[1]))
		d.nodes[a].out += v
		d.nodes[b].in += v
		d.links = append(d.links, streamLink{a, b, v})
	}
	// Relax the longest incoming path until each flow points to a later column.
	for k := range len(d.nodes) {
		changed := false
		for _, e := range d.links {
			if d.nodes[e.to].rank <= d.nodes[e.from].rank {
				d.nodes[e.to].rank = d.nodes[e.from].rank + 1
				d.ranks = max(d.ranks, d.nodes[e.to].rank+1)
				changed = true
			}
		}
		if !changed {
			break
		}
		if k == len(d.nodes)-1 {
			return nil, lines[0].errorf("cyclic Sankey flow")
		}
	}
	for i, n := range d.nodes {
		if n.out == 0 {
			d.nodes[i].rank = d.ranks - 1
		}
	}
	return d, nil
}

func (d *sankey) draw(c *gmd.RenderContext, _ Options) (*gmd.Block, error) {
	t := c.Theme
	z := t.BaseFontSize * .8
	gap := z * 2.6
	top := 0.
	if d.title != "" {
		top = 2.4 * z
	}
	totals := make([]float64, d.ranks)
	count := make([]int, d.ranks)
	maxCount, maxTotal, label := 0, 0., 0.
	for _, n := range d.nodes {
		totals[n.rank] += max(n.in, n.out)
		count[n.rank]++
		maxCount = max(maxCount, count[n.rank])
		maxTotal = max(maxTotal, totals[n.rank])
		tw, _ := c.MeasureText(n.name, z)
		label = max(label, tw)
	}
	tw, _ := c.MeasureText(d.title, 1.25*z)
	w := max(c.Width, tw+20, (label+z*2)*float64(d.ranks))
	step := (w - label - z) / float64(d.ranks-1)
	scale := max(z*12, z*2*float64(maxCount)) / maxTotal
	h := scale*maxTotal + float64(maxCount)*gap
	if z*c.Width/w < 3 || h+top > 30000 {
		return nil, fmt.Errorf("Sankey chart too large")
	}
	b := c.NewBlock(w, h+top)
	draw.Centered(b, c, d.title, w/2, z*1.2, z*1.25, t.Text)
	cursor := make([]float64, d.ranks)
	for i := range cursor {
		cursor[i] = top + (h-totals[i]*scale-float64(count[i])*gap)/2 + gap*.76
	}
	starts := make([]point, len(d.nodes))
	for i, n := range d.nodes {
		starts[i] = point{X: (w-step*float64(d.ranks-1))/2 + step*float64(n.rank), Y: cursor[n.rank]}
		cursor[n.rank] += gap + scale*max(n.in, n.out)
	}
	in, out := make([]float64, len(starts)), make([]float64, len(starts))
	for _, e := range d.links {
		a, bp := starts[e.from], starts[e.to]
		a.Y += out[e.from]
		bp.Y += in[e.to]
		size := scale * e.weight
		in[e.to] += size
		out[e.from] += size
		var pts [50]point
		for i := 0; i <= 24; i++ {
			f := float64(i) / 24
			x, y := a.X+(bp.X-a.X)*f, a.Y+(bp.Y-a.Y)*f*f*(3-2*f)
			pts[i] = point{X: x, Y: y}
			pts[49-i] = point{X: x, Y: y + size}
		}
		b.DrawPolygon(pts[:], draw.XYColor(e.from, t.Link))
	}
	for i, n := range d.nodes {
		a := starts[i]
		b.DrawRect(gmd.Rect{X: a.X - 5, Y: a.Y, Width: 10, Height: max(1., scale*max(n.in, n.out)), Color: t.Text, Radius: 2})
		tw, _ := c.MeasureText(n.name, z)
		b.DrawRect(gmd.Rect{X: a.X - tw/2 - 4, Y: a.Y - z*1.65, Width: tw + 8, Height: z * 1.55, Color: t.Background})
		draw.Centered(b, c, n.name, a.X, a.Y-z*.9, z, t.Text)
	}
	return b, nil
}
