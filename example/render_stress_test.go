package example_test

import (
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/latex"
)

// TestRenderStress measures layout and bitmap drawing without encoding or disk output.
//
// 测量排版和位图绘制，不含编码和写盘。
func TestRenderStress(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping 100 renders in short mode")
	}
	const rounds = 100
	const width = 1200
	const mib = 1 << 20
	src, err := os.ReadFile("stress.md")
	if err != nil {
		t.Fatal(err)
	}
	r, err := gmd.New(gmd.Options{Extensions: []gmd.Extension{latex.New()}, Width: width, Strict: true})
	if err != nil {
		t.Fatal(err)
	}

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	cpuStart := processCPU(t)
	start := time.Now()
	var height int
	for i := 1; i <= rounds; i++ {
		img, err := r.Render(src)
		if err != nil {
			t.Fatalf("render %d: %v", i, err)
		}
		bounds := img.Bounds()
		if i == 1 {
			height = bounds.Dy()
		}
		if bounds.Empty() || bounds.Dx() != width || bounds.Dy() != height {
			t.Fatalf("render %d: unexpected bounds %v", i, bounds)
		}
	}
	elapsed := time.Since(start)
	cpu := processCPU(t) - cpuStart
	runtime.ReadMemStats(&after)
	allocated := float64(after.TotalAlloc-before.TotalAlloc) / mib
	t.Logf("绘图 %d 次 (%dx%d)：总耗时 %v，平均 %v/次", rounds, width, height, elapsed, elapsed/rounds)
	if cpuStart >= 0 {
		t.Logf("进程 CPU 时间 %v，平均占用 %.1f%%（单核为 100%%）", cpu, 100*float64(cpu)/float64(elapsed))
	}
	t.Logf("Go 堆 %.2f → %.2f MiB，累计分配 %.2f MiB，平均 %.2f MiB/次，GC %d 次", float64(before.HeapAlloc)/mib, float64(after.HeapAlloc)/mib, allocated, allocated/rounds, after.NumGC-before.NumGC)
}
