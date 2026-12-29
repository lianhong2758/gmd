package gmd

import (
	"fmt"

	"github.com/yuin/goldmark/ast"
	ext "github.com/yuin/goldmark/extension/ast"
)

func (l *layout) definitionList(list *ext.DefinitionList, w float64, depth int) box {
	t := l.theme
	out := box{w: w}
	for n := list.FirstChild(); n != nil && l.err == nil; n = n.NextSibling() {
		var child box
		var x float64
		gap := t.ListItemGap
		switch v := n.(type) {
		case *ext.DefinitionTerm:
			if _, ok := n.PreviousSibling().(*ext.DefinitionDescription); ok {
				gap = t.ParagraphGap
			}
			s := l.body()
			s.bold = true
			p := l.newFlow(w, s.size*t.BaseLineHeight)
			p.inline(v, s)
			child = p.finish()
		case *ext.DefinitionDescription:
			x = t.ListIndent
			child = l.blocks(v, w-x, depth+1)
		default:
			continue
		}
		if child.h == 0 {
			continue
		}
		if out.h == 0 {
			out.base = child.base
		} else {
			out.h += gap
		}
		out.place(child, x, out.h)
		out.h += child.h
		l.checkHeight(out.h)
	}
	return out
}

func (l *layout) list(list *ast.List, w float64, depth int) box {
	t := l.theme
	s := l.body()
	s.ink = t.Link
	s.bold = true
	b := box{w: w}
	number := func(i int) box { return l.textBox(fmt.Sprintf("%d%c", list.Start+i, list.Marker), s) }
	indent := max(t.ListIndent, 1.25*s.size)
	if list.IsOrdered() {
		indent = max(t.ListIndent, number(list.ChildCount()-1).w+s.size*.45)
	}
	i := 0
	for item := list.FirstChild(); item != nil && l.err == nil; item = item.NextSibling() {
		if i > 0 {
			b.h += t.ListItemGap
			if !list.IsTight {
				b.h += t.ParagraphGap / 2
			}
		}
		// Goldmark puts the task node first in the item's opening text block or paragraph.
		// Goldmark 将任务节点放在列表项首个文本块或段落的开头。
		var task *ext.TaskCheckBox
		if first := item.FirstChild(); first != nil {
			task, _ = first.FirstChild().(*ext.TaskCheckBox)
		}
		var mark box
		dx := indent
		if list.IsOrdered() {
			mark = number(i)
		} else if task == nil {
			mark = l.textBox("•", s)
		}
		if task != nil {
			check := l.taskBox(task.IsChecked)
			if list.IsOrdered() {
				mark.place(check, indent, mark.base-check.base)
				dx += check.w + s.size*.45
			} else {
				mark = check
			}
		}
		child := l.blocks(item, w-dx, depth+1)
		y := (s.size*t.BaseLineHeight - mark.h) / 2
		if child.base > 0 {
			y = max(0, child.base-mark.base)
		}
		b.place(mark, 0, b.h+y)
		b.place(child, dx, b.h)
		b.h += max(s.size*t.BaseLineHeight, child.h)
		i++
		l.checkHeight(b.h)
	}
	return b
}

func (l *layout) taskBox(checked bool) box {
	t := l.theme
	var b Block
	if checked {
		b.DrawRect(Rect{Width: 24, Height: 24, Radius: 5, Color: t.Link})
		b.DrawPolygon([]Point{{4, 12}, {6, 10}, {10, 14}, {18, 6}, {20, 8}, {10, 18}}, t.Background)
	} else {
		b.DrawRect(Rect{Width: 24, Height: 24, Radius: 5, Color: t.MutedText})
		b.DrawRect(Rect{X: 2, Y: 2, Width: 20, Height: 20, Radius: 3, Color: t.Background})
	}
	icon := iconBox(b, t.BaseFontSize*.8)
	icon.base = t.BaseFontSize * .76
	return icon
}
