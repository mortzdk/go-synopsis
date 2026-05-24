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
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

// Theorem 10 from Hovmand & Nygaard (2016):
// Count-Median Sketch can provide L1 guarantees with a smaller size.
// To achieve |estimate - true| <= eps * L1, we scale parameters.

func TestL1TheoreticalGuarantees(t *testing.T) {
	// Parameters for the test
	const (
		eps      = 0.05
		delta    = 0.01
		universe = 1000
		stream   = 10000
		runs     = 50
	)

	sketches := []struct {
		name    string
		factory sketch.Factory
		init    func(s sketch.Sketch, h uhash.Uhash)
	}{
		{
			name:    "CountMin",
			factory: countmin.New,
			init: func(s sketch.Sketch, h uhash.Uhash) {
				s.Init(h, math.E, eps, delta)
			},
		},
		{
			name:    "CountMedian (Theorem 10 L1)",
			factory: countmedian.New,
			init: func(s sketch.Sketch, h uhash.Uhash) {
				// Per Theorem 10: Width = 1/eps (approx)
				// The implementation uses w = 1/eps_param^2.
				// To get w = 1/eps, we use eps_param = sqrt(eps).
				s.Init(h, 3.0, math.Sqrt(eps), delta)
			},
		},
	}

	for _, tc := range sketches {
		t.Run(tc.name, func(t *testing.T) {
			failureCount := 0
			for r := 0; r < runs; r++ {
				h := carterwegman.New2Uni(xorshift.New(uint64(r)))
				s := tc.factory()
				tc.init(s, h)

				// Generate Zipfian stream
				rng := rand.New(rand.NewSource(int64(r)))
				zipf := rand.NewZipf(rng, 1.1, 1.0, universe-1)

				trueFreqs := make([]int64, universe)
				var l1 int64
				for i := 0; i < stream; i++ {
					item := int64(zipf.Uint64())
					s.Update(item, 1)
					trueFreqs[item]++
					l1++
				}

				// Check error bounds
				bound := eps * float64(l1)
				violations := 0
				for i := int64(0); i < universe; i++ {
					estimate := s.Point(i)
					diff := math.Abs(float64(estimate - trueFreqs[i]))
					if diff > bound {
						violations++
					}
				}

				// Bound probability: at most delta fraction of estimates can exceed epsilon*L1
				if float64(violations)/float64(universe) > delta {
					failureCount++
				}
			}

			// Empirical delta check over runs
			empiricalDelta := float64(failureCount) / float64(runs)
			if empiricalDelta > 0.1 { // Allow some slack for smaller run count
				t.Errorf("L1 bound failure rate too high: %f (expected <= %f)", empiricalDelta, 0.1)
			}
		})
	}
}

func TestL2TheoreticalGuarantees(t *testing.T) {
	// Parameters
	const (
		eps      = 0.1
		delta    = 0.05
		universe = 500
		stream   = 5000
		runs     = 30
	)

	t.Run("CountMedian L2", func(t *testing.T) {
		failureCount := 0
		for r := 0; r < runs; r++ {
			h := carterwegman.New2Uni(xorshift.New(uint64(r)))
			s := countmedian.New()
			s.Init(h, 3.0, eps, delta)

			rng := rand.New(rand.NewSource(int64(r)))
			trueFreqs := make([]int64, universe)
			var l2Sq float64
			for i := 0; i < stream; i++ {
				// Use skewed but wider distribution to make L2 significantly different from L1
				item := int64(rng.Intn(universe))
				if rng.Float64() < 0.2 { // 20% are very heavy
					item = int64(rng.Intn(10))
				}
				s.Update(item, 1)
				trueFreqs[item]++
			}

			for _, f := range trueFreqs {
				l2Sq += float64(f * f)
			}
			l2 := math.Sqrt(l2Sq)

			bound := eps * l2
			violations := 0
			for i := int64(0); i < universe; i++ {
				estimate := s.Point(i)
				diff := math.Abs(float64(estimate - trueFreqs[i]))
				if diff > bound {
					violations++
				}
			}

			if float64(violations)/float64(universe) > delta {
				failureCount++
			}
		}

		empiricalDelta := float64(failureCount) / float64(runs)
		if empiricalDelta > 0.15 {
			t.Errorf("L2 bound failure rate too high: %f", empiricalDelta)
		}
	})
}

// ----------------------------------------------------------------------------
// Benchmarks
// ----------------------------------------------------------------------------

type distType int

const (
	distUniform distType = iota
	distSkewed
	distSparse
)

func runComparativeBenchmark(b *testing.B, dtype distType, eps, delta float64) {
	const (
		universe = 10000
		stream   = 10000
	)

	// Pre-generate data
	rng := rand.New(rand.NewSource(42))
	data := make([]int64, stream)
	for i := 0; i < stream; i++ {
		switch dtype {
		case distUniform:
			data[i] = int64(rng.Intn(universe))
		case distSkewed:
			// Zipf with alpha=1.1
			z := rand.NewZipf(rng, 1.1, 1.0, universe-1)
			data[i] = int64(z.Uint64())
		case distSparse:
			if rng.Float64() < 0.95 {
				data[i] = 42 // 95% is same item
			} else {
				data[i] = int64(rng.Intn(universe))
			}
		}
	}

	sketches := []struct {
		name    string
		factory sketch.Factory
		init    func(s sketch.Sketch)
	}{
		{
			name:    "CountMin_L1",
			factory: countmin.New,
			init: func(s sketch.Sketch) {
				h := carterwegman.New2Uni(xorshift.New(42))
				s.Init(h, math.E, eps, delta)
			},
		},
		{
			name:    "CountMedian_T10_L1",
			factory: countmedian.New,
			init: func(s sketch.Sketch) {
				h := carterwegman.New2Uni(xorshift.New(42))
				s.Init(h, 3.0, math.Sqrt(eps), delta) // Theorem 10 Scaling: w = 1/eps
			},
		},
		{
			name:    "CountMedian_L2",
			factory: countmedian.New,
			init: func(s sketch.Sketch) {
				h := carterwegman.New2Uni(xorshift.New(42))
				s.Init(h, 3.0, eps, delta)
			},
		},
	}

	for _, tc := range sketches {
		s := tc.factory()
		tc.init(s)

		b.Run(tc.name+"/Update", func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				s.Update(data[i%stream], 1)
			}
		})

		b.Run(tc.name+"/Point", func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = s.Point(data[i%stream])
			}
		})

		// Accuracy metric: RMS Error
		trueFreqs := make(map[int64]int64)
		for _, v := range data {
			trueFreqs[v]++
		}
		var mse float64
		for k, v := range trueFreqs {
			est := s.Point(k)
			diff := float64(est - v)
			mse += diff * diff
		}
		rmse := math.Sqrt(mse / float64(len(trueFreqs)))
		b.Logf("%s RMSE: %f, Space: %d bytes", tc.name, rmse, s.Space())
	}
}

func BenchmarkComparison_Uniform(b *testing.B) {
	runComparativeBenchmark(b, distUniform, 0.01, 0.01)
}

func BenchmarkComparison_Skewed(b *testing.B) {
	runComparativeBenchmark(b, distSkewed, 0.01, 0.01)
}

func BenchmarkComparison_Sparse(b *testing.B) {
	runComparativeBenchmark(b, distSparse, 0.01, 0.01)
}

func BenchmarkComparison_LargeError(b *testing.B) {
	runComparativeBenchmark(b, distSkewed, 0.1, 0.05)
}
