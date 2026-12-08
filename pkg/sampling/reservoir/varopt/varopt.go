//
// varopt.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package varopt implements VarOpt_k streaming reservoir sampling: Cohen,
// Duffield, Kaplan, Lund & Thorup, "Stream sampling for variance-optimal
// estimation of subset sums" (arXiv:0803.0473, 2008). VarOpt_k maintains a
// size-k reservoir that is simultaneously unbiased (every item's inclusion
// probability is min(1, w_i/tau) for the reservoir's own threshold tau) and
// variance-optimal among all unbiased, fixed-size-k sampling schemes for
// subset-sum estimation (no positive covariances between any two items'
// Horvitz-Thompson estimators).
//
// This package implements the paper's Section 4.3 "simpler and faster
// amortized implementation": the reservoir is split into a set L of "large"
// items (weight above the current threshold tau, held in the varoptHeap
// min-heap keyed by weight) and a set T of "small" items (weight exactly
// tau, held as a bare slice). Because every item in T shares one implicit
// adjusted weight - the scalar tau - the struct stores tau once instead of
// rewriting a per-item weight field on every update; T itself never needs a
// weight-bearing wrapper. See Equation (7) (Section 4.1) and the Section 4.3
// pseudocode (Algorithm 1) for the derivation of the threshold update
// tau_new = W/(|T|+|X|-1), and Equation (9) for the L-to-X move condition.
//
// Complexity: the paper's Theorem 15 proves O(log log k) amortized time
// over any k consecutive items, but only when L is backed by Thorup's
// specialized integer/floating-point priority queue (a separate paper, not
// implemented here). With the ordinary binary min-heap used by this
// package (varoptHeap, O(log k) push/pop), the honest bound this
// implementation achieves is O(log k) amortized per item: Theorem 15's own
// argument - that across any k consecutive stream items the heap sees only
// O(k) total push/pop operations - still holds independently of the heap
// implementation, so the number of O(log k) heap operations per item is
// O(1) amortized, giving O(log k) amortized processing time overall. This
// is still an asymptotic improvement over a naive O(k) per-item scan.
package varopt

import (
	"math"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// itemWithWeight pairs an item with its own real weight. Used for members
// of L (whose adjusted weight equals their real weight) and transiently for
// the per-update "X" working set; items in T never need this wrapper since
// their adjusted weight is always the shared scalar tau.
type itemWithWeight[T any] struct {
	item   T
	weight float64
}

// varoptHeap is a binary min-heap over itemWithWeight[T], ordered by
// weight, giving O(log k) push/pop and O(1) peek-min.
type varoptHeap[T any] []itemWithWeight[T]

func heapPush[T any](h *varoptHeap[T], x itemWithWeight[T]) {
	*h = append(*h, x)
	up(h, len(*h)-1)
}

func heapPop[T any](h *varoptHeap[T]) itemWithWeight[T] {
	n := len(*h) - 1
	(*h)[0], (*h)[n] = (*h)[n], (*h)[0]
	down(h, 0, n)
	x := (*h)[n]
	var zero itemWithWeight[T]
	(*h)[n] = zero
	*h = (*h)[:n]
	return x
}

func up[T any](h *varoptHeap[T], j int) {
	for {
		i := (j - 1) / 2
		if i == j || !((*h)[j].weight < (*h)[i].weight) {
			break
		}
		(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
		j = i
	}
}

func down[T any](h *varoptHeap[T], i0, n int) {
	i := i0
	for {
		j1 := 2*i + 1
		if j1 >= n || j1 < 0 {
			break
		}
		j := j1
		if j2 := j1 + 1; j2 < n && (*h)[j2].weight < (*h)[j].weight {
			j = j2
		}
		if !((*h)[j].weight < (*h)[i].weight) {
			break
		}
		(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
		i = j
	}
}

// Varopt implements Cohen, Duffield, Kaplan, Lund & Thorup's VarOpt_k
// variance-optimal reservoir sampling (arXiv:0803.0473, 2008), Section 4.3's
// priority-queue-based amortized algorithm. See the package doc comment for
// the complexity bound actually achieved (O(log k) amortized, not the
// paper's O(log log k) headline figure, which requires a different
// specialized priority queue).
type Varopt[T any] struct {
	k int

	l *varoptHeap[T] // "large" items: weight > tau, min-heap keyed by weight
	t []T            // "small" items: implicit adjusted weight == tau for every member

	tau float64 // shared adjusted weight of every item in t

	// xBuf is a reusable scratch buffer for the per-update "X" working set
	// (items moved out of L, plus possibly the new item), sized to avoid
	// per-call allocation on the hot path.
	xBuf []itemWithWeight[T]

	rng urand.Source
}

// New creates a new VarOpt_k sampler with reservoir size k.
func New[T any](k int, rng urand.Source) *Varopt[T] {
	if k <= 0 {
		return nil
	}
	l := make(varoptHeap[T], 0, k)
	return &Varopt[T]{
		k:    k,
		l:    &l,
		t:    make([]T, 0, k),
		tau:  0.0,
		xBuf: make([]itemWithWeight[T], 0, k+1),
		rng:  rng,
	}
}

// Tau returns the sampler's current threshold: every item in T has implicit
// adjusted weight tau, and every item's marginal inclusion probability is
// min(1, w_i/tau). Exposed primarily so correctness tests (and callers
// doing subset-sum estimation per the paper) can inspect the estimator
// without reaching into unexported fields.
func (v *Varopt[T]) Tau() float64 {
	return v.tau
}

// Update adds an item to the reservoir with a given weight, per the paper's
// Section 4.3 Algorithm 1.
func (v *Varopt[T]) Update(item T, weight float64) {
	if weight <= 0 || math.IsNaN(weight) {
		return
	}

	// Fill phase: while the reservoir is not yet full, every new item goes
	// straight into L with its own weight as adjusted weight (the paper's
	// initialization: "while |L| < k do include each new item i in L").
	if len(*v.l)+len(v.t) < v.k {
		heapPush(v.l, itemWithWeight[T]{item: item, weight: weight})
		return
	}

	x := v.xBuf[:0]
	w := v.tau * float64(len(v.t))

	if weight > v.tau {
		heapPush(v.l, itemWithWeight[T]{item: item, weight: weight})
	} else {
		x = append(x, itemWithWeight[T]{item: item, weight: weight})
		w += weight
	}

	// Move items from L into X as long as Equation (9) holds: the current
	// heap-min h may move from L to X iff W >= w_h * (|T|+|X|-1).
	for len(*v.l) > 0 {
		h := (*v.l)[0]
		denom := float64(len(v.t) + len(x) - 1)
		if w >= h.weight*denom {
			heapPop(v.l)
			x = append(x, h)
			w += h.weight
		} else {
			break
		}
	}

	// New threshold: tau_new = W / (|T|+|X|-1), the count of survivors
	// after the single discard that happens next (Equation (7), Section
	// 4.1; also what the paper's own Algorithm 1 pseudocode literally
	// computes, "t <- W/(|T|+|X|-1)", even though the surrounding prose
	// paragraph in Section 4.3 drops the -1 - an inconsistency resolved
	// here in favor of the proven Eq. (7) and the verbatim pseudocode).
	newTau := w / float64(len(v.t)+len(x)-1)

	// Discard exactly one item: with probability proportional to
	// (1 - w_x/newTau) for each item x in X, the discard happens inside X;
	// otherwise it falls back to a uniform random discard among the OLD T
	// items (valid because every old T item already shares the same
	// adjusted weight, the old threshold, before this round).
	wX := 0.0
	for _, it := range x {
		wX += it.weight
	}

	r := v.rng.Float64()
	discardInX := len(x) > 0 && (float64(len(x))-wX/newTau) > r

	if discardInX {
		discardIdx := -1
		cum := 0.0
		for i := range x {
			cum += 1 - x[i].weight/newTau
			if cum > r {
				discardIdx = i
				break
			}
		}
		// Defensive fallback for floating-point edge cases where the
		// accumulated sum never quite exceeds r.
		if discardIdx == -1 {
			discardIdx = len(x) - 1
		}
		last := len(x) - 1
		x[discardIdx] = x[last]
		x = x[:last]
	} else if len(v.t) > 0 {
		idx := int(v.rng.Float64() * float64(len(v.t)))
		if idx >= len(v.t) {
			idx = len(v.t) - 1
		}
		last := len(v.t) - 1
		v.t[idx] = v.t[last]
		v.t = v.t[:last]
	} else if len(x) > 0 {
		// Unreachable in a valid run (see package-level analysis: with
		// k>=1, |T|+|X| can only be 1 immediately after X gains its first
		// member, and the move loop above always keeps moving L's min in
		// that state, so by the time we reach this point |T|+|X| >= 2).
		// Kept as a defensive fallback rather than relying on that proof.
		x = x[:len(x)-1]
	}

	v.tau = newTau
	// Move the survivors of X into T as bare items: their individual
	// weights are discarded here, since once in T every item's adjusted
	// weight is implicitly the shared scalar tau.
	for _, it := range x {
		v.t = append(v.t, it.item)
	}
	v.xBuf = x[:0]
}

// Draw returns the current reservoir.
func (v *Varopt[T]) Draw() []T {
	samples := make([]T, 0, len(*v.l)+len(v.t))
	for _, it := range *v.l {
		samples = append(samples, it.item)
	}
	samples = append(samples, v.t...)
	return samples
}

// Reset clears the reservoir.
func (v *Varopt[T]) Reset() {
	clear(*v.l)
	*v.l = (*v.l)[:0]
	clear(v.t)
	v.t = v.t[:0]
	v.tau = 0.0
}
