package exactwalkers_test

import (
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/exactwalkers"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"testing"
)

func TestExactWalkers(t *testing.T) {
	weights := []uint64{10, 20, 30, 40, 50}
	k := 3
	src := mwc.New(42)
	s := exactwalkers.New(k, weights, src)

	if s == nil {
		t.Fatal("Failed to create ExactWalkers sampler")
	}

	for i := 0; i < 100; i++ {
		samples := s.Draw()
		if len(samples) != k {
			t.Errorf("Expected sample size %d, got %d", k, len(samples))
		}

		// Check uniqueness and bounds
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

func TestExactWalkersEmpty(t *testing.T) {
	src := mwc.New(42)
	if exactwalkers.New(0, []uint64{1}, src) != nil {
		t.Error("New with k=0 should return nil")
	}
	if exactwalkers.New(1, nil, src) != nil {
		t.Error("New with nil weights should return nil")
	}
	if exactwalkers.New(5, []uint64{10, 20, 30}, src) != nil {
		t.Error("New with k > n should return nil")
	}
}
