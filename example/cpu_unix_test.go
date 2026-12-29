//go:build unix

package example_test

import (
	"syscall"
	"testing"
	"time"
)

func processCPU(t *testing.T) time.Duration {
	t.Helper()
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		t.Fatal(err)
	}
	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

// Getrusage reports a lifetime high-water mark, not a per-case working set.
func workingSetReader(*testing.T) func() (uint64, error) { return nil }
