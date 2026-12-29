// Package mermaid draws an experimental subset of Mermaid diagrams in pure Go.
// mermaid 包以纯 Go 绘制 Mermaid 图表子集，不保证语法兼容性和布局准确性。
package mermaid

import (
	"fmt"
	"regexp"
	"strconv"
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
	return []string{"mermaid", "flowchart", "sequence", "sequencediagram", "gantt", "classdiagram", "statediagram", "statediagram-v2", "pie", "xychart", "xychart-beta", "erdiagram", "mindmap"}
}

func (r renderer) Render(ctx *gmd.RenderContext, src string) (*gmd.Block, error) {
	if len(src) > 65536 {
		return nil, fmt.Errorf("diagram exceeds 64 KiB")
	}
	root, err := parseDiagram(src, func(err error) { ctx.Warn(fmt.Errorf("mermaid: %w", diagnostic(ctx, src, err))) })
	if err != nil {
		return nil, diagnostic(ctx, src, err)
	}
	block, err := root.draw(ctx, r.options)
	if err != nil {
		return nil, diagnostic(ctx, src, err)
	}
	return block, nil
}

var lineError = regexp.MustCompile("^line ([0-9]+)")

func diagnostic(ctx *gmd.RenderContext, src string, err error) error {
	n := 1
	if m := lineError.FindStringSubmatch(err.Error()); m != nil {
		n, _ = strconv.Atoi(m[1])
	}
	lines := strings.Split(src, "\n")
	if n < 1 || n > len(lines) {
		return err
	}
	return fmt.Errorf("Markdown line %d (%.120s): %w", ctx.SourceLine(n), strings.TrimSpace(lines[n-1]), err)
}

// Each diagram has a typed root. Graph layout writes coordinates to its nodes,
// so parsed roots are local to one Render call.
type diagramRoot interface {
	draw(*gmd.RenderContext, Options) (*gmd.Block, error)
}

func parseDiagram(src string, warn func(error)) (diagramRoot, error) {
	if strings.HasPrefix(strings.TrimSpace(src), "---") || strings.Contains(src, "%%{") || strings.Contains(src, "\n---\n") {
		// Preserve source line numbers while skipping metadata and init directives.
		lines := strings.Split(src, "\n")
		metadata, init, started := false, false, false
		for i, line := range lines {
			s := strings.TrimSpace(line)
			if !started && s == "---" {
				metadata = !metadata
				lines[i] = ""
				continue
			}
			if metadata {
				lines[i] = ""
				continue
			}
			if init || strings.HasPrefix(s, "%%{") {
				init = !strings.HasSuffix(s, "}%%")
				lines[i] = ""
				continue
			}
			if s != "" && !strings.HasPrefix(s, "%%") {
				started = true
			}
		}
		if metadata || init {
			return nil, fmt.Errorf("unclosed Mermaid metadata")
		}
		src = strings.Join(lines, "\n")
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
			return parseFlow(src, warn)
		case "xychart", "xychart-beta":
			return parseXY(src)
		case "erDiagram":
			return parseER(src)
		case "mindmap":
			return parseMindmap(src)
		case "classDiagram", "stateDiagram", "stateDiagram-v2":
			return parseUML(src)
		case "sequenceDiagram":
			return parseSequence(src)
		case "pie":
			return parsePie(src)
		case "gantt":
			return parseGantt(src)
		default:
			return nil, fmt.Errorf("unsupported Mermaid diagram %q", fields[0])
		}
	}
	return nil, fmt.Errorf("missing Mermaid declaration")
}
