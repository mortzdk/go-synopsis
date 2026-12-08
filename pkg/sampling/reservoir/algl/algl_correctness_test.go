package algl_test

import (
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/algl"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"math"
	"testing"
)

// TestAlgorithmLInclusionProbability verifies, per AGENTS.md's "Proof of
// Correctness" requirement, that Algorithm L preserves the defining
// invariant of reservoir sampling: every item in a stream of length n has
// marginal inclusion probability k/n in the final reservoir, uniformly
// across the whole stream (not just the items seen early). Resetting W
// from scratch on every replacement (instead of updating it multiplicatively,
// per Li (1994)) skews how often later items are considered for
// replacement relative to earlier ones, which this test would catch as a
// non-uniform inclusion-probability profile across stream position.
func TestAlgorithmLInclusionProbability(t *testing.T) {
	const (
		n       = 60
		k       = 6
		trials  = 40000
		wantP   = float64(k) / float64(n)
		// Generous tolerance: trials*wantP*(1-wantP) gives a binomial
		// variance of ~3600, so stddev ~60, i.e. ~600/40000 = 0.015 in
		// probability space per item; allow a wide multiple of that to
		// keep the test non-flaky while still catching gross bias.
		tolerance = 0.03
	)

	counts := make([]int, n)
	for seed := range uint64(trials) {
		src := mwc.New(seed + 1)
		r := algl.New[int](k, src)
		for i := range n {
			r.Update(i)
		}
		for _, v := range r.Draw() {
			counts[v]++
		}
	}

	for item, c := range counts {
		p := float64(c) / float64(trials)
		if math.Abs(p-wantP) > tolerance {
			t.Errorf("item %d: inclusion probability %.4f, want %.4f (+/- %.4f)", item, p, wantP, tolerance)
		}
	}
}
