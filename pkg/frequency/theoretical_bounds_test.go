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
	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

// Theorem 10 from Hovmand & Nygaard (2016):
// Count-Sketch can provide L1 guarantees with a smaller size.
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

	estimators := []struct {
		name    string
		factory func(h uhash.Uhash) frequency.Query
	}{
		{
			name: "CountMin",
			factory: func(h uhash.Uhash) frequency.Query {
				s := countmin.New()
				_ = s.Init(h, math.E, eps, delta)
				return s
			},
		},
		{
			// Conservative Update is sized identically to plain Count-Min
			// for the same (base, epsilon, delta); since it only ever raises
			// a subset of the counters plain Count-Min's unconditional
			// increment would (see countmincu's own
			// TestCountMinCUNeverWorseThanCountMin), it inherits the exact
			// same L1 guarantee, never a weaker one.
			name: "CountMinCU",
			factory: func(h uhash.Uhash) frequency.Query {
				s := countmincu.New()
				_ = s.Init(h, math.E, eps, delta)
				return s
			},
		},
		{
			name: "CountSketch (Theorem 10 L1)",
			factory: func(h uhash.Uhash) frequency.Query {
				s := countsketch.New()
				_ = s.Init(h, 3.0, math.Sqrt(eps), delta)
				return s
			},
		},
		{
			name: "CountMedian (L1)",
			factory: func(h uhash.Uhash) frequency.Query {
				s := countmedian.New()
				_ = s.Init(h, 3.0, eps, delta)
				return s
			},
		},
		{
			name: "SBF (L1)",
			factory: func(h uhash.Uhash) frequency.Query {
				// Optimal SBF base-e Bloom Filter mapping
				n := 1.0 / eps
				m := int64(math.Ceil(-n * math.Log(delta)))
				k := int64(math.Ceil(-math.Log(delta)))
				s, _ := sbf.New(h, m, k)
				return s
			},
		},
	}

	for _, tc := range estimators {
		t.Run(tc.name, func(t *testing.T) {
			failureCount := 0
			for r := 0; r < runs; r++ {
				h := carterwegman.New2Uni(xorshift.New(uint64(r)))
				s := tc.factory(h)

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

	t.Run("CountSketch L2", func(t *testing.T) {
		failureCount := 0
		for r := 0; r < runs; r++ {
			h := carterwegman.New2Uni(xorshift.New(uint64(r)))
			s := countsketch.New()
			_ = s.Init(h, 3.0, eps, delta)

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

	t.Run("WavingSketch L2", func(t *testing.T) {
		failureCount := 0
		for r := 0; r < runs; r++ {
			h := carterwegman.New2Uni(xorshift.New(uint64(r)))

			// WavingSketch's variance bound (paper Theorem D.1) has the same
			// 1/l collision-variance form as Count-Sketch's 1/width, so size
			// l (the number of buckets) the same way; d (the Heavy Part size
			// per bucket) is not derived from epsilon/delta in the paper -
			// it fixes d=16 experimentally (Appendix C.1) as a precision/
			// throughput trade-off knob, so this test does too.
			l := int64(math.Ceil(3.0*h.Universal()) / (eps * eps))
			d := int64(16)
			s, _ := wavingsketch.New(h, l, d)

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
			t.Errorf("L2 bound failure rate too high for WavingSketch: %f", empiricalDelta)
		}
	})
}
