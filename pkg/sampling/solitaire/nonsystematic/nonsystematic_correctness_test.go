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

// TestNonsystematicSmallSumInclusionProbability covers the small-sum (t ==
// false) code path, which TestNonsystematicLargeSumInclusionProbability does
// not exercise. Also guards against regressing the item-0-starvation bug
// fixed below: an earlier version of this test (against the pre-fix code)
// showed item 0 selected 0 times out of 2,000,000 trials.
func TestNonsystematicSmallSumInclusionProbability(t *testing.T) {
	const (
		n         = 10
		trials    = 2000000
		tolerance = 0.01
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

	src := mwc.New(7)
	s := New(weights, src)
	if s == nil {
		t.Fatal("New returned nil")
	}
	if s.t {
		t.Fatal("test weights do not trigger the small-sum (t == false) code path; adjust n/weights")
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

// TestNonsystematicUniformWeightsNotStarved is a dedicated regression test
// for the item-0-starvation bug (same class as succinct.go's, see
// tasks/lessons.md #76): Draw's small-sum rejection test checked
// `bBv.Uint8(k+1, 1)` (the slot after k) instead of `bBv.Uint8(k, 1)` (slot k
// itself) to identify an item's first occurrence, starving item 0 to exactly
// zero selection probability whenever every item's acceptance fraction is
// exactly 0 (e.g. uniform weights). Fixed by changing `k+1` to `k`, mirroring
// succinct.go's fix exactly. With n=5 equal weights and 2,000,000 draws,
// item 0 was observed selected 0 times before the fix.
func TestNonsystematicUniformWeightsNotStarved(t *testing.T) {
	const (
		n         = 5
		trials    = 2000000
		tolerance = 0.01
	)

	weights := make([]uint64, n)
	for i := range weights {
		weights[i] = 1
	}

	src := mwc.New(7)
	s := New(weights, src)
	if s == nil {
		t.Fatal("New returned nil")
	}
	if s.t {
		t.Fatal("test weights do not trigger the small-sum (t == false) code path; adjust n/weights")
	}

	counts := make([]int, n)
	for range trials {
		counts[s.Draw()]++
	}

	expected := 1.0 / float64(n)
	for i, count := range counts {
		actual := float64(count) / float64(trials)
		if math.Abs(actual-expected) > tolerance {
			t.Errorf("item %d: empirical probability %.6f, want %.6f (+/- %.4f)", i, actual, expected, tolerance)
		}
	}
}
