//go:build !linux && !windows && !darwin

package pmu

func startProfiler() Profiler {
	return &noopProfiler{}
}
