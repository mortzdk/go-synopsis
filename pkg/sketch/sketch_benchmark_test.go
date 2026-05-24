//
// sketch_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package sketch_test

import (
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sketch"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmin"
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

func BenchmarkSketch(b *testing.B) {
	const streamSize = 100000
	const universe = 10000

	// Pre-generate data for each distribution
	datasets := make(map[distType][]int64)
	for _, dtype := range distributions {
		rng := rand.New(rand.NewSource(42))
		data := make([]int64, streamSize)
		switch dtype {
		case distUniform:
			for i := 0; i < streamSize; i++ {
				data[i] = int64(rng.Intn(universe))
			}
		case distSkewed:
			z := rand.NewZipf(rng, 1.1, 1.0, universe-1)
			for i := 0; i < streamSize; i++ {
				data[i] = int64(z.Uint64())
			}
		case distSparse:
			for i := 0; i < streamSize; i++ {
				if rng.Float64() < 0.95 {
					data[i] = 42
				} else {
					data[i] = int64(rng.Intn(universe))
				}
			}
		}
		datasets[dtype] = data
	}

	sketches := []struct {
		name    string
		factory sketch.Factory
		init    func(s sketch.Sketch, eps, del float64)
	}{
		{
			name: "CountMin_L1",
			factory: countmin.New,
			init: func(s sketch.Sketch, eps, del float64) {
				h := carterwegman.New2UniP2(mwc.New(42))
				_ = s.Init(h, math.E, eps, del)
			},
		},
		{
			name: "CountMin_L1_P2",
			factory: countmin.New,
			init: func(s sketch.Sketch, eps, del float64) {
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				w := int64(math.Ceil((math.E * c) / eps))
				m := uhash.Uint64ToM(w)
				wP2 := int64(1 << m)
				d := int64(math.Ceil(math.Log2(1/del) / math.Log2(math.E)))
				_ = s.InitFixed(h, math.E, wP2, d)
			},
		},
		{
			name: "CountMedian_T10_L1",
			factory: countmedian.New,
			init: func(s sketch.Sketch, eps, del float64) {
				h := carterwegman.New2UniP2(mwc.New(42))
				// Theorem 10 automatic scaling inside Init handles this
				_ = s.Init(h, 3.0, eps, del)
			},
		},
		{
			name: "CountMedian_T10_L1_P2",
			factory: countmedian.New,
			init: func(s sketch.Sketch, eps, del float64) {
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				k := 3.0
				// T10 scaled eps
				epsScaled := math.Sqrt(eps)
				w := int64(math.Ceil(k*c) / (epsScaled * epsScaled))
				m := uhash.Uint64ToM(w)
				wP2 := int64(1 << m)
				d := int64(math.Ceil(math.Log(1.0/del) / ((1.0 / 6.0) - (1.0 / (3.0 * k)))))
				_ = s.InitFixed(h, k, wP2, d)
			},
		},
		{
			name: "CountMedian_L2",
			factory: countmedian.New,
			init: func(s sketch.Sketch, eps, del float64) {
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				k := 3.0
				w := int64(math.Ceil(k*c) / (eps * eps))
				d := int64(math.Ceil(math.Log(1.0/del) / ((1.0 / 6.0) - (1.0 / (3.0 * k)))))
				// We use InitFixed here because regular Init uses Theorem 10 scaling for CountMedian
				_ = s.InitFixed(h, k, w, d)
			},
		},
		{
			name: "CountMedian_L2_P2",
			factory: countmedian.New,
			init: func(s sketch.Sketch, eps, del float64) {
				h := carterwegman.New2UniP2(mwc.New(42))
				c := h.Universal()
				k := 3.0
				w := int64(math.Ceil(k*c) / (eps * eps))
				m := uhash.Uint64ToM(w)
				wP2 := int64(1 << m)
				d := int64(math.Ceil(math.Log(1.0/del) / ((1.0 / 6.0) - (1.0 / (3.0 * k)))))
				_ = s.InitFixed(h, k, wP2, d)
			},
		},
	}

	for _, config := range benchConfigs {
		b.Run(config.name, func(b *testing.B) {
			for _, dtype := range distributions {
				b.Run(string(dtype), func(b *testing.B) {
					data := datasets[dtype]
					for _, sk := range sketches {
						s := sk.factory()
						sk.init(s, config.eps, config.del)

						b.Run(sk.name+"_Update", func(b *testing.B) {
							b.ResetTimer()
							for i := 0; i < b.N; i++ {
								s.Update(data[i%streamSize], 1)
							}
						})

						b.Run(sk.name+"_Point", func(b *testing.B) {
							b.ResetTimer()
							for i := 0; i < b.N; i++ {
								_ = s.Point(data[i%streamSize])
							}
						})
					}
				})
			}
		})
	}
}
