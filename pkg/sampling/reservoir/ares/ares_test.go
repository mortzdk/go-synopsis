package ares_test

import (
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/ares"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"math"
	"testing"
)

func TestARes(t *testing.T) {
	k := 10
	src := mwc.New(42)
	s := ares.New[int](k, src)

	if s == nil {
		t.Fatal("Failed to create A-Res sampler")
	}

	for i := 0; i < 100; i++ {
		s.Update(i, 1.0) // Uniform weights for basic test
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

// TestARes_WeightedProbability verifies A-Res's key = u^(1/w) selection rule
// (Efraimidis-Spirakis) produces first-order inclusion probabilities
// proportional to weight, mirroring aexpj's TestAExpJ_WeightedProbability.
func TestARes_WeightedProbability(t *testing.T) {
	rng := mwc.New(54321)
	k := 1
	iterations := 100000

	weights := []float64{10.0, 30.0, 60.0}
	counts := make([]int, len(weights))

	for i := 0; i < iterations; i++ {
		sampler := ares.New[int](k, rng)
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

func TestAResEmpty(t *testing.T) {
	src := mwc.New(42)
	if ares.New[int](0, src) != nil {
		t.Error("New with k=0 should return nil")
	}
}
