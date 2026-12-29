package mermaid

import (
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/lianhong2758/gmd"
)

type diagram struct {
	*graph
	Options
	horizontal, reverse        bool
	breadth, length, side, gap float64
}

// Exclude DFS back edges before assigning longest-path ranks.
// 先识别深度优先搜索的回边，再根据最长路径分层。
func (g *graph) ranks() [][]*node {
	state := map[*node]int{}
	var order []*node
	var visit func(*node)
	visit = func(v *node) {
		state[v] = 1
		for _, e := range v.outgoing {
			if state[e.to] == 1 {
				e.back = true
				continue
			}
			e.to.parents = append(e.to.parents, v)
			if state[e.to] == 0 {
				visit(e.to)
			}
		}
		state[v] = 2
		order = append(order, v)
	}
	for _, v := range g.nodes {
		if state[v] == 0 {
			visit(v)
		}
	}
	slices.Reverse(order)
	count := 1
	for _, v := range order {
		for _, p := range v.parents {
			v.rank = max(v.rank, p.rank+1)
		}
		count = max(count, v.rank+1)
	}
	rows := make([][]*node, count)
	for _, v := range g.nodes {
		rows[v.rank] = append(rows[v.rank], v)
	}
	return rows
}

func (d *diagram) axes(w, h float64) (float64, float64) {
	if d.horizontal {
		return h, w
	}
	return w, h
}

func (d *diagram) layout(ctx *gmd.RenderContext) {
	d.horizontal = d.dir == "LR" || d.dir == "RL"
	d.reverse = d.dir == "RL" || d.dir == "BT"
	rows := d.ranks()
	d.gap = max(d.RankGap, 36, d.LineWidth*6)
	pad := 8.
	for _, e := range d.edges {
		if e.label != "" {
			e.tw, e.th = measureLines(ctx, e.label, d.FontSize*.85)
			span, depth := d.axes(e.tw, e.th)
			d.gap = max(d.gap, depth+42)
			if e.from.shape == "class" || e.from.shape == "er" {
				d.gap = max(d.gap, depth+64)
			}
			d.NodeGap = max(d.NodeGap, span+16)
			pad = max(pad, span/2+6)
		}
	}
	widths := make([]float64, len(rows))
	depths := make([]float64, len(rows))
	for i, row := range rows {
		for _, v := range row {
			v.tw, v.th = measureLines(ctx, v.label, d.FontSize)
			if v.icon != "" {
				v.tw += d.FontSize
				if v.label != "" {
					v.tw += 6
				}
				v.th = max(v.th, d.FontSize)
			}
			w, h := max(64, v.tw+36), max(42, v.th+22)
			if v.child != nil {
				v.child.Options = d.Options
				v.child.layout(ctx)
				cw, ch := v.child.axes(v.child.breadth, v.child.length)
				w = max(w, cw+32)
				h = ch + v.th + 38
			} else {
				switch v.shape {
				case "[(":
					h += 22
				case "{{", "[/", "[\\", ">", "[[":
					w += 26

				case "initial", "final":
					w, h = 24, 24
				case "er":
					w, h = v.erSize(ctx, d.FontSize)
				case "class":
					w, h = v.classSize(ctx, d.FontSize)
				case "{":
					w, h = max(96, 2*v.tw+40), max(72, 2*v.th+30)
				case "((", "(((":
					w = math.Hypot(v.tw, v.th) + 32
					h = w
				case "([":
					w = max(w, v.tw+h)
				}
			}
			v.span, v.depth = d.axes(w, h)
			widths[i] += v.span
			depths[i] = max(depths[i], v.depth)
		}
		widths[i] += float64(len(row)-1) * d.NodeGap
		d.breadth = max(d.breadth, widths[i])
	}
	d.breadth += 2 * pad
	margin := 8.
	for _, e := range d.edges {
		if e.back && (len(rows[e.from.rank]) > 1 || len(rows[e.to.rank]) > 1 || e.from == e.to) {
			margin = 32
		}
	}
	d.length = margin
	for i, row := range rows {
		// Order siblings by the mean position of their parents.
		// 按父节点的平均位置排列同层节点。
		for _, v := range row {
			for _, p := range v.parents {
				v.cross += p.cross / float64(len(v.parents))
			}
		}
		sort.SliceStable(row, func(i, j int) bool { return row[i].cross < row[j].cross })
		x := (d.breadth - widths[i]) / 2
		for _, v := range row {
			v.outer = v == row[len(row)-1]
			v.rowDepth = depths[i]
			v.cross = x + v.span/2
			v.along = d.length + depths[i]/2
			x += v.span + d.NodeGap
		}
		d.length += depths[i] + d.gap
	}
	d.length += margin - d.gap
	if d.tree {
		d.layoutTree()
	}
	d.side = d.breadth
	for _, e := range d.edges {
		if e.back || e.to.rank != e.from.rank+1 {
			span, _ := d.axes(e.tw, e.th)
			d.breadth += span + 32
		}
	}
}

func measureLines(c *gmd.RenderContext, s string, size float64) (float64, float64) {
	if !strings.Contains(s, "\n") {
		return c.MeasureText(s, size)
	}
	w, h := 0., 0.
	for _, line := range strings.Split(s, "\n") {
		x, y := c.MeasureText(line, size)
		w = max(x, w)
		h += max(y, size) + 3
	}
	return w, h - 3
}

func centered(b *gmd.Block, c *gmd.RenderContext, s string, x, y, size float64, color string) {
	_, h := measureLines(c, s, size)
	y -= h / 2
	for _, line := range strings.Split(s, "\n") {
		w, lh := c.MeasureText(line, size)
		if line != "" {
			b.DrawText(x-w/2, y, line, size, color)
		}
		y += max(lh, size) + 3
	}
}
