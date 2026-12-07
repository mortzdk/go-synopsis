package cardinality_test

import (
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/cardinality"
	"github.com/mortzdk/go-synopsis/pkg/cardinality/adaptive"
	"github.com/mortzdk/go-synopsis/pkg/cardinality/fm"
	"github.com/mortzdk/go-synopsis/pkg/cardinality/hyperbitbit"
	"github.com/mortzdk/go-synopsis/pkg/cardinality/hyperloglog"
	"github.com/mortzdk/go-synopsis/pkg/cardinality/hyperloglogplusplus"
	"github.com/mortzdk/go-synopsis/pkg/cardinality/linear"
	"github.com/mortzdk/go-synopsis/pkg/cardinality/loglog"
	"github.com/mortzdk/go-synopsis/pkg/cardinality/mincount"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
)

type distType string

const (
	distUniform distType = "Uniform"
	distSkewed  distType = "Skewed"
	distSparse  distType = "Sparse"
)

type cardinalityConfig struct {
	name   string
	p      uint8  // Precision for HLL, LogLog, FM, Adaptive
	k      int    // Parameter for MinCount
	linear uint64 // Bit count for Linear Counting
}

var configs = []cardinalityConfig{
	{"LowPrecision_p8_k64_m4096", 8, 64, 4096},
	{"MedPrecision_p12_k250_m65536", 12, 250, 65536},
	{"HighPrecision_p14_k1000_m262144", 14, 1000, 262144},
}

var distributions = []distType{distUniform, distSkewed, distSparse}

func BenchmarkCardinalityEstimation(b *testing.B) {
	const streamSize = 100000
	const universe = 50000

	// Pre-generate data and count true unique elements for each distribution
	datasets := make(map[distType][]uint64)
	trueCardinalities := make(map[distType]uint64)

	for _, dtype := range distributions {
		rng := rand.New(rand.NewSource(42))
		data := make([]uint64, streamSize)
		seen := make(map[uint64]struct{})

		switch dtype {
		case distUniform:
			for i := 0; i < streamSize; i++ {
				val := uint64(rng.Intn(universe))
				data[i] = val
				seen[val] = struct{}{}
			}
		case distSkewed:
			z := rand.NewZipf(rng, 1.1, 1.0, universe-1)
			for i := 0; i < streamSize; i++ {
				val := z.Uint64()
				data[i] = val
				seen[val] = struct{}{}
			}
		case distSparse:
			for i := 0; i < streamSize; i++ {
				var val uint64
				if rng.Float64() < 0.95 {
					val = 42
				} else {
					val = uint64(rng.Intn(universe))
				}
				data[i] = val
				seen[val] = struct{}{}
			}
		}
		datasets[dtype] = data
		trueCardinalities[dtype] = uint64(len(seen))
	}

	estimators := []struct {
		name    string
		factory func(cfg cardinalityConfig) cardinality.Estimator
	}{
		{
			name: "HyperLogLog",
			factory: func(cfg cardinalityConfig) cardinality.Estimator {
				s, _ := hyperloglog.New(cfg.p)
				return s
			},
		},
		{
			name: "HyperLogLogPlusPlus",
			factory: func(cfg cardinalityConfig) cardinality.Estimator {
				s, _ := hyperloglogplusplus.New(cfg.p)
				return s
			},
		},
		{
			name: "LinearCounting",
			factory: func(cfg cardinalityConfig) cardinality.Estimator {
				return linear.New(cfg.linear)
			},
		},
		{
			name: "HyperBitBit",
			factory: func(cfg cardinalityConfig) cardinality.Estimator {
				// HyperBitBit doesn't have configuration parameters, but we run it for comparison
				return hyperbitbit.New()
			},
		},
		{
			name: "FM_Sketch",
			factory: func(cfg cardinalityConfig) cardinality.Estimator {
				s, _ := fm.New(cfg.p)
				return s
			},
		},
		{
			name: "LogLog",
			factory: func(cfg cardinalityConfig) cardinality.Estimator {
				s, _ := loglog.New(cfg.p)
				return s
			},
		},
		{
			name: "AdaptiveCounting",
			factory: func(cfg cardinalityConfig) cardinality.Estimator {
				s, _ := adaptive.New(cfg.p)
				return s
			},
		},
		{
			name: "MinCount",
			factory: func(cfg cardinalityConfig) cardinality.Estimator {
				s, _ := mincount.New(cfg.k)
				return s
			},
		},
	}

	for _, config := range configs {
		b.Run(config.name, func(b *testing.B) {
			for _, dtype := range distributions {
				b.Run(string(dtype), func(b *testing.B) {
					data := datasets[dtype]
					trueCard := trueCardinalities[dtype]

					for _, est := range estimators {
						// Update throughput benchmark
						b.Run(est.name+"_Add", func(b *testing.B) {
							s := est.factory(config)
							b.ResetTimer()
							p := pmu.Start()
							for i := 0; b.Loop(); i++ {
								s.Add(data[i%streamSize])
							}
							p.Stop(b)
							b.ReportMetric(float64(s.Space()), "Space")
						})

						// Estimate latency and accuracy benchmark
						b.Run(est.name+"_Estimate", func(b *testing.B) {
							sEstimate := est.factory(config)
							for i := 0; i < streamSize; i++ {
								sEstimate.Add(data[i])
							}

							b.ResetTimer()
							p := pmu.Start()
							for i := 0; b.Loop(); i++ {
								_ = sEstimate.Estimate()
							}
							p.Stop(b)
							b.ReportMetric(float64(sEstimate.Space()), "Space")
							b.StopTimer()

							// Calculate accuracy error metrics
							estVal := sEstimate.Estimate()
							absErr := math.Abs(float64(estVal) - float64(trueCard))
							relErr := absErr / float64(trueCard)

							b.ReportMetric(absErr, "AAE") // Average Absolute Error (for scalar it's just absolute error)
							b.ReportMetric(relErr, "ARE") // Average Relative Error (for scalar it's just relative error)
						})
					}
				})
			}
		})
	}
}
