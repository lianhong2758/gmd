package example_test

import (
	"os"
	"runtime"
	"runtime/metrics"
	"testing"
	"time"

	"github.com/lianhong2758/gmd"
	"github.com/lianhong2758/gmd/extension/latex"
	"github.com/lianhong2758/gmd/extension/mermaid"
)

func allExtensions() []gmd.Extension {
	return []gmd.Extension{latex.New(), mermaid.New()}
}

type memoryPeak struct {
	heap, workingSet uint64
	samples          int
	err              error
}

// Sample current values because both test cases share the same process.
// 每组独立采样，避免混入上一组的历史峰值。短于采样间隔的峰值可能漏掉。
func trackMemory(t *testing.T) func() memoryPeak {
	t.Helper()
	workingSet := workingSetReader(t)
	heap := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	var peak memoryPeak
	sample := func() {
		metrics.Read(heap)
		peak.heap = max(peak.heap, heap[0].Value.Uint64())
		peak.samples++
		if workingSet != nil && peak.err == nil {
			var current uint64
			current, peak.err = workingSet()
			peak.workingSet = max(peak.workingSet, current)
		}
	}
	sample()
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(2 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				sample()
			case <-stop:
				sample()
				return
			}
		}
	}()
	finish := func() memoryPeak {
		select {
		case <-done:
		default:
			close(stop)
			<-done
		}
		return peak
	}
	t.Cleanup(func() { finish() })
	return finish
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
	measure := func(name string, extensions []gmd.Extension) stressResult {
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
		stopMemory := trackMemory(t)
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
		peak := stopMemory()
		runtime.ReadMemStats(&after)
		peak.heap = max(peak.heap, before.HeapAlloc, after.HeapAlloc)
		allocated := float64(after.TotalAlloc-before.TotalAlloc) / mib
		t.Logf("%s %d 次 %dx%d，总耗时 %v，平均 %v/次，%.2f ms/百万像素", name, rounds, width, bounds.Dy(), elapsed, elapsed/rounds, elapsed.Seconds()*1e9/float64(rounds*width*bounds.Dy()))
		t.Logf("%s CPU %v（单核 %.1f%%），堆 %.2f → %.2f MiB，累计分配 %.2f MiB，平均 %.2f MiB/次，GC %d 次", name, cpu, 100*cpu.Seconds()/elapsed.Seconds(), float64(before.HeapAlloc)/mib, float64(after.HeapAlloc)/mib, allocated, allocated/rounds, after.NumGC-before.NumGC)
		t.Logf("%s Go 堆采样峰值 %.2f MiB（每 2 ms 采样，含首尾共 %d 次）", name, float64(peak.heap)/mib, peak.samples)
		if peak.err != nil {
			t.Fatalf("读取进程工作集失败: %v", peak.err)
		}
		if peak.workingSet > 0 {
			t.Logf("%s 进程工作集采样峰值 %.2f MiB", name, float64(peak.workingSet)/mib)
		}
		return stressResult{
			elapsed: elapsed.Seconds(), cpu: cpu.Seconds(), allocated: allocated,
			height: bounds.Dy(), peak: peak, gc: after.NumGC - before.NumGC,
			heapStart: float64(before.HeapAlloc) / mib, heapEnd: float64(after.HeapAlloc) / mib,
		}
	}
	off := measure("无扩展", nil)
	on := measure("全扩展", allExtensions())
	t.Logf("全扩展相对无扩展，耗时 %+.1f%%，分配 %+.1f%%，像素 %+.1f%%", 100*(on.elapsed/off.elapsed-1), 100*(on.allocated/off.allocated-1), 100*(float64(on.height)/float64(off.height)-1))
	t.Logf("全扩展相对无扩展，Go 堆采样峰值 %+.1f%%", 100*(float64(on.peak.heap)/float64(off.peak.heap)-1))
	if off.peak.workingSet > 0 && on.peak.workingSet > 0 {
		t.Logf("全扩展相对无扩展，进程工作集采样峰值 %+.1f%%", 100*(float64(on.peak.workingSet)/float64(off.peak.workingSet)-1))
	}
	// Generate the reports only after both timed runs and memory sampling finish.
	writeStressReports(t, width, rounds, off, on)
}
