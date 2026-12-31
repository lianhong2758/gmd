package mermaid

import (
	"fmt"
	"math"
	"time"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

func (c *chart) draw(ctx *gmd.RenderContext, _ Options) (*gmd.Block, error) {
	t := ctx.Theme
	size := t.BaseFontSize * .82
	row := size * 2.3
	labelWidth := size * 6
	rows := 1
	prev := ""
	for _, task := range c.tasks {
		w, h := ctx.MeasureText(task.name, size)
		labelWidth = max(labelWidth, w+32)
		row = max(row, h+16)
		if task.group != prev {
			rows++
			prev = task.group
		}
		rows++
	}
	tickW, _ := ctx.MeasureText(c.first.Format(c.axis), size*.8)
	width := max(ctx.Width, labelWidth+tickW*3+50)
	titleH := 0.
	if c.title != "" {
		w, h := ctx.MeasureText(c.title, size*1.25)
		titleH = h + 18
		width = max(width, w+16)
	}
	for _, task := range c.tasks {
		w, _ := ctx.MeasureText(task.group, size)
		width = max(width, w+28)
	}
	if size*ctx.Width/width < 3 {
		return nil, fmt.Errorf("chart too wide")
	}
	height := titleH + row*float64(rows)
	b := ctx.NewBlock(width, height)
	label := func(x, y float64, s string, sz float64, col string) {
		draw.Label(b, ctx, s, x, y, sz, col)
	}
	if c.title != "" {
		label(4, titleH/2, c.title, size*1.25, t.Text)
	}
	days := int(c.last.Sub(c.first).Hours() / 24)
	margin := max(tickW/2, row*.24)
	left, right := labelWidth+margin, width-margin-4
	x := func(day float64) float64 { return left + day*(right-left)/float64(days) }
	minDays := max(1, int(math.Ceil((tickW+12)*float64(days)/(right-left))))
	ticks := max(1, days/minDays)
	for i := 0; i <= ticks; i++ {
		day := math.Round(float64(i*days) / float64(ticks))
		s := c.first.AddDate(0, 0, int(day)).Format(c.axis)
		w, _ := ctx.MeasureText(s, size*.8)
		label(x(day)-w/2, titleH+row/2, s, size*.8, t.MutedText)
		b.DrawRect(gmd.Rect{X: x(day) - .5, Y: titleH + row, Width: 1, Height: height - titleH - row, Color: t.Rule})
	}
	y := titleH + row
	prev = ""
	for _, task := range c.tasks {
		if task.group != prev {
			b.DrawRect(gmd.Rect{X: 0, Y: y, Width: width, Height: row, Radius: 3, Color: t.CodeFill})
			label(10, y+row/2, task.group, size, t.Link)
			prev = task.group
			y += row
		}
		mid := y + row/2
		label(10, mid, task.name, size, t.Text)
		pos := func(date time.Time) float64 { return x(date.Sub(c.first).Hours() / 24) }
		a, z := pos(task.start), pos(task.end)
		var col string
		switch task.status {
		case "done":
			col = t.MutedText
		case "crit":
			col = "#df5353"
		case "active":
			col = t.Link
		default:
			col = t.Text
		}
		if task.milestone {
			// Only the marker moves. Dependencies still use the end date.
			a = (a + z) / 2
			r := row * .24
			b.DrawPolygon([]gmd.Point{{X: a - r, Y: mid}, {X: a, Y: mid - r}, {X: a + r, Y: mid}, {X: a, Y: mid + r}}, col)
		} else {
			b.DrawRect(gmd.Rect{X: a, Y: mid - row*.2, Width: max(1, z-a), Height: row * .4, Radius: 4, Color: col})
		}
		y += row
		b.DrawRect(gmd.Rect{X: 0, Y: y - 1, Width: width, Height: 1, Color: t.Rule})
	}
	return b, nil
}
