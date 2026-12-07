package pmu_test

import (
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
