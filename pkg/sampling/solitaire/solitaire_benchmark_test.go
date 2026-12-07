//
// solitaire_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package solitaire_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/pmu"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/additive"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/binary"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/fivetable"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/guidetable"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/naive"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/nonsystematic"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/quantized"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/succinct"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/systematic"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/venkatraman"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/vose"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/walkers"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func BenchmarkLargeDistributions(b *testing.B) {
	sizes := []int{10000, 100000, 1000000}
	distributions := []string{"uniform", "skewed", "zipf", "sparse"}

	for _, n := range sizes {
		nStr := strconv.Itoa(n)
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
				{"Walkers", func() solitaire.Sampler { return walkers.New(weights, mwc.New(42)) }},
				{"Vose", func() solitaire.Sampler { return vose.New(weights, mwc.New(42)) }},
				{"Quantized", func() solitaire.Sampler { return quantized.New(weights, mwc.New(42)) }},
				{"GuideTable", func() solitaire.Sampler { return guidetable.New(weights, mwc.New(42)) }},
				{"Systematic", func() solitaire.Sampler { return systematic.New(weights, mwc.New(42)) }},
				{"Venkatraman", func() solitaire.Sampler { return venkatraman.New(weights, mwc.New(42)) }},
				{"Binary", func() solitaire.Sampler { return binary.New(weights, mwc.New(42)) }},
				{"Succinct", func() solitaire.Sampler { return succinct.New(weights, mwc.New(42)) }},
				{"Nonsystematic", func() solitaire.Sampler { return nonsystematic.New(weights, mwc.New(42)) }},
				{"Additive", func() solitaire.Sampler { return additive.New(weights, 0.0001, mwc.New(42)) }},
				{"FiveTable", func() solitaire.Sampler { return fivetable.New(weights, mwc.New(42)) }},
				{"Naive", func() solitaire.Sampler { return naive.New(weights, mwc.New(42)) }},
			}

			for _, s := range samplers {
				sampler := s.factory()
				b.Run("N"+nStr+"/"+dist+"/"+s.name, func(b *testing.B) {
					b.ResetTimer()
					p := pmu.Start()
					for i := 0; b.Loop(); i++ {
						_ = sampler.Draw()
					}
					p.Stop(b)
					b.ReportMetric(float64(sampler.Space()), "Space")

					b.StopTimer()
					const iterations = 100000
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
					b.ReportMetric(maxErr, "MaxErr")
					b.StartTimer()
				})
			}
		}
	}
}
