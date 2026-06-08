package systematic_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/systematic"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestSystematic(t *testing.T) {
	weights := []float64{0.1, 0.5, 0.9, 0.2, 0.8}
	src := mwc.New(42)
	s := systematic.New(3, weights, src)

	if s == nil {
		t.Fatal("Failed to create Systematic sampler")
	}

	for i := 0; i < 100; i++ {
		samples := s.Draw()
		if len(samples) != 3 {
			t.Errorf("Expected sample size 3, got %d", len(samples))
		}

		// Ensure uniqueness and valid bounds
		seen := make(map[uint64]bool)
		for _, val := range samples {
			if val >= uint64(len(weights)) {
				t.Errorf("Sampled value %d out of bounds", val)
			}
			if seen[val] {
				t.Errorf("Duplicate sampled value %d", val)
			}
			seen[val] = true
		}
	}

	if s.Space() == 0 {
		t.Error("Space returned 0")
	}
}

func TestSystematicEmpty(t *testing.T) {
	src := mwc.New(42)
	if systematic.New(3, nil, src) != nil {
		t.Error("New with empty weights should return nil")
	}
	if systematic.New(0, []float64{1.0}, src) != nil {
		t.Error("New with k <= 0 should return nil")
	}
	if systematic.New(2, []float64{1.0}, src) != nil {
		t.Error("New with k > n should return nil")
	}
}
