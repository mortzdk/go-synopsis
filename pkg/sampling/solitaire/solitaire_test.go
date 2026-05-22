//
// solitaire_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package solitaire_test

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/additive"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/binary"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/fivetable"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/guidetable"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/naive"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/nonsystematic"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/succinct"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/systematic"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/venkatraman"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/vose"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/walkers"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func TestSamplers(t *testing.T) {
	weights := []uint64{10, 20, 30, 40}
	totalWeight := uint64(100)
	n := len(weights)
	iterations := 1000000

	expectedProbs := make([]float64, n)
	for i, w := range weights {
		expectedProbs[i] = float64(w) / float64(totalWeight)
	}

	samplers := []struct {
		name    string
		sampler solitaire.Sampler
	}{
		{"Walkers", walkers.New(weights, xorshift.New(42))},
		{"Vose", vose.New(weights, xorshift.New(42))},
		{"GuideTable", guidetable.New(weights, xorshift.New(42))},
		{"Systematic", systematic.New(weights, xorshift.New(42))},
		{"Venkatraman", venkatraman.New(weights, xorshift.New(42))},
		{"Binary", binary.New(weights, xorshift.New(42))},
		{"Succinct", succinct.New(weights, xorshift.New(42))},
		{"Nonsystematic", nonsystematic.New(weights, xorshift.New(42))},
		{"Additive", additive.New(weights, 0.01, xorshift.New(42))},
		{"FiveTable", fivetable.New(weights, xorshift.New(42))},
		{"Naive", naive.New(weights, xorshift.New(42))},
	}

	for _, s := range samplers {
		t.Run(s.name, func(t *testing.T) {
			counts := make([]int, n)
			for i := 0; i < iterations; i++ {
				res := s.sampler.Draw()
				if res >= uint64(n) {
					t.Fatalf("Sample %d out of bounds", res)
				}
				counts[res]++
			}

			for i, count := range counts {
				actualProb := float64(count) / float64(iterations)
				tolerance := 0.01
				if s.name == "Additive" {
					tolerance = 0.02
				}
				if math.Abs(actualProb-expectedProbs[i]) > tolerance {
					t.Errorf("Index %d: expected prob %f, got %f", i, expectedProbs[i], actualProb)
				}
			}
		})
	}
}

func BenchmarkSamplers(b *testing.B) {
	n := 1000
	weights := make([]uint64, n)
	for i := 0; i < n; i++ {
		weights[i] = uint64(i + 1)
	}

	samplers := []struct {
		name    string
		factory func() solitaire.Sampler
	}{
		{"Walkers", func() solitaire.Sampler { return walkers.New(weights, xorshift.New(42)) }},
		{"Vose", func() solitaire.Sampler { return vose.New(weights, xorshift.New(42)) }},
		{"GuideTable", func() solitaire.Sampler { return guidetable.New(weights, xorshift.New(42)) }},
		{"Systematic", func() solitaire.Sampler { return systematic.New(weights, xorshift.New(42)) }},
		{"Venkatraman", func() solitaire.Sampler { return venkatraman.New(weights, xorshift.New(42)) }},
		{"Binary", func() solitaire.Sampler { return binary.New(weights, xorshift.New(42)) }},
		{"Succinct", func() solitaire.Sampler { return succinct.New(weights, xorshift.New(42)) }},
		{"Nonsystematic", func() solitaire.Sampler { return nonsystematic.New(weights, xorshift.New(42)) }},
		{"Additive", func() solitaire.Sampler { return additive.New(weights, 0.01, xorshift.New(42)) }},
		{"FiveTable", func() solitaire.Sampler { return fivetable.New(weights, xorshift.New(42)) }},
		{"Naive", func() solitaire.Sampler { return naive.New(weights, xorshift.New(42)) }},
	}

	for _, s := range samplers {
		sampler := s.factory()
		b.Run(s.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = sampler.Draw()
			}
		})
	}
}
