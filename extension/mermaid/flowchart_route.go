package mermaid

import (
	"cmp"

	"slices"
)

// Coordinates are relative to the flow direction until draw converts them.
type edgeRoute struct {
	cross, mid, first, last float64
	source, target          float64
}

type interval struct{ lo, hi float64 }

// Non-overlapping bends can share a track in the same rank gap.
type tracks [][]interval

func (t *tracks) add(a, b, clearance float64) int {
	if a == b {
		return 0
	}
	span := interval{min(a, b), max(a, b)}
	for i, row := range *t {
		if !slices.ContainsFunc(row, func(other interval) bool {
			return span.lo < other.hi+clearance && other.lo < span.hi+clearance
		}) {
			(*t)[i] = append(row, span)
			return i
		}
	}
	*t = append(*t, []interval{span})
	return len(*t) - 1
}

func (d *graphLayout) routeRows(rows [][]*layoutNode) {
	step := max(10., d.LineWidth*3)
	gaps := make([][]*layoutEdge, len(rows))
	exits, entries := make([]float64, len(rows)), make([]float64, len(rows))
	for _, e := range d.edges {
		a, z := e.from, e.to
		if a.shape == "er" || a.shape == "class" {
			continue
		}
		if e.back || z.rank != a.rank+1 {
			if a.outer && z.outer && a != z {
				continue
			}
			e.route = &edgeRoute{first: exits[a.rank], last: entries[z.rank]}
			exits[a.rank] += step
			entries[z.rank] += step
			continue
		}
		cross := z.cross
		if len(z.parents) > 1 {
			cross = a.cross
			if len(a.outgoing) > 1 {
				cross = (a.cross + z.cross) / 2
			}
		}
		e.route = &edgeRoute{cross: cross}
		gaps[a.rank] = append(gaps[a.rank], e)
	}
	shift := entries[0]
	for i, row := range rows {
		for _, v := range row {
			v.along += shift
		}
		if i+1 == len(rows) {
			break
		}
		edges := gaps[i]
		// Pack label boxes and unlabelled lines together so that no line
		// disappears behind another edge's caption.
		slices.SortStableFunc(edges, func(a, b *layoutEdge) int {
			return cmp.Or(cmp.Compare(a.route.cross, b.route.cross), cmp.Compare(a.from.cross, b.from.cross))
		})
		sources, targets := make(portCounts), make(portCounts)
		for _, e := range edges {
			sources.count(e.from)
			targets.count(e.to)
		}
		// Balance the displacement of colliding labels in both directions.
		left := d.breadth
		for j := len(edges) - 1; j >= 0; j-- {
			e := edges[j]
			span, _ := d.axes(e.tw, e.th)
			half := span/2 + max(6., step/2)
			x := min(e.route.cross, left-half)
			left = x - half
			e.route.cross = (e.route.cross + x) / 2
		}
		right := 0.
		var before, after tracks
		depth := 0.
		for _, e := range edges {
			r := e.route
			r.source = flowPort(e.from, sources)
			r.target = flowPort(e.to, targets)
			span, h := d.axes(e.tw, e.th)
			half := span/2 + max(6., step/2)
			r.cross = max(r.cross, right+half)
			right = r.cross + half
			d.breadth = max(d.breadth, right)
			depth = max(depth, h)
			r.first = float64(before.add(r.source, r.cross, step)) * step
			r.last = float64(after.add(r.target, r.cross, step)) * step
		}
		top := exits[i] + float64(max(0, len(before)-1))*step
		bottom := entries[i+1] + float64(max(0, len(after)-1))*step
		gap := max(d.gap, depth+42) + top + bottom
		mid := row[0].along + row[0].rowDepth/2 + top + (gap-top-bottom)/2
		for _, e := range edges {
			r := e.route
			r.mid = mid
			offset := depth/2 + 9
			r.first = mid - offset - r.first
			r.last = mid + offset + r.last
		}
		shift += gap - d.gap
	}
	d.length += shift + exits[len(rows)-1]
}

type portCount struct{ total, used int }
type portCounts map[*layoutNode]portCount

func (c portCounts) count(v *layoutNode) { p := c[v]; p.total++; c[v] = p }

// Assign ports in caption order on flat faces. Curved and pointed shapes
// retain their centre attachment so arrows still meet the outline.
func flowPort(v *layoutNode, counts portCounts) float64 {
	p := counts[v]
	n := p.total
	if n < 2 || v.child != nil || (v.shape != "[" && v.shape != "(") {
		return v.cross
	}
	spacing := min(18., (v.span-20)/float64(n-1))
	x := v.cross + (float64(p.used)-float64(n-1)/2)*spacing
	p.used++
	counts[v] = p
	return x
}
