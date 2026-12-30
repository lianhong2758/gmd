package example_test

import (
	"bytes"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lianhong2758/gmd"
	markfont "github.com/lianhong2758/gmd/font"
)

var updatePerformance = flag.Bool("update-performance", false, "copy stress test SVG reports to docs")

type stressResult struct {
	elapsed, cpu, allocated, heapStart, heapEnd float64
	height                                      int
	gc                                          uint32
	peak                                        memoryPeak
}

func writeStressReports(t *testing.T, width, rounds int, off, on stressResult) {
	t.Helper()
	dir := filepath.Join("..", "output")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	font, _ := markfont.LoadFirstWindowsFont("msyh.ttc", "simsun.ttc")
	if path := os.Getenv("GMD_REPORT_FONT"); path != "" {
		var err error
		font, err = os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"performance.en.svg", "performance.svg"} {
		zh := name == "performance.svg" && len(font) > 0
		var body []byte
		if zh {
			body = font
		}
		theme, err := gmd.Preset("white")
		if err != nil {
			t.Fatal(err)
		}
		theme.BaseFontSize, theme.CellPadding, theme.Padding = 19, 8, 32
		theme.BaseLineHeight, theme.BlockGap = 1.34, 18
		theme.Text, theme.Background = "#172f49", "#ffffff"
		theme.TableHeader, theme.TableStripe, theme.TableBorder = "#dcebf8", "#f3f7fb", "#e1eaf2"
		theme.HeadingScale[1] = 1.85
		md, chart := stressMarkdown(width, rounds, off, on, zh)
		r, err := gmd.New(gmd.Options{Width: 1024, Font: body, Theme: &theme, Strict: true, Extensions: []gmd.Extension{chart}})
		if err != nil {
			t.Fatal(err)
		}
		doc, err := r.Layout([]byte(md))
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err = doc.WriteSVG(&buf); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, name)
		if err = os.WriteFile(path, buf.Bytes(), 0644); err != nil {
			t.Fatal(err)
		}
		t.Logf("SVG: %s", path)
		if *updatePerformance {
			if !zh && name == "performance.svg" {
				t.Log("Set GMD_REPORT_FONT to update the Chinese report; leaving docs/performance.svg unchanged")
				continue
			}
			if err = os.WriteFile(filepath.Join("..", "docs", name), buf.Bytes(), 0644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func stressMarkdown(width, rounds int, a, b stressResult, zh bool) (string, changeChart) {
	tr := func(cn, en string) string {
		if zh {
			return cn
		}
		return en
	}
	var table, doc strings.Builder
	chart := changeChart{
		title: tr("启用 LaTeX 和 Mermaid 后的变化幅度", "Change with LaTeX and Mermaid enabled"),
		up:    tr("增加", "Increase"), down: tr("减少", "Decrease"),
	}
	fmt.Fprintf(&table, "| %s | %s | LaTeX + Mermaid | %s |\n|:---|---:|---:|---:|\n", tr("性能指标", "Metric"), tr("关闭扩展", "Extensions off"), tr("变化", "Change"))
	row := func(label, x, y, delta string) { fmt.Fprintf(&table, "| %s | %s | %s | %s |\n", label, x, y, delta) }
	metric := func(label, format string, x, y float64, plot bool) {
		delta := "-"
		if x > 0 {
			pct := 100 * (y/x - 1)
			delta = fmt.Sprintf("%+.1f%%", pct)
			if plot {
				chart.rows = append(chart.rows, changeBar{label, pct})
			}
		}
		row(label, fmt.Sprintf(format, x), fmt.Sprintf(format, y), delta)
	}
	n := float64(rounds)
	const mib = 1 << 20
	metric(tr("输出像素", "Pixels"), fmt.Sprintf("%d x %%.0f", width), float64(a.height), float64(b.height), true)
	metric(tr("平均耗时", "Time per render"), "%.2f ms", a.elapsed*1000/n, b.elapsed*1000/n, true)
	perMP := func(r stressResult) float64 { return r.elapsed * 1e9 / n / float64(width*r.height) }
	metric(tr("每百万像素耗时", "Time per megapixel"), "%.2f ms", perMP(a), perMP(b), true)
	metric(tr("总耗时", "Elapsed time"), "%.3f s", a.elapsed, b.elapsed, false)
	metric(tr("进程 CPU 时间", "CPU time"), "%.3f s", a.cpu, b.cpu, false)
	usage := func(r stressResult) float64 { return 100 * r.cpu / r.elapsed }
	row(tr("CPU 占用", "CPU usage"), fmt.Sprintf("%.1f%%", usage(a)), fmt.Sprintf("%.1f%%", usage(b)), fmt.Sprintf("%+.1f %s", usage(b)-usage(a), tr("个百分点", "pp")))
	metric(tr("每次分配量", "Allocation per render"), "%.2f MiB", a.allocated/n, b.allocated/n, true)
	metric(tr("累计分配量", "Total allocation"), "%.2f MiB", a.allocated, b.allocated, false)
	metric(tr("起始堆占用", "Initial heap"), "%.2f MiB", a.heapStart, b.heapStart, false)
	metric(tr("结束堆占用", "Final heap"), "%.2f MiB", a.heapEnd, b.heapEnd, false)
	metric(tr("Go 堆峰值", "Peak Go heap"), "%.2f MiB", float64(a.peak.heap)/mib, float64(b.peak.heap)/mib, true)
	if a.peak.workingSet > 0 && b.peak.workingSet > 0 {
		metric(tr("工作集峰值", "Peak working set"), "%.2f MiB", float64(a.peak.workingSet)/mib, float64(b.peak.workingSet)/mib, true)
	}
	metric(tr("垃圾回收次数", "GC cycles"), "%.0f", float64(a.gc), float64(b.gc), false)
	metric(tr("内存采样次数", "Memory samples"), "%.0f", float64(a.peak.samples), float64(b.peak.samples), false)
	fmt.Fprintf(&doc, "## %s\n\n", tr("Markdown 渲染压力测试", "Markdown rendering benchmark"))
	fmt.Fprintf(&doc, "%s/%s · %s · stress.md · ", runtime.GOOS, runtime.GOARCH, runtime.Version())
	fmt.Fprintf(&doc, tr("每组预热 1 次，计时 %d 次", "1 warm-up + %d timed renders per run"), rounds)
	doc.WriteString("\n\n~~~changes\n~~~\n\n")
	doc.WriteString(table.String())
	doc.WriteString(tr("\n仅测排版与位图绘制，不含编码和写盘。CPU 单核为 100%，内存每 2 ms 采样一次。", "\nLayout and rasterization only. One CPU core = 100%. Memory sampled every 2 ms."))
	return doc.String(), chart
}

// The chart is a report-local gmd fence. Every bar starts at the same origin;
// length encodes magnitude, while the label and color preserve direction.
type changeBar struct {
	label string
	pct   float64
}
type changeChart struct {
	title, up, down string
	rows            []changeBar
}

func (changeChart) Name() string        { return "changes" }
func (changeChart) Languages() []string { return []string{"changes"} }
func (c changeChart) Render(ctx *gmd.RenderContext, _ string) (*gmd.Block, error) {
	const blue, teal = "#2064bb", "#087b72"
	w := ctx.Width
	h := float64(len(c.rows))*44 + 88
	b := ctx.NewBlock(w, h)
	rect := func(x, y, width, height, r float64, color string) {
		b.DrawRect(gmd.Rect{X: x, Y: y, Width: width, Height: height, Radius: r, Color: color})
	}
	rect(0, 0, w, h, 14, "#f1f6fc")
	b.DrawText(24, 18, c.title, 22, ctx.Theme.Text)
	x := w - 24
	for i, label := range []string{c.down, c.up} {
		color := []string{teal, blue}[i]
		tw, _ := ctx.MeasureText(label, 18)
		x -= tw
		b.DrawText(x, 21, label, 18, color)
		rect(x-21, 27, 12, 12, 6, color)
		x -= 48
	}
	rect(24, 60, w-48, 1, 0, "#d8e4ef")
	left, limit := 0., 1.
	for _, row := range c.rows {
		tw, _ := ctx.MeasureText(row.label, 19)
		left = max(left, tw+56)
		limit = max(limit, math.Abs(row.pct))
	}
	limit = math.Ceil(limit)
	span := w - left - 138
	for i, row := range c.rows {
		y := 76 + 44*float64(i)
		ink := blue
		if row.pct < 0 {
			ink = teal
		}
		b.DrawText(24, y, row.label, 19, ctx.Theme.Text)
		rect(left, y+4, span, 17, 8, "#dfe9f3")
		rect(left, y+4, span*math.Abs(row.pct)/limit, 17, 8, ink)
		value := fmt.Sprintf("%+.1f%%", row.pct)
		tw, _ := ctx.MeasureText(value, 20)
		b.DrawText(w-24-tw, y, value, 20, ink)
	}
	return b, nil
}
