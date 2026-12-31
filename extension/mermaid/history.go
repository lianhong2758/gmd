package mermaid

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/mermaid/internal/draw"
)

type revision struct {
	branch, parent, merge int
	id, tag, kind         string
}
type history struct {
	title             string
	vertical, reverse bool
	branches          []string
	commits           []revision
}

var gitOption = regexp.MustCompile(`^(id|tag|type):\s*("[^"]+"|[^\s"]+)`)

func parseHistory(lines []sourceLine, title string) (*history, error) {
	d := &history{title: title, branches: []string{"main"}}
	switch strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(lines[0].text, "gitGraph")), ":")) {
	case "", "LR":
	case "TB", "TD":
		d.vertical = true
	case "BT":
		d.vertical = true
		d.reverse = true
	default:
		return nil, lines[0].errorf("invalid gitGraph orientation")
	}
	heads := []int{-1}
	names := map[string]int{"main": 0}
	ids := map[string]bool{}
	active := 0
	for _, ln := range lines[1:] {
		fields := strings.Fields(ln.text)
		op := fields[0]
		rest := strings.TrimSpace(ln.text[len(op):])
		rev := revision{branch: active, parent: heads[active], merge: -1}
		switch op {
		case "branch", "checkout", "switch", "merge":
			name, tail, _ := strings.Cut(rest, " ")
			name = chartLabel(name)
			idx, exists := names[name]
			if name == "" || op != "merge" && tail != "" {
				return nil, ln.errorf("expected branch name")
			}
			if op == "branch" {
				if exists || len(heads) >= 24 {
					return nil, ln.errorf("duplicate or excessive branch")
				}
				active = len(heads)
				names[name] = active
				d.branches = append(d.branches, name)
				heads = append(heads, rev.parent)
				continue
			}
			if !exists {
				return nil, ln.errorf("unknown branch %q", name)
			}
			if op != "merge" {
				active = idx
				continue
			}
			if active == idx || heads[idx] < 0 || heads[idx] == rev.parent {
				return nil, ln.errorf("invalid merge")
			}
			rev.merge = heads[idx]
			rest = strings.TrimSpace(tail)
		case "commit":
		default:
			return nil, ln.errorf("unsupported gitGraph operation %q", op)
		}
		for rest != "" {
			match := gitOption.FindStringSubmatch(rest)
			if match == nil {
				return nil, ln.errorf("invalid commit attribute")
			}
			v := chartLabel(match[2])
			switch match[1] {
			case "id":
				rev.id = v
			case "tag":
				rev.tag = v
			case "type":
				if v != "NORMAL" && v != "REVERSE" && v != "HIGHLIGHT" {
					return nil, ln.errorf("unknown commit type")
				}
				rev.kind = v
			}
			rest = strings.TrimSpace(rest[len(match[0]):])
		}
		if len(d.commits) >= 256 {
			return nil, ln.errorf("too many commits")
		}
		if rev.id == "" {
			rev.id = fmt.Sprintf("c%d", len(d.commits)+1)
		}
		if ids[rev.id] {
			return nil, ln.errorf("duplicate commit id")
		}
		ids[rev.id] = true
		heads[active] = len(d.commits)
		d.commits = append(d.commits, rev)
	}
	if len(d.commits) == 0 {
		return nil, lines[0].errorf("empty history")
	}
	return d, nil
}

func (d *history) draw(c *gmd.RenderContext, _ Options) (*gmd.Block, error) {
	t := c.Theme
	z := t.BaseFontSize * .78
	branchW, cell := 0., z*3.2
	for _, name := range d.branches {
		tw, _ := c.MeasureText(name, z)
		branchW = max(branchW, tw+z)
	}
	for _, r := range d.commits {
		tw, _ := c.MeasureText(r.id, z)
		tag, _ := c.MeasureText(r.tag, z)
		cell = max(cell, max(tw, tag)+z)
	}
	top := z * .5
	if d.title != "" {
		top += z * 2
	}
	n, m := float64(len(d.commits)), float64(len(d.branches))
	w, h := branchW+cell*n, top+z*4.6*m
	if d.vertical {
		cell = max(cell+z, branchW)
		w = cell * m
		h = top + z*(2+n*3.7)
	}
	tw, _ := c.MeasureText(d.title, z*1.25)
	w = max(w, tw+12)
	if z*c.Width/w < 3 || h > 30000 {
		return nil, fmt.Errorf("gitGraph too large")
	}
	b := c.NewBlock(w, h)
	draw.Centered(b, c, d.title, w/2, z, z*1.25, t.Text)
	pos := func(i, j int) point {
		x, y := float64(i)+.5, float64(j)+.5
		if d.vertical {
			if d.reverse {
				x = n - x
			}
			return point{X: (y-.5)*cell + z, Y: top + z*(2+3.7*x)}
		}
		return point{X: branchW + x*cell, Y: top + 4.6*z*y}
	}
	for j, name := range d.branches {
		a := pos(0, j)
		if d.vertical {
			draw.Centered(b, c, name, (float64(j)+.5)*cell, top+z*.7, z, t.Text)
		} else {
			draw.Label(b, c, name, 0, a.Y, z, t.Text)
		}
	}
	for i, r := range d.commits {
		for _, p := range []int{r.parent, r.merge} {
			if p < 0 {
				continue
			}
			lane := d.commits[p].branch
			a, e := pos(p, lane), pos(i, r.branch)
			ink := draw.XYColor(r.branch, t.Link)
			if p == r.merge {
				ink = draw.XYColor(lane, t.Link)
			}
			if lane != r.branch {
				turn := pos(i-1, lane)
				if p != r.merge {
					turn = pos(p+1, r.branch)
				}
				b.DrawLine(a, turn, 2.4, ink)
				a = turn
			}
			b.DrawLine(a, e, 2.4, ink)
		}
	}
	for i, r := range d.commits {
		a := pos(i, r.branch)
		ink := draw.XYColor(r.branch, t.Link)
		radius := z * .44
		if r.kind == "HIGHLIGHT" {
			radius *= 1.35
		}
		draw.Circle(b, a, radius, ink)
		if r.merge >= 0 || r.kind == "REVERSE" {
			draw.Circle(b, a, z*.22, t.Background)
		}
		if d.vertical {
			draw.Label(b, c, r.id, a.X+z, a.Y, z, t.Text)
			draw.Label(b, c, r.tag, a.X+z, a.Y-z*1.3, z, ink)
		} else {
			draw.Centered(b, c, r.id, a.X, a.Y+z*1.32, z, t.Text)
			draw.Centered(b, c, r.tag, a.X, a.Y-z*1.32, z, ink)
		}
	}
	return b, nil
}
