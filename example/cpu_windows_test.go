package example_test

import (
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func processCPU(t *testing.T) time.Duration {
	t.Helper()
	handle, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatal(err)
	}
	var created, exited, kernel, user syscall.Filetime
	if err := syscall.GetProcessTimes(handle, &created, &exited, &kernel, &user); err != nil {
		t.Fatal(err)
	}
	// CPU durations are in 100 ns ticks, not absolute timestamps.
	// CPU 时长以 100 纳秒为单位，不是绝对时间戳。
	ticks := func(ft syscall.Filetime) uint64 { return uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime) }
	return time.Duration(ticks(kernel)+ticks(user)) * 100 * time.Nanosecond
}

func workingSetReader(t *testing.T) func() (uint64, error) {
	t.Helper()
	handle, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatal(err)
	}
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")
	if err := proc.Find(); err != nil {
		t.Fatal(err)
	}
	// PROCESS_MEMORY_COUNTERS uses pointer-sized SIZE_T fields.
	var counters struct {
		size, pageFaults           uint32
		peakWorkingSet, workingSet uintptr
		quotaAndPagefile           [6]uintptr
	}
	counters.size = uint32(unsafe.Sizeof(counters))
	return func() (uint64, error) {
		ok, _, err := proc.Call(uintptr(handle), uintptr(unsafe.Pointer(&counters)), uintptr(counters.size))
		if ok == 0 {
			return 0, err
		}
		return uint64(counters.workingSet), nil
	}
}
