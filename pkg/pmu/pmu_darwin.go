//go:build darwin

package pmu

import (
	"fmt"
	"os"
	"sync"
)

var warnOnce sync.Once

func startProfiler() Profiler {
	warnOnce.Do(func() {
		fmt.Fprintln(os.Stderr, "pmu warning: PMU hardware counters are not supported on macOS. PMU metrics will be disabled.")
	})
	return &noopProfiler{}
}
