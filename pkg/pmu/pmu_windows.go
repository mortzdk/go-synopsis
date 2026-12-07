//go:build windows

package pmu

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"unsafe"
)

var (
	kernel32              = syscall.NewLazyDLL("kernel32.dll")
	procQueryProcessCycle = kernel32.NewProc("QueryProcessCycleTime")

	warnOnce   sync.Once
	hasPerfErr atomic.Bool
)

type windowsProfiler struct {
	startCycles uint64
}

func startProfiler() Profiler {
	if hasPerfErr.Load() {
		return &noopProfiler{}
	}

	var cycles uint64
	r1, _, err := procQueryProcessCycle.Call(
		uintptr(syscall.Handle(^uintptr(0))), // GetCurrentProcess pseudo-handle: -1
		uintptr(unsafe.Pointer(&cycles)),
	)
	if r1 == 0 {
		warnOnce.Do(func() {
			fmt.Fprintf(os.Stderr, "pmu warning: QueryProcessCycleTime failed: %v. PMU metrics will be disabled.\n", err)
			hasPerfErr.Store(true)
		})
		return &noopProfiler{}
	}

	return &windowsProfiler{
		startCycles: cycles,
	}
}

func (p *windowsProfiler) Stop(b *testing.B) {
	if p == nil {
		return
	}

	var cycles uint64
	r1, _, _ := procQueryProcessCycle.Call(
		uintptr(syscall.Handle(^uintptr(0))),
		uintptr(unsafe.Pointer(&cycles)),
	)
	if r1 == 0 {
		return
	}

	if cycles > p.startCycles {
		diff := cycles - p.startCycles
		if b.N > 0 {
			b.ReportMetric(float64(diff)/float64(b.N), "cycles/op")
		}
	}
}
