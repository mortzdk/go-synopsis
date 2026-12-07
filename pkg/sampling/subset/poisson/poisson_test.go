package poisson_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/poisson"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestPoisson(t *testing.T) {
	weights := []float64{0.1, 0.5, 0.9, 0.2, 0.8}
	src := mwc.New(42)
	s := poisson.New(weights, src)

	if s == nil {
		t.Fatal("Failed to create Poisson sampler")
	}

	for i := 0; i < 100; i++ {
		samples := s.Draw()
		// Ensure valid bounds
		for _, val := range samples {
			if val >= uint64(len(weights)) {
				t.Errorf("Sampled value %d out of bounds", val)
			}
		}
	}

	if s.Space() == 0 {
		t.Error("Space returned 0")
	}
}

func TestPoissonEmpty(t *testing.T) {
	src := mwc.New(42)
	if poisson.New(nil, src) != nil {
		t.Error("New with empty weights should return nil")
	}
}

// TestPoissonTinyWeightsNoPanic reproduces a nil-pointer panic: when every
// weight is small enough that scaling to uint64 (for the alias method)
// underflows to 0, walkers.New returns nil even though lambda (computed from
// the original float64 weights) is still positive. Draw must fall back to
// linear Bernoulli trials in that case instead of dereferencing the nil
// *walkers.Walkers.
func TestPoissonTinyWeightsNoPanic(t *testing.T) {
	const n = 100000
	weights := make([]float64, n)
	for i := range weights {
		weights[i] = 5e-10
	}

	src := mwc.New(42)
	s := poisson.New(weights, src)
	if s == nil {
		t.Fatal("Failed to create Poisson sampler")
	}

	for i := 0; i < 500000; i++ {
		samples := s.Draw()
		for _, val := range samples {
			if val >= uint64(n) {
				t.Errorf("Sampled value %d out of bounds", val)
			}
		}
	}
}
