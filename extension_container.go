package gmd

import (
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"
)

// ContainerExtension lays out parsed Markdown children of a named ::: block.
// Like other extensions it must be safe for concurrent use.
type ContainerExtension interface {
	Extension
	Containers() []string
	LayoutContainer(*ContainerContext, ContainerNode) (*Block, error)
}

// ContainerNode describes one opener. Treat Attrs as read-only.
type ContainerNode struct {
	Name, Title string
	Attrs       map[string]string
}

// ContainerContext is valid for one LayoutContainer call. Changes to Theme
// and Align affect only descendants. Child indices count direct Markdown blocks.
type ContainerContext struct {
	*RenderContext
	// Stretch may rebuild the outer frame at a greater height using the
	// original content. Parents can use StretchChild to equalize grid cells.
	Stretch  func(height float64) *Block
	Align    string
	Parent   string
	node     *containerMarker
	children []ast.Node
	depth    int
}

// ChildCount reports the number of direct child blocks.
func (c *ContainerContext) ChildCount() int { return len(c.children) }

// Child returns metadata for a nested container, or false for ordinary Markdown.
func (c *ContainerContext) Child(i int) (ContainerNode, bool) {
	if i >= 0 && i < len(c.children) {
		if n, ok := c.children[i].(*containerMarker); ok && n.paired {
			return n.spec, true
		}
	}
	return ContainerNode{}, false
}

// ChildText returns the original lines of a plain paragraph. Rich Markdown
// returns false so callers can preserve formatting through normal layout.
func (c *ContainerContext) ChildText(i int) (string, bool) {
	if i < 0 || i >= len(c.children) {
		return "", false
	}
	n := c.children[i]
	switch n.(type) {
	case *ast.Paragraph, *ast.TextBlock:
	default:
		return "", false
	}
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		if _, ok := child.(*ast.Text); !ok {
			return "", false
		}
	}
	return strings.TrimSpace(string(n.Lines().Value(c.l.src))), true
}

// LayoutChildren preserves normal vertical Markdown spacing.
func (c *ContainerContext) LayoutChildren(width float64) (*Block, error) {
	return c.layoutRange(c.node.FirstChild(), nil, width)
}

// LayoutChild lays out one direct child, for example a grid cell.
func (c *ContainerContext) LayoutChild(i int, width float64) (*Block, error) {
	if i < 0 || i >= len(c.children) {
		return nil, fmt.Errorf("invalid child index %d", i)
	}
	n := c.children[i]
	return c.layoutRange(n, n.NextSibling(), width)
}

// StretchChild extends a previously laid out child without parsing its body again.
// The second result is false for children without a stretchable frame.
func (c *ContainerContext) StretchChild(i int, height float64) (*Block, bool) {
	if i < 0 || i >= len(c.children) || !validSize(height) {
		return nil, false
	}
	n, ok := c.children[i].(*containerMarker)
	if !ok || n.stretch == nil {
		return nil, false
	}
	b := n.stretch(height)
	b.ctx = c.RenderContext
	return b, true
}

func (c *ContainerContext) layoutRange(first, stop ast.Node, width float64) (*Block, error) {
	if !validSize(width) || width < c.Theme.BaseFontSize*2 {
		return nil, fmt.Errorf("insufficient container width %.1f", width)
	}
	if err := c.Theme.Validate(); err != nil {
		return nil, err
	}
	l := c.l
	theme, align := l.theme, l.align
	l.theme, l.align = c.Theme, c.Align
	defer func() { l.theme, l.align = theme, align }()
	b := l.blockRange(c.node, first, stop, width, c.depth+1)
	if l.err != nil {
		return nil, l.err
	}
	result := c.NewBlock(b.w, b.h)
	result.content = b.drawing
	result.Baseline = b.base
	return result, nil
}

func (reg *extensionRegistry) addContainers(ext ContainerExtension) error {
	names := ext.Containers()
	if len(names) == 0 {
		return fmt.Errorf("gmd: %s: no containers", ext.Name())
	}
	if reg.containers == nil {
		reg.containers = map[string]ContainerExtension{}
	}
	for _, name := range names {
		name = strings.ToLower(name)
		if !validContainerName(name) || reg.containers[name] != nil {
			return fmt.Errorf("gmd: invalid or duplicate container %q", name)
		}
		reg.containers[name] = ext
	}
	return nil
}

func (l *layout) container(n *containerMarker, w float64, depth int) box {
	if !n.paired {
		p := l.newFlow(w, l.theme.BaseFontSize*l.theme.BaseLineHeight)
		p.add(n.raw, l.body())
		return p.finish()
	}
	n.stretch = nil
	rc := &RenderContext{Width: w, FontSize: l.theme.BaseFontSize, Theme: l.theme, l: l, sourceStart: n.start}
	c := &ContainerContext{RenderContext: rc, Align: l.align, node: n, depth: depth, children: make([]ast.Node, 0, n.ChildCount())}
	if parent, ok := n.Parent().(*containerMarker); ok {
		c.Parent = parent.spec.Name
	}
	for child := n.FirstChild(); child != nil; child = child.NextSibling() {
		c.children = append(c.children, child)
	}
	err := n.err
	if err == nil {
		raw, e := rc.unpack(l.extensions.containers[n.spec.Name].LayoutContainer(c, n.spec))
		if e == nil {
			if c.Stretch != nil && raw.content.w == w && raw.padding == 0 {
				n.stretch = func(height float64) *Block {
					child := c.Stretch(height)
					result := rc.NewBlock(w, height)
					if child == nil || child.ctx != rc || child.Width != w || child.Height != height {
						result.err = fmt.Errorf("invalid stretched child")
					} else {
						result.content = child.content
						result.err = child.err
					}
					return result
				}
			}
			b := raw.fit(w)
			out := box{w: w, h: b.h}
			x := 0.
			switch c.Align {
			case "center":
				x = (w - b.w) / 2
			case "right":
				x = w - b.w
			}
			out.place(b, x, 0)
			return out
		}
		err = e
	}
	if l.err != nil {
		return box{}
	}
	l.issue(fmt.Errorf("gmd: %s at line %d: %w", n.spec.Name, rc.SourceLine(1), err))
	if l.err != nil {
		return box{}
	}
	return l.blocks(n, w, depth+1)
}
