//
// distributions_test.go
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

func generateWeights(n int, distType string) []uint64 {
	weights := make([]uint64, n)
	switch distType {
	case "uniform":
		for i := 0; i < n; i++ {
			weights[i] = 100
		}
	case "skewed":
		for i := 0; i < n; i++ {
			weights[i] = uint64(i + 1)
		}
	case "zipf":
		for i := 0; i < n; i++ {
			// simplified zipf-like
			weights[i] = uint64(10000.0 / float64(i+1))
			if weights[i] == 0 {
				weights[i] = 1
			}
		}
	case "sparse":
		for i := 0; i < n; i++ {
			if i%100 == 0 {
				weights[i] = 1000
			} else {
				weights[i] = 1
			}
		}
	}
	return weights
}

func TestLargeDistributions(t *testing.T) {
	n := 10000
	distributions := []string{"uniform", "skewed", "zipf", "sparse"}
	iterations := 1000000

	for _, dist := range distributions {
		weights := generateWeights(n, dist)

		var sum uint64
		for _, w := range weights {
			sum += w
		}

		expectedProbs := make([]float64, n)
		for i, w := range weights {
			expectedProbs[i] = float64(w) / float64(sum)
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
			t.Run(dist+"/"+s.name, func(t *testing.T) {
				sampler := s.factory()
				counts := make([]int, n)
				for i := 0; i < iterations; i++ {
					res := sampler.Draw()
					counts[res]++
				}

				maxErr := 0.0
				for i, count := range counts {
					actual := float64(count) / float64(iterations)
					err := math.Abs(actual - expectedProbs[i])
					if err > maxErr {
						maxErr = err
					}
				}

				tolerance := 0.01
				if s.name == "Additive" {
					tolerance = 0.02
				}
				if maxErr > tolerance {
					t.Errorf("Max error %f exceeds tolerance %f", maxErr, tolerance)
				}
			})
		}
	}
}

func BenchmarkLargeDistributions(b *testing.B) {
	n := 10000
	distributions := []string{"uniform", "skewed", "zipf", "sparse"}

	for _, dist := range distributions {
		weights := generateWeights(n, dist)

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
			b.Run(dist+"/"+s.name, func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					_ = sampler.Draw()
				}
			})
		}
	}
}
