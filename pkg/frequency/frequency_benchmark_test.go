//
// sketch_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package frequency_test

import (
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/frequency"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmincu"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/frequency/sbf"
	"github.com/mortzdk/go-synopsis/pkg/frequency/wavingsketch"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

type distType string

const (
	distUniform distType = "Uniform"
	distSkewed  distType = "Skewed"
	distSparse  distType = "Sparse"
)

type benchConfig struct {
	name string
	eps  float64
	del  float64
}

var benchConfigs = []benchConfig{
	{"HighError_eps0.1_del0.05", 0.1, 0.05},
	{"MedError_eps0.01_del0.01", 0.01, 0.01},
	{"LowError_eps0.005_del0.001", 0.005, 0.001},
}

var distributions = []distType{distUniform, distSkewed, distSparse}

func BenchmarkFrequencyEstimation(b *testing.B) {
	const streamSize = 100000
	const universe = 10000

	// Pre-generate data & true frequencies for each distribution
	datasets := make(map[distType][]int64)
	trueFreqs := make(map[distType]map[int64]int64)
	for _, dtype := range distributions {
		rng := rand.New(rand.NewSource(42))
		data := make([]int64, streamSize)
		tf := make(map[int64]int64)
		switch dtype {
		case distUniform:
			for i := 0; i < streamSize; i++ {
				val := int64(rng.Intn(universe))
				data[i] = val
				tf[val]++
			}
		case distSkewed:
			z := rand.NewZipf(rng, 1.1, 1.0, universe-1)
			for i := 0; i < streamSize; i++ {
				val := int64(z.Uint64())
				data[i] = val
				tf[val]++
			}
		case distSparse:
			for i := 0; i < streamSize; i++ {
				var val int64
				if rng.Float64() < 0.95 {
					val = 42
				} else {
					val = int64(rng.Intn(universe))
				}
				data[i] = val
				tf[val]++
			}
		}
		datasets[dtype] = data
		trueFreqs[dtype] = tf
	}

	estimators := []struct {
		name    string
		factory func(eps, del float64) frequency.Query
	}{
		{
			name: "CountMin_L1",
			factory: func(eps, del float64) frequency.Query {
				s := countmin.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				_ = s.Init(h, math.E, eps, del)
				return s
			},
		},
		{
			name: "CountMin_L1_P2",
			factory: func(eps, del float64) frequency.Query {
				s := countmin.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				w := int64(math.Ceil((math.E * c) / eps))
				m := uhash.Uint64ToM(w)
				wP2 := int64(1 << m)
				d := int64(math.Ceil(math.Log2(1/del) / math.Log2(math.E)))
				_ = s.InitFixed(h, math.E, wP2, d)
				return s
			},
		},
		{
			name: "CountMinCU_L1",
			factory: func(eps, del float64) frequency.Query {
				s := countmincu.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				_ = s.Init(h, math.E, eps, del)
				return s
			},
		},
		{
			name: "CountMinCU_L1_P2",
			factory: func(eps, del float64) frequency.Query {
				s := countmincu.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				w := int64(math.Ceil((math.E * c) / eps))
				m := uhash.Uint64ToM(w)
				wP2 := int64(1 << m)
				d := int64(math.Ceil(math.Log2(1/del) / math.Log2(math.E)))
				_ = s.InitFixed(h, math.E, wP2, d)
				return s
			},
		},
		{
			name: "CountSketch_T10_L1",
			factory: func(eps, del float64) frequency.Query {
				s := countsketch.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				_ = s.Init(h, 3.0, eps, del)
				return s
			},
		},
		{
			name: "CountSketch_T10_L1_P2",
			factory: func(eps, del float64) frequency.Query {
				s := countsketch.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				k := 3.0
				epsScaled := math.Sqrt(eps)
				w := int64(math.Ceil(k*c) / (epsScaled * epsScaled))
				m := uhash.Uint64ToM(w)
				wP2 := int64(1 << m)
				d := int64(math.Ceil(math.Log(1.0/del) / ((1.0 / 6.0) - (1.0 / (3.0 * k)))))
				_ = s.InitFixed(h, k, wP2, d)
				return s
			},
		},
		{
			name: "CountSketch_L2",
			factory: func(eps, del float64) frequency.Query {
				s := countsketch.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				k := 3.0
				w := int64(math.Ceil(k*c) / (eps * eps))
				d := int64(math.Ceil(math.Log(1.0/del) / ((1.0 / 6.0) - (1.0 / (3.0 * k)))))
				_ = s.InitFixed(h, k, w, d)
				return s
			},
		},
		{
			name: "CountSketch_L2_P2",
			factory: func(eps, del float64) frequency.Query {
				s := countsketch.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				k := 3.0
				w := int64(math.Ceil(k*c) / (eps * eps))
				m := uhash.Uint64ToM(w)
				wP2 := int64(1 << m)
				d := int64(math.Ceil(math.Log(1.0/del) / ((1.0 / 6.0) - (1.0 / (3.0 * k)))))
				_ = s.InitFixed(h, k, wP2, d)
				return s
			},
		},
		{
			name: "CountMedian_L1",
			factory: func(eps, del float64) frequency.Query {
				s := countmedian.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				_ = s.Init(h, 3.0, eps, del)
				return s
			},
		},
		{
			name: "CountMedian_L1_P2",
			factory: func(eps, del float64) frequency.Query {
				s := countmedian.New()
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				b := 3.0
				w := int64(math.Ceil((b * c) / eps))
				m := uhash.Uint64ToM(w)
				wP2 := int64(1 << m)
				gap := 0.5 - (1.0 / b)
				d := int64(math.Ceil(math.Log(1.0/del) / (2 * gap * gap)))
				_ = s.InitFixed(h, b, wP2, d)
				return s
			},
		},
		{
			name: "SBF_L1",
			factory: func(eps, del float64) frequency.Query {
				h := carterwegman.New2UniP2(mwc.New(42))
				n := 1.0 / eps
				m := int64(math.Ceil(-n * math.Log(del)))
				k := int64(math.Ceil(-math.Log(del)))
				s, _ := sbf.New(h, m, k)
				return s
			},
		},
		{
			name: "SBF_L1_P2",
			factory: func(eps, del float64) frequency.Query {
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				w := int64(math.Ceil((math.E * c) / eps))
				mVal := uhash.Uint64ToM(w)
				wP2 := int64(1 << mVal)
				d := int64(math.Ceil(math.Log2(1/del) / math.Log2(math.E)))
				s, _ := sbf.New(h, wP2*d, d)
				return s
			},
		},
		{
			// l sized the same way as Count-Sketch's width (the paper's
			// variance bound has the same 1/l collision-variance form); d,
			// the Heavy Part size per bucket, is not epsilon/delta-derived
			// in the paper - it fixes d=16 experimentally (Appendix C.1).
			name: "WavingSketch_L2",
			factory: func(eps, del float64) frequency.Query {
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				l := int64(math.Ceil(3.0*c) / (eps * eps))
				d := int64(16)
				s, _ := wavingsketch.New(h, l, d)
				return s
			},
		},
		{
			name: "WavingSketch_L2_P2",
			factory: func(eps, del float64) frequency.Query {
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				l := int64(math.Ceil(3.0*c) / (eps * eps))
				mVal := uhash.Uint64ToM(l)
				lP2 := int64(1 << mVal)
				d := int64(16)
				s, _ := wavingsketch.New(h, lP2, d)
				return s
			},
		},
	}

	for _, config := range benchConfigs {
		b.Run(config.name, func(b *testing.B) {
			for _, dtype := range distributions {
				b.Run(string(dtype), func(b *testing.B) {
					data := datasets[dtype]
					tf := trueFreqs[dtype]
					for _, sk := range estimators {
						b.Run(sk.name+"_Update", func(b *testing.B) {
							s := sk.factory(config.eps, config.del)
							b.ResetTimer()
							p := pmu.Start()
							for i := 0; b.Loop(); i++ {
								s.Update(data[i%streamSize], 1)
							}
							p.Stop(b)
							b.ReportMetric(float64(s.Space()), "Space")
						})

						b.Run(sk.name+"_Point", func(b *testing.B) {
							// Initialize a fresh sketch and load it with exactly 100,000 items to have a consistent loaded state for Point query benchmarks
							sPoint := sk.factory(config.eps, config.del)
							for i := 0; i < streamSize; i++ {
								sPoint.Update(data[i], 1)
							}

							b.ResetTimer()
							p := pmu.Start()
							for i := 0; b.Loop(); i++ {
								_ = sPoint.Point(data[i%streamSize])
							}
							p.Stop(b)
							b.ReportMetric(float64(sPoint.Space()), "Space")
							b.StopTimer()

							// Calculate precision metrics
							var sumAbsErr float64
							var sumRelErr float64
							var count float64
							for item, trueFreq := range tf {
								est := sPoint.Point(item)
								absErr := math.Abs(float64(est - trueFreq))
								sumAbsErr += absErr
								sumRelErr += absErr / float64(trueFreq)
								count++
							}
							aae := sumAbsErr / count
							are := sumRelErr / count

							b.ReportMetric(aae, "AAE")
							b.ReportMetric(are, "ARE")
						})
					}
				})
			}
		})
	}

}
