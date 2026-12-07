package pmu_test

import (
	"sync"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/pmu"
)

func TestPMUStartStop(t *testing.T) {
	// Verify that calling Start and Stop doesn't panic
	testing.Benchmark(func(b *testing.B) {
		p := pmu.Start()
		p.Stop(b)
	})
}

// TestPMUConcurrentStartNoRace guards against a data race regression: the
// platform-specific hasPerfErr flag that disables PMU counters after the
// first failure must be safe to read and write from multiple goroutines
// calling Start() concurrently. Run with -race to verify.
func TestPMUConcurrentStartNoRace(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			testing.Benchmark(func(b *testing.B) {
				p := pmu.Start()
				p.Stop(b)
			})
		}()
	}
	wg.Wait()
}
