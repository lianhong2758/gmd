package example_test

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/latex"
	"github.com/lianhong2758/gmd/extension/mermaid"
)

func allExtensions() []gmd.Extension {
	return []gmd.Extension{latex.New(), mermaid.New()}
}

// Measure layout and rasterization after warm-up, excluding encoding and file output.
// 预热后测量排版和位图绘制，不含编码和写盘。
func TestRenderStress(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping two sets of 100 renders")
	}
	const rounds, width, mib = 100, 1200, 1 << 20
	src, err := os.ReadFile("stress.md")
	if err != nil {
		t.Fatal(err)
	}
	type result struct {
		elapsed   time.Duration
		allocated float64
		height    int
	}
	measure := func(name string, extensions []gmd.Extension) result {
		t.Helper()
		r, err := gmd.New(gmd.Options{Width: width, Strict: true, Extensions: extensions})
		if err != nil {
			t.Fatal(err)
		}
		warm, err := r.Render(src)
		if err != nil {
			t.Fatalf("%s warm-up: %v", name, err)
		}
		bounds := warm.Bounds()
		if bounds.Empty() || bounds.Dx() != width {
			t.Fatalf("%s: %v", name, bounds)
		}
		var before, after runtime.MemStats
		runtime.GC()
		runtime.ReadMemStats(&before)
		cpuStart := processCPU(t)
		start := time.Now()
		for i := 1; i <= rounds; i++ {
			img, err := r.Render(src)
			if err != nil {
				t.Fatalf("%s render %d: %v", name, i, err)
			}
			if img.Bounds() != bounds {
				t.Fatalf("%s render %d: %v, want %v", name, i, img.Bounds(), bounds)
			}
		}
		elapsed := time.Since(start)
		cpu := processCPU(t) - cpuStart
		runtime.ReadMemStats(&after)
		allocated := float64(after.TotalAlloc-before.TotalAlloc) / mib
		t.Logf("%s %d 次 %dx%d，总耗时 %v，平均 %v/次，%.2f ms/百万像素", name, rounds, width, bounds.Dy(), elapsed, elapsed/rounds, elapsed.Seconds()*1e9/float64(rounds*width*bounds.Dy()))
		t.Logf("%s CPU %v（单核 %.1f%%），堆 %.2f → %.2f MiB，累计分配 %.2f MiB，平均 %.2f MiB/次，GC %d 次", name, cpu, 100*cpu.Seconds()/elapsed.Seconds(), float64(before.HeapAlloc)/mib, float64(after.HeapAlloc)/mib, allocated, allocated/rounds, after.NumGC-before.NumGC)
		return result{elapsed, allocated, bounds.Dy()}
	}
	off := measure("无扩展", nil)
	on := measure("全扩展", allExtensions())
	t.Logf("全扩展相对无扩展，耗时 %+.1f%%，分配 %+.1f%%，像素 %+.1f%%", 100*(on.elapsed.Seconds()/off.elapsed.Seconds()-1), 100*(on.allocated/off.allocated-1), 100*(float64(on.height)/float64(off.height)-1))
}
