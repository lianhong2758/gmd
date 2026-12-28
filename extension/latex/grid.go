package latex

func (m *texParser) delimiter(z float64) box {
	if m.peek() == '.' {
		m.i++
		return box{}
	}
	return m.atom(z)
}

func surround(left, inner, right box) box {
	fit := func(b box) box {
		if b.Height > 0 && inner.Height > b.Height {
			b.Scale(inner.Height / b.Height)
			b.Baseline = inner.Baseline
		}
		return b
	}
	return horizontal(fit(left), inner, fit(right))
}

// Parse cells in the same TeX stream: nested groups and matrices own their
// separators. Each row shares a baseline, each column shares a width.
//
// 在同一条 TeX 输入流中解析单元格，由嵌套分组和矩阵各自处理内部分隔符。同一行共用基线，同一列共用宽度。
func (m *texParser) environment(name string, z float64) box {
	fences, ok := map[string][2]string{"matrix": {}, "pmatrix": {"(", ")"}, "bmatrix": {"[", "]"}, "vmatrix": {"|", "|"}, "cases": {"{", ""}, "aligned": {}, "align": {}}[name]
	if !ok {
		return m.bad("unsupported environment " + name)
	}
	var rows [][]box
	var row []box
	var widths []float64
	for m.problem == nil {
		cell := m.sequence(z, endCell)
		col := len(row)
		if col == len(widths) {
			widths = append(widths, 0)
		}
		widths[col] = max(widths[col], cell.Width)
		row = append(row, cell)
		switch {
		case m.at("&"):
			m.i++
		case m.at(`\\`):
			m.i += 2
			rows = append(rows, row)
			row = nil
		case m.at(`\end{`):
			m.i += 4
			if m.literal() != name {
				return m.bad("mismatched environment")
			}
			rows = append(rows, row)
			return m.grid(rows, widths, name, fences, z)
		default:
			return m.bad("unterminated environment")
		}
	}
	return box{}
}

func (m *texParser) grid(rows [][]box, widths []float64, name string, fences [2]string, z float64) box {
	gap := .65 * z
	aligned := name == "aligned" || name == "align"
	if aligned {
		gap = .12 * z
	}
	b := box{Width: gap * float64(len(widths)-1)}
	for _, w := range widths {
		b.Width += w
	}
	for i, row := range rows {
		if i > 0 {
			b.Height += .35 * z
		}
		var up, down float64
		for _, a := range row {
			up = max(up, a.Baseline)
			down = max(down, a.Height-a.Baseline)
		}
		x := 0.
		for j, a := range row {
			dx := (widths[j] - a.Width) / 2
			if name == "cases" || aligned {
				dx = 0
				if aligned && j%2 == 0 {
					dx = widths[j] - a.Width
				}
			}
			b.Place(a, x+dx, b.Height+up-a.Baseline)
			x += widths[j] + gap
		}
		b.Height += up + down
	}
	b.Baseline = b.Height/2 + z*.25
	return surround(m.glyph(fences[0], z, false), b, m.glyph(fences[1], z, false))
}
