//
// nonsystematic_correctness_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package nonsystematic

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// TestNonsystematicLargeSumInclusionProbability verifies, per AGENTS.md's
// "Proof of Correctness" requirement, that the large-sum (t == true) code
// path of Draw -- the uniform-proposal-plus-Bernoulli-accept rejection
// scheme for condition (*) from Bringmann & Larsen (2013) -- produces items
// with empirical frequency proportional to their true weight share, not
// merely that Draw stays in-bounds. pkg/sampling/solitaire's own
// TestLargeDistributions never exercises this branch: none of its four
// weight distributions make the total sum large enough relative to n to
// satisfy sum >= 2^(w-c-1)*n.
//
// Tolerance is calibrated from the binomial variance of each item's
// inclusion count: the smallest true probability here is 1/55 ~= 0.018,
// giving stddev = sqrt(p(1-p)/trials) ~= 0.00009 at trials=2,000,000; the
// tolerance below is roughly two orders of magnitude above that, generous
// enough to never flake, while still easily catching a gross
// accept/reject-direction or scaling error (which, given this weight
// spread from 1/55 to 10/55, would show up as errors of 0.05+).
func TestNonsystematicLargeSumInclusionProbability(t *testing.T) {
	const (
		n         = 10
		trials    = 2000000
		tolerance = 0.01
	)

	weights := make([]uint64, n)
	var sum uint64
	for i := range weights {
		weights[i] = uint64(i+1) << 57
		sum += weights[i]
	}

	expected := make([]float64, n)
	for i, w := range weights {
		expected[i] = float64(w) / float64(sum)
	}

	src := mwc.New(7)
	s := New(weights, src)
	if s == nil {
		t.Fatal("New returned nil")
	}
	if !s.t {
		t.Fatal("test weights do not trigger the large-sum (t == true) code path; adjust n/weights")
	}

	counts := make([]int, n)
	for range trials {
		counts[s.Draw()]++
	}

	for i, exp := range expected {
		actual := float64(counts[i]) / float64(trials)
		if math.Abs(actual-exp) > tolerance {
			t.Errorf("item %d: empirical probability %.4f, want %.4f (+/- %.4f)", i, actual, exp, tolerance)
		}
	}
}
