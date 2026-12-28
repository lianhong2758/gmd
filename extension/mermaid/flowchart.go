package mermaid

import (
	"fmt"

	"github.com/lianhong2758/gmd"
)

func (r renderer) renderGraph(ctx *gmd.RenderContext, parse func(string) (*graph, error), src string) (*gmd.Block, error) {
	g, err := parse(src)
	if err != nil {
		return nil, err
	}
	o := r.options
	if o.NodeGap == 0 {
		o.NodeGap = 36
	}
	if o.RankGap == 0 {
		o.RankGap = 56
	}
	if o.FontSize == 0 {
		o.FontSize = ctx.Theme.BaseFontSize * .9
	}
	if o.LineWidth == 0 {
		o.LineWidth = 2
	}
	if !(o.FontSize >= 4 && o.FontSize <= 256 && o.NodeGap >= 1 && o.NodeGap <= 2048 && o.RankGap >= 1 && o.RankGap <= 2048 && o.LineWidth > 0 && o.LineWidth <= 10) {
		return nil, fmt.Errorf("invalid graph options")
	}
	d := diagram{graph: g, Options: o, horizontal: g.dir == "LR" || g.dir == "RL", reverse: g.dir == "RL" || g.dir == "BT"}
	d.layout(ctx)
	width, height := d.axes(d.breadth, d.length)
	if width > ctx.Width && o.FontSize*ctx.Width/width < 3 || height > 1e6 {
		return nil, fmt.Errorf("diagram too large for available width")
	}
	return d.draw(ctx), nil
}
