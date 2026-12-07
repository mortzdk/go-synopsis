//
// reservoir_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package reservoir_test

import (
	"fmt"
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/pmu"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/achao"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/aexpj"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/algl"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/algr"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/ares"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/chao"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/efraimidis"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/exact"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/exactwalkers"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/rstree"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/systematic"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/varopt"
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/vitterz"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// Helper to generate weights/probabilities for reservoir sampling
func generateReservoirWeights(n int, dist string) ([]float64, []uint64) {
	weightsF := make([]float64, n)
	weightsU := make([]uint64, n)
	r := rand.New(rand.NewSource(42))

	switch dist {
	case "uniform":
		for i := 0; i < n; i++ {
			weightsF[i] = r.Float64()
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

func computeReservoirMaxErr(sampler reservoir.OfflineSampler, weightsF []float64, k int) float64 {
	n := len(weightsF)
	iterations := 2000
	counts := make([]int, n)

	for i := 0; i < iterations; i++ {
		drawn := sampler.Draw()
		if len(drawn) > 0 {
			counts[drawn[0]]++
		}
	}

	maxErr := 0.0
	var sum float64
	for _, w := range weightsF {
		sum += w
	}
	for i, w := range weightsF {
		expected := w / sum
		empirical := float64(counts[i]) / float64(iterations)
		err := math.Abs(empirical - expected)
		if err > maxErr {
			maxErr = err
		}
	}

	return maxErr
}

func BenchmarkReservoirSampling(b *testing.B) {
	sizes := []int{1000, 10000, 100000, 1000000}
	distributions := []string{"uniform", "skewed", "zipf", "sparse"}

	for _, n := range sizes {
		for _, dist := range distributions {
			weightsF, weightsU := generateReservoirWeights(n, dist)

			kValues := []int{10, 100, 1000}
			for _, k := range kValues {
				if k > n {
					continue
				}

				exactSamplers := []struct {
					name    string
					factory func() reservoir.OfflineSampler
				}{
					{"Exact", func() reservoir.OfflineSampler { return exact.New(k, weightsF, mwc.New(42)) }},
					{"ExactWalkers", func() reservoir.OfflineSampler { return exactwalkers.New(k, weightsU, mwc.New(42)) }},
					{"RSTree", func() reservoir.OfflineSampler { return rstree.New(k, weightsF, mwc.New(42)) }},
					{"Efraimidis", func() reservoir.OfflineSampler { return efraimidis.New(k, weightsF, mwc.New(42)) }},
					{"Chao", func() reservoir.OfflineSampler { return chao.New(k, weightsF, mwc.New(42)) }},
					{"Systematic", func() reservoir.OfflineSampler { return systematic.New(k, weightsF, mwc.New(42)) }},
				}

				for _, tc := range exactSamplers {
					sampler := tc.factory()
					name := fmt.Sprintf("FixedSize/N%d/k%d/%s/%s", n, k, dist, tc.name)

					b.Run(name, func(b *testing.B) {
						b.ResetTimer()
						p := pmu.Start()
						for i := 0; b.Loop(); i++ {
							_ = sampler.Draw()
						}
						p.Stop(b)
						b.ReportMetric(float64(sampler.Space()), "Space")
						maxErr := computeReservoirMaxErr(sampler, weightsF, k)
						b.ReportMetric(maxErr, "MaxErr")
					})
				}
			}
		}
	}
}

func BenchmarkOnlineReservoirSampling(b *testing.B) {
	sizes := []int{1000, 10000, 100000, 1000000}
	distributions := []string{"uniform", "skewed", "zipf", "sparse"}

	for _, n := range sizes {
		for _, dist := range distributions {
			weightsF, _ := generateReservoirWeights(n, dist)

			kValues := []int{10, 100, 1000}
			for _, k := range kValues {
				if k > n {
					continue
				}

				// Online Unweighted Samplers
				unweighted := []struct {
					name    string
					factory func() reservoir.OnlineSampler[int]
				}{
					{"AlgorithmR", func() reservoir.OnlineSampler[int] { return algr.New[int](k, mwc.New(42)) }},
					{"AlgorithmL", func() reservoir.OnlineSampler[int] { return algl.New[int](k, mwc.New(42)) }},
					{"AlgorithmZ", func() reservoir.OnlineSampler[int] { return vitterz.New[int](k, mwc.New(42)) }},
				}

				for _, tc := range unweighted {
					name := fmt.Sprintf("OnlineUnweighted/N%d/k%d/%s/%s", n, k, dist, tc.name)
					b.Run(name, func(b *testing.B) {
						sampler := tc.factory()
						b.ResetTimer()
						p := pmu.Start()
						for i := 0; b.Loop(); i++ {
							sampler.Reset()
							for j := 0; j < n; j++ {
								sampler.Update(j)
							}
							_ = sampler.Draw()
						}
						p.Stop(b)
						b.ReportMetric(float64(k*8), "Space")
					})
				}

				// Online Weighted Samplers
				weighted := []struct {
					name    string
					factory func() reservoir.OnlineWeightedSampler[int]
				}{
					{"ARes", func() reservoir.OnlineWeightedSampler[int] { return ares.New[int](k, mwc.New(42)) }},
					{"AChao", func() reservoir.OnlineWeightedSampler[int] { return achao.New[int](k, mwc.New(42)) }},
					{"AExpJ", func() reservoir.OnlineWeightedSampler[int] { return aexpj.New[int](k, mwc.New(42)) }},
					{"Varopt", func() reservoir.OnlineWeightedSampler[int] { return varopt.New[int](k, mwc.New(42)) }},
				}

				for _, tc := range weighted {
					name := fmt.Sprintf("OnlineWeighted/N%d/k%d/%s/%s", n, k, dist, tc.name)
					b.Run(name, func(b *testing.B) {
						sampler := tc.factory()
						b.ResetTimer()
						p := pmu.Start()
						for i := 0; b.Loop(); i++ {
							sampler.Reset()
							for j := 0; j < n; j++ {
								sampler.Update(j, weightsF[j])
							}
							_ = sampler.Draw()
						}
						p.Stop(b)
						space := k * 8
						if tc.name == "ARes" || tc.name == "AExpJ" || tc.name == "Varopt" {
							space = k * 16
						}
						b.ReportMetric(float64(space), "Space")
					})
				}
			}
		}
	}
}
