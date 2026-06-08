package exact_test

import (
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/exact"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"testing"
)

func TestExact(t *testing.T) {
	weights := []float64{10, 20, 30, 40, 50}
	k := 3
	src := mwc.New(42)
	s := exact.New(k, weights, src)

	if s == nil {
		t.Fatal("Failed to create Exact sampler")
	}

	for i := 0; i < 100; i++ {
		samples := s.Draw()
		if len(samples) != k {
			t.Errorf("Expected sample size %d, got %d", k, len(samples))
		}

		seen := make(map[uint64]bool)
		for _, val := range samples {
			if val >= uint64(len(weights)) {
				t.Errorf("Sampled value %d out of bounds", val)
			}
			if seen[val] {
				t.Errorf("Duplicate sample %d", val)
			}
			seen[val] = true
		}
	}

	if s.Space() == 0 {
		t.Error("Space returned 0")
	}
}

func TestExactEmpty(t *testing.T) {
	src := mwc.New(42)
	if exact.New(0, []float64{1}, src) != nil {
		t.Error("New with k=0 should return nil")
	}
	if exact.New(1, nil, src) != nil {
		t.Error("New with nil weights should return nil")
	}
	if exact.New(5, []float64{1, 2}, src) != nil {
		t.Error("New with k > n should return nil")
	}
}
