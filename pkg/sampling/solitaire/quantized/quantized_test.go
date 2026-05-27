//
// quantized_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package quantized_test

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/quantized"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestQuantizedBasic(t *testing.T) {
	weights := []uint64{1, 2, 3, 4}
	rng := mwc.New(42)

	sampler := quantized.New(weights, rng)
	if sampler == nil {
		t.Fatal("Failed to create Quantized sampler")
	}

	if sampler.Space() == 0 {
		t.Error("Space usage should be > 0")
	}

	// Basic draws
	for i := 0; i < 100; i++ {
		res := sampler.Draw()
		if res >= 4 {
			t.Errorf("Draw returned invalid index: %d", res)
		}
	}
}

func TestQuantizedAccuracy(t *testing.T) {
	weights := []uint64{10, 20, 30, 40}
	expectedProbs := []float64{0.1, 0.2, 0.3, 0.4}

	rng := mwc.New(42)
	sampler := quantized.New(weights, rng)

	const iterations = 1000000
	counts := make([]int, len(weights))

	for i := 0; i < iterations; i++ {
		counts[sampler.Draw()]++
	}

	// Check that empirical frequency matches expected probability within standard deviation limits
	for i, count := range counts {
		actual := float64(count) / float64(iterations)
		expected := expectedProbs[i]
		stddev := math.Sqrt(expected * (1.0 - expected) / float64(iterations))

		// Under 5 standard deviations, probability of failure is extremely tiny
		diff := math.Abs(actual - expected)
		if diff > 5.0*stddev {
			t.Errorf("Element %d: empirical prob %f deviates significantly from expected %f (diff %f, 5*stddev %f)", i, actual, expected, diff, 5.0*stddev)
		}
	}
}

func TestQuantizedValidation(t *testing.T) {
	rng := mwc.New(42)

	if quantized.New([]uint64{}, rng) != nil {
		t.Error("Constructor should return nil for empty weights")
	}

	if quantized.New([]uint64{0, 0, 0}, rng) != nil {
		t.Error("Constructor should return nil for zero weights")
	}
}
