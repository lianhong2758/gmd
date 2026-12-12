// Package columns allocates GFM table widths independently of the renderer.
//
// columns 包负责分配 GFM 表格列宽，不依赖绘制后端。
package columns

// Demand records the longest unbroken piece and longest complete line, in
// pixels, excluding padding. Both are soft constraints when space is scarce.
//
// 记录最长不可拆片段和最长完整行的像素宽度，不含内边距。空间不足时两者都可压缩。
type Demand struct{ Min, Preferred float64 }

// Fit reserves one em per column, reducing horizontal padding only as needed.
// Interpolate between successive targets: readable floor, unbroken pieces,
// unwrapped lines. A single outlier cannot claim more than 18 em of demand.
//
// 每列至少预留 1 em，必要时缩减水平内边距。按可读下限、不可拆片段宽度、整行宽度逐级分配空间。
// 单列的估算需求最多计入 18 em，以免极端值挤占其他列。
func Fit(d []Demand, width, em, padding float64) (widths []float64, pad float64) {
	n := float64(len(d))
	if len(d) == 0 || width < n*em {
		return nil, 0
	}
	// Prefer two em of content to decorative padding, but keep a small
	// gutter when the column cannot accommodate both.
	// 优先为内容留出 2 em；容不下完整内边距时，仍尽量保留少量列间隔。
	gutter := min(3, padding, (width/n-em)/2)
	pad = max(gutter, min(padding, (width/n-2*em)/2))
	available := width - 2*n*pad
	floor := min(2*em, available/n)
	var minimum, preferred float64
	for _, c := range d {
		lo := max(floor, min(c.Min, 18*em))
		minimum += lo
		preferred += max(lo, min(c.Preferred, 18*em))
	}
	widths = make([]float64, len(d))
	for i, c := range d {
		lo := max(floor, min(c.Min, 18*em))
		hi := max(lo, min(c.Preferred, 18*em))
		var w float64
		switch {
		case available < minimum && minimum > floor*n:
			w = floor + (lo-floor)*(available-floor*n)/(minimum-floor*n)
		case available < preferred && preferred > minimum:
			w = lo + (hi-lo)*(available-minimum)/(preferred-minimum)
		default:
			w = hi + (available-preferred)/n
		}
		widths[i] = w + 2*pad
	}
	return widths, pad
}
