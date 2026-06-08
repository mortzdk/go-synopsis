//
// varopt_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package varopt_test

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/varopt"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestVaropt_Basic(t *testing.T) {
	k := 10
	src := mwc.New(42)
	s := varopt.New[int](k, src)

	if s == nil {
		t.Fatal("Failed to create VarOpt sampler")
	}

	for i := 0; i < 100; i++ {
		s.Update(i, 1.0)
	}

	sample := s.Draw()
	if len(sample) != k {
		t.Errorf("Expected sample size %d, got %d", k, len(sample))
	}

	for _, val := range sample {
		if val < 0 || val >= 100 {
			t.Errorf("Sampled value %d out of stream range [0, 100)", val)
		}
	}

	s.Reset()
	if len(s.Draw()) != 0 {
		t.Error("Reservoir not empty after reset")
	}
}

func TestVaropt_InvalidInput(t *testing.T) {
	src := mwc.New(42)
	if varopt.New[int](0, src) != nil {
		t.Error("New with k=0 should return nil")
	}
}

func TestVaropt_WeightedProbability(t *testing.T) {
	rng := mwc.New(54321)
	k := 1
	iterations := 100000

	// We have 3 items with weights 10, 30, 60.
	// Probability of selecting item 0 should be 0.1, item 1 is 0.3, item 2 is 0.6.
	weights := []float64{10.0, 30.0, 60.0}
	counts := make([]int, len(weights))

	for i := 0; i < iterations; i++ {
		sampler := varopt.New[int](k, rng)
		for idx, w := range weights {
			sampler.Update(idx, w)
		}
		sample := sampler.Draw()
		if len(sample) != k {
			t.Fatalf("expected 1 element, got %d", len(sample))
		}
		counts[sample[0]]++
	}

	expectedProb := []float64{0.1, 0.3, 0.6}
	tolerance := 0.01

	for idx, expected := range expectedProb {
		empirical := float64(counts[idx]) / float64(iterations)
		diff := math.Abs(empirical - expected)
		if diff > tolerance {
			t.Errorf("item %d empirical prob %.4f diff from expected %.4f is %.4f (greater than tolerance %.4f)",
				idx, empirical, expected, diff, tolerance)
		}
	}
}
