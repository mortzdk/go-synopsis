//
// subset_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package subset_test

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/subset"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/binary"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/linear"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/poisson"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/sss"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/uss"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestSubsetSamplers_EdgeCases(t *testing.T) {
	rng := mwc.New(12345)

	if linear.New(nil, rng) != nil {
		t.Errorf("Linear New(nil) should be nil")
	}
	if binary.New(nil, rng) != nil {
		t.Errorf("Binary New(nil) should be nil")
	}
	if sss.New(nil, rng) != nil {
		t.Errorf("SSS New(nil) should be nil")
	}
	if uss.New(nil, rng) != nil {
		t.Errorf("USS New(nil) should be nil")
	}
	if poisson.New(nil, rng) != nil {
		t.Errorf("Poisson New(nil) should be nil")
	}
}

func TestBernoulliSubsetSamplers_Correctness(t *testing.T) {
	rng := mwc.New(98765)
	weights := []float64{0.1, 0.5, 0.9, 0.0, 1.0}
	n := len(weights)
	iterations := 100000

	samplers := []struct {
		name    string
		sampler subset.Sampler
	}{
		{"Linear", linear.New(weights, rng)},
		{"Binary", binary.New(weights, rng)},
		{"SSS", sss.New(weights, rng)},
		{"USS", uss.New(weights, rng)},
		{"Poisson", poisson.New(weights, rng)},
	}

	for _, tc := range samplers {
		t.Run(tc.name, func(t *testing.T) {
			counts := make([]int, n)
			for i := 0; i < iterations; i++ {
				drawn := tc.sampler.Draw()
				// Verify indices are valid
				for _, idx := range drawn {
					if idx >= uint64(n) {
						t.Fatalf("Sampled index out of bounds: %d", idx)
					}
					counts[idx]++
				}
			}

			// Validate statistical accuracy
			maxErr := 0.0
			for i, w := range weights {
				empProb := float64(counts[i]) / float64(iterations)
				err := math.Abs(empProb - w)
				if err > maxErr {
					maxErr = err
				}
			}

			tolerance := 0.01
			if tc.name == "Poisson" {
				tolerance = 0.30 // Poisson is an approximate Bernoulli sampler
			}
			if maxErr > tolerance {
				t.Errorf("Max error %.6f exceeded tolerance %.6f for %s", maxErr, tolerance, tc.name)
			}
		})
	}
}

func TestSubsetSamplers_LargeDataset(t *testing.T) {
	rng := mwc.New(12345)
	n := 1000

	// Generate random float weights
	weightsF := make([]float64, n)
	for i := 0; i < n; i++ {
		weightsF[i] = float64(i+1) / float64(n)
	}

	// Test Bernoulli samplers
	samplersB := []struct {
		name    string
		sampler subset.Sampler
	}{
		{"Linear", linear.New(weightsF, rng)},
		{"Binary", binary.New(weightsF, rng)},
		{"SSS", sss.New(weightsF, rng)},
		{"USS", uss.New(weightsF, rng)},
		{"Poisson", poisson.New(weightsF, rng)},
	}

	for _, tc := range samplersB {
		drawn := tc.sampler.Draw()
		// Verify all indices are valid
		for _, idx := range drawn {
			if idx >= uint64(n) {
				t.Errorf("%s drawn invalid index: %d", tc.name, idx)
			}
		}
	}
}
