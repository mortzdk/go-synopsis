//
// varopt_correctness_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package varopt_test

import (
	"math"
	"sort"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/varopt"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// solveReferenceTau computes the true VarOpt threshold for a fixed weight
// multiset and reservoir size k directly from its definition (Cohen et al.
// 2008, condition (i): the unique tau such that
// sum_i min(1, w_i/tau) = k), independent of the streaming algorithm under
// test. This is the standard "water-filling" solution: sort weights
// descending and try increasing counts m of "large" items (contributing 1
// each) until the remaining "light" items' average, tau = sum(light)/(k-m),
// is consistent with the large/light split it implies (every large item's
// weight exceeds tau, every light item's weight does not).
func solveReferenceTau(weights []float64, k int) float64 {
	n := len(weights)
	sorted := append([]float64(nil), weights...)
	sort.Sort(sort.Reverse(sort.Float64Slice(sorted)))

	total := 0.0
	for _, w := range sorted {
		total += w
	}

	remaining := total
	for m := 0; m < n; m++ {
		denom := k - m
		if denom <= 0 {
			break
		}
		tau := remaining / float64(denom)
		largeOK := m == 0 || sorted[m-1] > tau
		lightOK := m == n || sorted[m] <= tau
		if largeOK && lightOK {
			return tau
		}
		remaining -= sorted[m]
	}
	return 0
}

// TestVaropt_TauIsDeterministic verifies, per AGENTS.md's "Proof of
// Correctness" requirement, a foundational structural property of VarOpt_k
// proved in the paper (Lemma 8): the final threshold tau depends only on
// the multiset of weights seen, not on any of the algorithm's internal
// random discard choices. This is what makes the item-level inclusion
// probability min(1, w_i/tau) well-defined and testable below - if tau
// varied randomly across runs, there would be no single target probability
// to check against.
func TestVaropt_TauIsDeterministic(t *testing.T) {
	k := 8
	weights := heterogeneousWeights(40)
	want := solveReferenceTau(weights, k)

	for seed := range uint64(500) {
		src := mwc.New(seed + 1)
		v := varopt.New[int](k, src)
		for i, w := range weights {
			v.Update(i, w)
		}
		if got := v.Tau(); math.Abs(got-want) > 1e-9 {
			t.Fatalf("seed %d: tau = %.12f, want %.12f (reference, solved independently of the streaming algorithm)", seed, got, want)
		}
	}
}

// TestVaropt_InclusionProbability verifies, per AGENTS.md's "Proof of
// Correctness" requirement, that every item's empirical marginal inclusion
// probability converges to min(1, w_i/tau), tau being this exact weight
// multiset's unique VarOpt threshold (solved independently above). The
// tolerance was calibrated with a throwaway reference simulation (not
// committed) at this exact n/k/trial count: the correct implementation's
// observed max absolute error was ~0.006-0.009 across repeated runs, while
// deliberately reintroducing the "prose" (no -1) threshold formula bug this
// implementation documents resolving - tau_new = W/(|T|+|X|) instead of
// W/(|T|+|X|-1) - inflated the threshold-vs-reference discrepancy to
// multiple tenths (tau collapsed from 36 to ~3.6 on this exact weight set),
// i.e. roughly two orders of magnitude above the tolerance below. The
// tolerance is set comfortably above the correct implementation's inherent
// Monte-Carlo noise while remaining far below what either that bug or a
// reversed discard-probability direction would produce.
func TestVaropt_InclusionProbability(t *testing.T) {
	const (
		k         = 8
		trials    = 20000
		tolerance = 0.03
	)
	weights := heterogeneousWeights(40)
	tau := solveReferenceTau(weights, k)

	counts := make([]int, len(weights))
	for seed := range uint64(trials) {
		src := mwc.New(seed + 1)
		v := varopt.New[int](k, src)
		for i, w := range weights {
			v.Update(i, w)
		}
		for _, item := range v.Draw() {
			counts[item]++
		}
	}

	for i, w := range weights {
		want := math.Min(1, w/tau)
		got := float64(counts[i]) / float64(trials)
		if diff := math.Abs(got - want); diff > tolerance {
			t.Errorf("item %d (weight %.2f): empirical inclusion probability %.4f, want %.4f (+/- %.4f)", i, w, got, want, tolerance)
		}
	}
}

// heterogeneousWeights builds a weight mix with three distinct tiers (some
// certain-to-be-included "heavy" items, some mid-weight items, and many
// light items), so the test exercises both the L (large/certain) and T
// (small/probabilistic) code paths together.
func heterogeneousWeights(n int) []float64 {
	weights := make([]float64, n)
	for i := range weights {
		switch {
		case i%10 == 0:
			weights[i] = 50.0
		case i%3 == 0:
			weights[i] = 10.0
		default:
			weights[i] = 1.0
		}
	}
	return weights
}

// TestVaropt_ReservoirSizeInvariant verifies, per AGENTS.md's "Proof of
// Correctness" requirement, the basic size invariant every reservoir
// sampler must satisfy: at any point in the stream the reservoir holds
// exactly min(k, itemsSeenSoFar) items (the fill phase keeps growing it one
// item at a time until it reaches k; thereafter every Update both adds and
// discards exactly one item, so the size is pinned at k), and never
// exceeds k.
func TestVaropt_ReservoirSizeInvariant(t *testing.T) {
	k := 10
	src := mwc.New(7)
	v := varopt.New[int](k, src)

	for i := range 500 {
		v.Update(i, float64(1+i%17))
		size := len(v.Draw())
		want := min(k, i+1)
		if size != want {
			t.Fatalf("after %d updates: reservoir size = %d, want %d", i+1, size, want)
		}
		if size > k {
			t.Fatalf("after %d updates: reservoir size %d exceeds k=%d", i+1, size, k)
		}
	}
}
