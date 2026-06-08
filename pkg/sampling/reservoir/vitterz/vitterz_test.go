//
// vitterz_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package vitterz_test

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/vitterz"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestAlgorithmZ_Uniformity(t *testing.T) {
	rng := mwc.New(12345)
	k := 10
	n := 100
	iterations := 50000

	counts := make(map[int]int)

	for i := 0; i < iterations; i++ {
		sampler := vitterz.New[int](k, rng)
		for j := 0; j < n; j++ {
			sampler.Update(j)
		}
		sample := sampler.Draw()
		if len(sample) != k {
			t.Fatalf("expected reservoir size %d, got %d", k, len(sample))
		}
		for _, val := range sample {
			counts[val]++
		}
	}

	// For a uniform random sample of size k from n elements,
	// the probability of each element being selected is k / n = 10 / 100 = 0.1.
	expectedProb := float64(k) / float64(n)
	tolerance := 0.01

	for val := 0; val < n; val++ {
		empiricalProb := float64(counts[val]) / float64(iterations)
		diff := math.Abs(empiricalProb - expectedProb)
		if diff > tolerance {
			t.Errorf("element %d empirical prob %.4f diff from expected %.4f is %.4f (greater than tolerance %.4f)",
				val, empiricalProb, expectedProb, diff, tolerance)
		}
	}
}

func TestAlgorithmZ_ResetAndEmpty(t *testing.T) {
	rng := mwc.New(12345)
	sampler := vitterz.New[int](3, rng)
	if sampler == nil {
		t.Fatalf("expected non-nil sampler")
	}

	sampler.Update(1)
	sampler.Update(2)
	if len(sampler.Draw()) != 2 {
		t.Errorf("expected 2 elements, got %d", len(sampler.Draw()))
	}

	sampler.Reset()
	if len(sampler.Draw()) != 0 {
		t.Errorf("expected 0 elements after reset, got %d", len(sampler.Draw()))
	}

	for i := 0; i < 100; i++ {
		sampler.Update(i)
	}
	if len(sampler.Draw()) != 3 {
		t.Errorf("expected 3 elements, got %d", len(sampler.Draw()))
	}
}
