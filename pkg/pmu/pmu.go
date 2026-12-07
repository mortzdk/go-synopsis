package pmu

import "testing"

// Profiler represents a PMU hardware counter session.
type Profiler interface {
	Stop(b *testing.B)
}

// noopProfiler is a fallback profiler that does nothing.
type noopProfiler struct{}

// Stop is a no-op.
func (p *noopProfiler) Stop(b *testing.B) {}

// Start starts collecting hardware counter metrics for the current goroutine.
func Start() Profiler {
	return startProfiler()
}
