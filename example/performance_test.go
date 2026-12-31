package example_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/echarts"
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
		md, err := stressMarkdown(width, rounds, off, on, zh)
		if err != nil {
			t.Fatal(err)
		}
		r, err := gmd.New(gmd.Options{Width: 1024, Font: body, Theme: &theme, Strict: true, Extensions: []gmd.Extension{echarts.New()}})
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

func stressMarkdown(width, rounds int, a, b stressResult, zh bool) (string, error) {
	tr := func(cn, en string) string {
		if zh {
			return cn
		}
		return en
	}
	var table, doc strings.Builder
	type option = map[string]any
	names := [2]string{tr("关闭扩展", "Extensions off"), "LaTeX + Mermaid"}
	colors := [2]string{"#2064bb", "#087b72"}
	var grids, xAxes, yAxes, series []option
	fmt.Fprintf(&table, "| %s | %s | LaTeX + Mermaid | %s |\n|:---|---:|---:|---:|\n", tr("性能指标", "Metric"), tr("关闭扩展", "Extensions off"), tr("变化", "Change"))
	row := func(label, x, y, delta string) { fmt.Fprintf(&table, "| %s | %s | %s | %s |\n", label, x, y, delta) }
	metric := func(label, format string, x, y float64, plot bool) {
		delta := "-"
		if x > 0 {
			pct := 100 * (y/x - 1)
			delta = fmt.Sprintf("%+.1f%%", pct)
		}
		values := [2]string{fmt.Sprintf(format, x), fmt.Sprintf(format, y)}
		if plot {
			// Every pair starts at zero and shares a scale for this metric only.
			i := len(grids)
			grids = append(grids, option{"top": 80 + i*72, "height": 64, "left": 205, "right": 174})
			xAxes = append(xAxes, option{
				"gridIndex": i, "type": "value", "show": false, "min": 0, "max": max(1., x, y),
			})
			yAxes = append(yAxes, option{
				"gridIndex": i, "type": "category", "data": []string{label},
				"axisLine": option{"show": false}, "axisTick": option{"show": false},
				"axisLabel": option{"fontSize": 17, "color": "#172f49"},
			})
			for j, value := range [2]float64{x, y} {
				series = append(series, option{
					"type": "bar", "name": names[j], "data": []float64{value},
					"xAxisIndex": i, "yAxisIndex": i,
					"barWidth": 19, "barGap": "35%", "showBackground": true,
					"backgroundStyle": option{"color": "#e2ebf5", "borderRadius": 5},
					"itemStyle":       option{"color": colors[j], "borderRadius": 5},
					"label": option{
						"show": true, "position": "right", "formatter": values[j],
						"fontSize": 16, "color": "#172f49",
					},
				})
			}
		}
		row(label, values[0], values[1], delta)
	}
	n := float64(rounds)
	const mib = 1 << 20
	metric(tr("输出像素", "Pixels"), fmt.Sprintf("%d × %%.0f px", width), float64(a.height), float64(b.height), true)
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
	config, err := json.Marshal(option{
		"backgroundColor": "#f4f8fd",
		"title": option{
			"text": tr("实测值对比", "Measured values"), "left": 24, "top": 18,
			"subtext": tr("每项指标独立刻度，仅比较同组条形长度", "Each metric has its own scale. Compare bars within a pair."),
		},
		"legend": option{"left": "right", "top": 28, "textStyle": option{"fontSize": 16}},
		"grid":   grids, "xAxis": xAxes, "yAxis": yAxes, "series": series,
	})
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&doc, "\n\n~~~echarts\n%s\n~~~\n\n", config)
	doc.WriteString(table.String())
	doc.WriteString(tr("\n仅测排版与位图绘制，不含编码和写盘。CPU 单核为 100%，内存每 2 ms 采样一次。", "\nLayout and rasterization only. One CPU core = 100%. Memory sampled every 2 ms."))
	return doc.String(), nil
}
