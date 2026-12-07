//go:build linux

package pmu

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/unix"
)

var (
	warnOnce   sync.Once
	hasPerfErr atomic.Bool
)

type linuxProfiler struct {
	fds []int
}

func startProfiler() Profiler {
	if hasPerfErr.Load() {
		return &noopProfiler{}
	}

	// Lock the goroutine to the current OS thread to track PMU counters accurately.
	runtime.LockOSThread()

	events := []struct {
		typ    uint32
		config uint64
		name   string
	}{
		{unix.PERF_TYPE_HARDWARE, unix.PERF_COUNT_HW_INSTRUCTIONS, "instructions"},
		{unix.PERF_TYPE_HARDWARE, unix.PERF_COUNT_HW_CPU_CYCLES, "cycles"},
		{unix.PERF_TYPE_HARDWARE, unix.PERF_COUNT_HW_CACHE_MISSES, "cache-misses"},
		{unix.PERF_TYPE_HARDWARE, unix.PERF_COUNT_HW_BRANCH_MISSES, "branch-misses"},
	}

	fds := make([]int, 0, len(events))
	for _, ev := range events {
		attr := unix.PerfEventAttr{
			Type:   ev.typ,
			Config: ev.config,
			Bits:   unix.PerfBitDisabled | unix.PerfBitExcludeKernel | unix.PerfBitExcludeHv,
		}
		attr.Size = uint32(unsafe.Sizeof(attr))

		fd, err := unix.PerfEventOpen(&attr, 0, -1, -1, 0)
		if err != nil {
			warnOnce.Do(func() {
				fmt.Fprintf(os.Stderr, "pmu warning: failed to open performance counter %s: %v. PMU metrics will be disabled.\n", ev.name, err)
				hasPerfErr.Store(true)
			})
			runtime.UnlockOSThread()
			for _, openedFd := range fds {
				unix.Close(openedFd)
			}
			return &noopProfiler{}
		}

		// Enable the counter
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), unix.PERF_EVENT_IOC_ENABLE, 0)
		if errno != 0 {
			warnOnce.Do(func() {
				fmt.Fprintf(os.Stderr, "pmu warning: failed to enable performance counter %s: %v. PMU metrics will be disabled.\n", ev.name, errno)
				hasPerfErr.Store(true)
			})
			runtime.UnlockOSThread()
			unix.Close(fd)
			for _, openedFd := range fds {
				unix.Close(openedFd)
			}
			return &noopProfiler{}
		}

		fds = append(fds, fd)
	}

	return &linuxProfiler{fds: fds}
}

func (p *linuxProfiler) Stop(b *testing.B) {
	defer runtime.UnlockOSThread()

	if len(p.fds) == 0 {
		return
	}

	var values [4]uint64
	for i, fd := range p.fds {
		// Disable
		syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), unix.PERF_EVENT_IOC_DISABLE, 0)

		// Read value
		var val uint64
		n, err := unix.Read(fd, (*(*[8]byte)(unsafe.Pointer(&val)))[:])
		if err != nil || n != 8 {
			val = 0
		}
		values[i] = val
		unix.Close(fd)
	}

	if b.N > 0 {
		b.ReportMetric(float64(values[0])/float64(b.N), "instructions/op")
		b.ReportMetric(float64(values[1])/float64(b.N), "cycles/op")
		b.ReportMetric(float64(values[2])/float64(b.N), "cache-misses/op")
		b.ReportMetric(float64(values[3])/float64(b.N), "branch-misses/op")
	}
}
