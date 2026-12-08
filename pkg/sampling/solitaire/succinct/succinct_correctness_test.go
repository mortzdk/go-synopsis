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
// Correctness" requirement, that Draw()'s distribution matches the target
// weights to within ordinary binomial sampling noise, using the same
// skewed 1..n shape pkg/sampling/solitaire's own TestLargeDistributions
// uses, at a smaller n for a tighter per-package check: at n=50 with
// 5,000,000 draws, the observed per-item error tops out around 1.3%
// relative / 0.00014 absolute. The tolerance below is roughly 10x that
// reference noise floor.
//
// See TestSuccinctUniformWeightsNotStarved for the regression test
// covering this package's previously-starved item-0-under-uniform-weights
// bug (see tasks/lessons.md #76), now fixed: Draw's rejection test checks
// `bv.Uint8(k, 1)` (slot k itself) rather than `bv.Uint8(k+1, 1)` (the
// following slot) to identify an item's first occurrence in the
// conceptual array, matching systematic.go's `k == 0 || a[k-1] != res`
// check.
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

// TestSuccinctUniformWeightsNotStarved is a regression test for a
// previously real bug (tasks/lessons.md #76): under uniform weights, every
// item's acceptance fraction is exactly 0, which used to make item 0
// doubly subject to Draw's rejection test (once via the forced `k == 0`
// case, again via the buggy `bv.Uint8(k+1, 1)` check firing at item 0's
// actual last slot) while every other item was tested once at the wrong
// (last, not first) slot -- starving item 0 to exactly zero selections.
// With n=5 equal weights and 2,000,000 draws, item 0 was observed selected
// 0 times before the fix; this asserts every item, including item 0, is
// now selected close to its true 1/n probability.
func TestSuccinctUniformWeightsNotStarved(t *testing.T) {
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
