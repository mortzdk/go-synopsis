//
// subset_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package subset_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/pmu"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/binary"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/linear"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/poisson"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/sss"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/uss"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// Helper to generate weights/probabilities for subset sampling
func generateSubsetWeights(n int, dist string) ([]float64, []uint64) {
	weightsF := make([]float64, n)
	weightsU := make([]uint64, n)
	r := rand.New(rand.NewSource(42))

	switch dist {
	case "uniform":
		for i := 0; i < n; i++ {
			weightsF[i] = r.Float64() // Random probability in [0, 1)
			weightsU[i] = uint64(weightsF[i]*1000) + 1
		}
	case "skewed":
		for i := 0; i < n; i++ {
			if i%10 == 0 {
				weightsF[i] = 0.95
			} else {
				weightsF[i] = 0.05
			}
			weightsU[i] = uint64(weightsF[i]*1000) + 1
		}
	case "zipf":
		zipf := rand.NewZipf(r, 1.1, 1.0, uint64(n))
		for i := 0; i < n; i++ {
			val := float64(zipf.Uint64()) / float64(n)
			if val > 1.0 {
				val = 1.0
			}
			weightsF[i] = val
			weightsU[i] = uint64(val*1000) + 1
		}
	case "sparse":
		for i := 0; i < n; i++ {
			if i%100 == 0 {
				weightsF[i] = 0.5
			} else {
				weightsF[i] = 0.0
			}
			weightsU[i] = uint64(weightsF[i]*1000) + 1
		}
	}

	return weightsF, weightsU
}

// Computes MaxErr on inclusion (Bernoulli) for reporting
func computeSubsetMaxErr(sampler subset.Sampler, weightsF []float64) float64 {
	n := len(weightsF)
	iterations := 2000
	counts := make([]int, n)

	// Quick dry run to evaluate empirical precision
	for i := 0; i < iterations; i++ {
		drawn := sampler.Draw()
		if len(drawn) > 0 {
			for _, idx := range drawn {
				if idx < uint64(n) {
					counts[idx]++
				}
			}
		}
	}

	maxErr := 0.0
	for i, w := range weightsF {
		empirical := float64(counts[i]) / float64(iterations)
		err := math.Abs(empirical - w)
		if err > maxErr {
			maxErr = err
		}
	}

	return maxErr
}

func BenchmarkSubsetSampling(b *testing.B) {
	sizes := []int{1000, 10000, 100000, 1000000}
	distributions := []string{"uniform", "skewed", "zipf", "sparse"}

	for _, n := range sizes {
		for _, dist := range distributions {
			weightsF, _ := generateSubsetWeights(n, dist)

			expectedSize := 0.0
			for _, w := range weightsF {
				expectedSize += w
			}

			// Bernoulli Trial Samplers
			bernoulliSamplers := []struct {
				name    string
				factory func() subset.Sampler
			}{
				{"Linear", func() subset.Sampler { return linear.New(weightsF, mwc.New(42)) }},
				{"Binary", func() subset.Sampler { return binary.New(weightsF, mwc.New(42)) }},
				{"SSS", func() subset.Sampler { return sss.New(weightsF, mwc.New(42)) }},
				{"USS", func() subset.Sampler { return uss.New(weightsF, mwc.New(42)) }},
				{"Poisson", func() subset.Sampler { return poisson.New(weightsF, mwc.New(42)) }},
			}

			for _, tc := range bernoulliSamplers {
				sampler := tc.factory()
				name := fmt.Sprintf("Bernoulli/N%d/%s/%s", n, dist, tc.name)

				b.Run(name, func(b *testing.B) {
					b.ResetTimer()
					p := pmu.Start()
					for i := 0; b.Loop(); i++ {
						_ = sampler.Draw()
					}
					p.Stop(b)
					b.ReportMetric(float64(sampler.Space()), "Space")
					b.ReportMetric(expectedSize, "ExpectedSize")
					maxErr := computeSubsetMaxErr(sampler, weightsF)
					b.ReportMetric(maxErr, "MaxErr")
				})
			}
		}
	}
}
