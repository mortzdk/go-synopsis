package reservoir

import (
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
	"testing"
)

func TestReservoirAlgorithms(t *testing.T) {
	k := 10
	src := xorshift.New(42)

	samplers := []struct {
		name string
		s    Sampler[int]
	}{
		{"AlgorithmR", NewAlgorithmR[int](k, src)},
		{"AlgorithmL", NewAlgorithmL[int](k, src)},
	}

	for _, ts := range samplers {
		t.Run(ts.name, func(t *testing.T) {
			s := ts.s
			// Stream 100 elements
			for i := 0; i < 100; i++ {
				s.Update(i)
			}

			sample := s.Sample()
			if len(sample) != k {
				t.Errorf("Expected sample size %d, got %d", k, len(sample))
			}

			// Verify all elements are within the original stream range
			for _, val := range sample {
				if val < 0 || val >= 100 {
					t.Errorf("Sampled value %d out of stream range [0, 100)", val)
				}
			}

			// Test Reset
			s.Reset()
			if len(s.Sample()) != 0 {
				t.Error("Reservoir not empty after reset")
			}
		})
	}
}

func TestReservoirEmpty(t *testing.T) {
	src := xorshift.New(42)
	if NewAlgorithmR[int](0, src) != nil {
		t.Error("NewAlgorithmR with k=0 should return nil")
	}
	if NewAlgorithmL[int](0, src) != nil {
		t.Error("NewAlgorithmL with k=0 should return nil")
	}
}
