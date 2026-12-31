// Package mermaid draws an experimental subset of Mermaid diagrams in pure Go.
// mermaid 包以纯 Go 绘制 Mermaid 图表子集，不保证语法兼容性和布局准确性。
package mermaid

import (
	"fmt"

	"github.com/lianhong2758/gmd"
)

// Options adjusts graph layouts in pixels. Zero values select defaults.
// Options 调整图布局，单位为像素，零值使用默认设置。
type Options struct{ NodeGap, RankGap, FontSize, LineWidth float64 }
type renderer struct{ options Options }

// New creates a single extension for all supported diagrams.
// New 返回一个统一处理各类图表的扩展。
func New(options ...Options) gmd.FenceExtension {
	var o Options
	if len(options) > 0 {
		o = options[0]
	}
	return renderer{o}
}

func (renderer) Name() string { return "mermaid" }
func (renderer) Languages() []string {
	return []string{
		"mermaid", "flowchart", "sequence", "sequencediagram", "gantt",
		"classdiagram", "statediagram", "statediagram-v2", "pie", "xychart",
		"xychart-beta", "erdiagram", "mindmap", "timeline", "journey", "kanban",
		"packet", "packet-beta", "treemap", "treemap-beta", "radar", "radar-beta",
		"quadrantchart", "gitgraph", "sankey", "sankey-beta",
	}
}

func (r renderer) Render(ctx *gmd.RenderContext, src string) (*gmd.Block, error) {
	root, err := parseDiagram(src, func(err error) { ctx.Warn(fmt.Errorf("mermaid: %w", diagnostic(ctx, src, err))) })
	if err != nil {
		return nil, diagnostic(ctx, src, err)
	}
	return root.draw(ctx, r.options)
}

// Diagram holds an immutable parsed diagram. Concurrent draws must use
// separate render contexts. No font, theme or measured coordinates are kept.
// Diagram 是只读解析结果。并发绘制时每次传入独立的渲染上下文。
type Diagram struct {
	root     diagramRoot
	src      string
	warnings []error
}

// Parse accepts Mermaid source without Markdown fences. Recoverable style
// warnings are delivered to the context each time the diagram is drawn.
// Parse 接收不含 Markdown 围栏的源码，可恢复警告在每次绘制时上报。
func Parse(src string) (*Diagram, error) {
	d := &Diagram{src: src}
	root, err := parseDiagram(src, func(err error) { d.warnings = append(d.warnings, err) })
	if err != nil {
		return nil, err
	}
	d.root = root
	return d, nil
}

// Render lays out a parsed diagram inside an active extension context.
// Render 在扩展的有效上下文中对已解析图表重新排版并绘制。
func (d *Diagram) Render(ctx *gmd.RenderContext, o Options) (*gmd.Block, error) {
	if d == nil || d.root == nil {
		return nil, fmt.Errorf("uninitialized Mermaid diagram")
	}
	for _, warning := range d.warnings {
		ctx.Warn(fmt.Errorf("mermaid: %w", diagnostic(ctx, d.src, warning)))
	}
	return d.root.draw(ctx, o)
}

// Parsed roots are read-only. Each draw uses an independent render context.
type diagramRoot interface {
	draw(*gmd.RenderContext, Options) (*gmd.Block, error)
}
