// Package mermaid draws an experimental subset of Mermaid diagrams in pure Go.
// mermaid 包以纯 Go 绘制 Mermaid 图表子集，不保证语法兼容性和布局准确性。
package mermaid

import (
	"fmt"
	"strings"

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
	return []string{"mermaid", "flowchart", "sequence", "sequencediagram", "gantt", "classdiagram", "statediagram", "statediagram-v2", "pie"}
}

func (r renderer) Render(ctx *gmd.RenderContext, src string) (*gmd.Block, error) {
	if len(src) > 65536 {
		return nil, fmt.Errorf("diagram exceeds 64 KiB")
	}
	for line := range strings.Lines(src) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		header, _, _ := strings.Cut(line, ";")
		fields := strings.Fields(header)
		if len(fields) == 0 {
			break
		}
		switch fields[0] {
		case "flowchart", "graph":
			return r.renderGraph(ctx, parseFlowchart, src)
		case "classDiagram", "stateDiagram", "stateDiagram-v2":
			return r.renderGraph(ctx, parseUML, src)
		case "sequenceDiagram":
			return renderSequence(ctx, src)
		case "pie":
			return renderPie(ctx, src)
		case "gantt":
			return renderGantt(ctx, src)
		default:
			return nil, fmt.Errorf("unsupported Mermaid diagram %q", fields[0])
		}
	}
	return nil, fmt.Errorf("missing Mermaid declaration")
}
