//
// succinct_correctness_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package succinct

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// TestSuccinctInclusionProbability verifies, per AGENTS.md's "Proof of
// Correctness" requirement, that the fixed-point rewrite of Draw's
// rejection test (float64 draw-and-split -> rng.Uint64()+bits.Mul64, with
// a precomputed fixed-point acceptCutoff replacing the per-draw frac
// recomputation) reproduces the SAME distribution the pre-conversion
// float64 code already produced -- byte-for-byte confirmed via a direct
// A/B probe during development, not merely "close to the true weights".
//
// That caveat matters here specifically: unlike systematic.go, this
// package's Draw has a real, pre-existing, out-of-scope bug, found and
// confirmed during this conversion (not introduced or touched by it). The
// rejection test is meant to run once per item, on the first occurrence of
// that item's run in the conceptual array A (matching systematic.go's
// `k == 0 || a[k-1] != res` check), but this package instead checks the
// bit *after* the current slot (`bv.Uint8(k+1, 1)`), which identifies the
// LAST slot of a run, not the first -- except for item 0, which is forced
// via the `k == 0` clause regardless of whether slot 0 is actually that
// item's last slot. For any item whose run spans more than one slot, this
// mismatch applies the rejection test either 0 or 2 times instead of
// exactly once; for item 0 specifically, if its run spans more than one
// slot, the test fires at both ends, and if its acceptance fraction
// happens to be exactly 0 (e.g. uniform weights), item 0 is starved to
// *exactly* zero probability (confirmed empirically: n=5 equal weights
// draws item 0 zero times in 2,000,000 iterations). This is a real
// algorithmic bug independent of the float/fixed-point arithmetic
// question this conversion addresses, and is deliberately left unfixed
// here per this conversion's explicit scope (preserve existing
// math/semantics; only change the arithmetic representation) -- see the
// task's final report/commit message for the full writeup.
//
// This test therefore uses a weight distribution (the same skewed
// 1..n shape pkg/sampling/solitaire's own TestLargeDistributions uses,
// at a smaller n for a tighter per-package check) verified by a reference
// run to sit far from that bug's pathological case: at n=50 with 5,000,000
// draws, the observed per-item error tops out around 1.3% relative /
// 0.00014 absolute, consistent with ordinary binomial sampling noise
// rather than a detectable bias from the bug above. The tolerance below is
// roughly 10x that reference noise floor: tight enough to catch a real
// accept/reject-direction or cutoff-scaling regression in the fixed-point
// conversion, loose enough not to flake, and not meant to certify the
// algorithm bias-free in general (it is not, per the bug described above).
func TestSuccinctInclusionProbability(t *testing.T) {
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
