//
// systematic_correctness_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package systematic

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// TestSystematicInclusionProbability verifies, per AGENTS.md's "Proof of
// Correctness" requirement, that the fixed-point rewrite of Draw's
// first-occurrence rejection test (float64 draw-and-split ->
// rng.Uint64()+bits.Mul64, with a precomputed fixed-point acceptCutoff
// replacing the per-draw frac recomputation) reproduces the algorithm's
// target distribution: item i drawn with probability weights[i]/sum(weights).
//
// This complements pkg/sampling/solitaire's own TestLargeDistributions
// (which exercises Systematic at n=10,000 with a loose 0.02 absolute
// tolerance) with a tighter, package-local check at a smaller n, so a
// regression in the accept/reject direction or cutoff math is caught
// directly here rather than only diluted into a coarse cross-sampler test.
//
// Tolerance is calibrated from a reference run: at n=50 with this same
// skewed weight distribution and 5,000,000 draws, the observed max
// absolute error across all items was ~0.00014 (consistent with pure
// binomial sampling noise, not a detectable bias -- see also succinct's
// sibling test, which documents a real, pre-existing bias of similar
// magnitude in a different sampler). The tolerance below is roughly 10x
// that reference noise floor, generous enough to not flake at the lower
// iteration count used here, while still easily catching a gross
// accept/reject-direction or cutoff-scaling error (which would produce
// errors an order of magnitude larger, as the direct derivation mistake
// documented in this package's Draw would have, had it gone uncaught).
func TestSystematicInclusionProbability(t *testing.T) {
	const (
		n         = 50
		trials    = 2000000
		tolerance = 0.0015
	)

	weights := make([]uint64, n)
	var sum uint64
	for i := range weights {
		weights[i] = uint64(i + 1)
		sum += weights[i]
	}

	expected := make([]float64, n)
	for i, w := range weights {
		expected[i] = float64(w) / float64(sum)
	}

	src := mwc.New(11)
	s := New(weights, src)
	if s == nil {
		t.Fatal("New returned nil")
	}

	counts := make([]int, n)
	for range trials {
		counts[s.Draw()]++
	}

	for i, exp := range expected {
		actual := float64(counts[i]) / float64(trials)
		if math.Abs(actual-exp) > tolerance {
			t.Errorf("item %d: empirical probability %.6f, want %.6f (+/- %.4f)", i, actual, exp, tolerance)
		}
	}
}
