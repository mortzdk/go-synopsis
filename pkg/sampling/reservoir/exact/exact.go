//
// exact.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package exact

import (
	"sort"

	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math/bits"
	"unsafe"
)

// Exact implementation for sampling exactly k items without replacement
// using a binary tree of sums.
// Exact is NOT safe for concurrent Draw calls on one instance, and this is
// deferred future work rather than fixed in this release (see
// tasks/lessons.md). Unlike the incidental, purely call-scoped scratch
// fields fixed elsewhere this release (pooled via sync.Pool - see
// pkg/heavyhitter/hierarchical and siblings), scratch/touchedLeaves/
// touchedAncestors here are not incidental: scratch IS the sampler's working
// tree, destructively mutated and then undone in place within a single
// Draw() call (see Draw's doc comment), so two concurrent Draw calls racing
// on scratch mid-mutation can do worse than return a wrong sample - they can
// leave scratch permanently diverged from tree (a corrupted running-sum
// invariant every future Draw call on this instance silently relies on),
// since the undo logic assumes it alone touched exactly the nodes it
// recorded. Pooling scratch per-call (this release's fix pattern) would
// defeat the whole point of this structure (an O(k log n) in-place
// destructive draw with undo, instead of an O(n) copy every call - see
// Draw's doc comment); a real fix needs either a per-instance mutex (cost on
// every Draw, this structure's only operation) or a redesign of the
// destructive-draw-then-undo strategy itself. The same pattern, and the same
// caveat, applies to RSTree (pkg/sampling/reservoir/rstree), which this
// package's undo-log mirrors.
type Exact struct {
	k       int
	n       int
	tree    []float64
	scratch []float64
	leaves  int

	// Undo-log buffers (reused across Draw calls) tracking exactly which
	// nodes of scratch were destructively modified during a draw, so they
	// can be restored without copying the whole tree. touchedLeaves records
	// the leaf index zeroed by each of the k draws; touchedAncestors
	// records every ancestor index whose running sum was updated.
	touchedLeaves    []int
	touchedAncestors []int

	rng urand.Source
}

// New creates a new Exact sampler.
func New(k int, weights []float64, rng urand.Source) *Exact {
	n := len(weights)
	if k <= 0 || n == 0 || k > n {
		return nil
	}

	size := 1
	if n > 1 {
		size = 1 << bits.Len64(uint64(n-1))
	}

	tree := make([]float64, 2*size)
	for i := 0; i < n; i++ {
		tree[size+i] = weights[i]
	}

	for i := size - 1; i > 0; i-- {
		tree[i] = tree[2*i] + tree[2*i+1]
	}

	scratch := make([]float64, len(tree))
	copy(scratch, tree)

	// levels is the depth of the tree from a leaf up to (but not including)
	// the root, i.e. log2(size); each draw touches at most that many
	// ancestor nodes.
	levels := 0
	if size > 1 {
		levels = bits.Len64(uint64(size)) - 1
	}

	return &Exact{
		k:                k,
		n:                n,
		tree:             tree,
		scratch:          scratch,
		leaves:           size,
		touchedLeaves:    make([]int, 0, k),
		touchedAncestors: make([]int, 0, k*levels),
		rng:              rng,
	}
}

// Draw returns a sample of exactly k unique indices.
//
// The underlying Wong-Easton (1980) binary-tree-of-sums draw (same
// tree-descent, same ancestor-sum update rule) is unchanged. What changed is
// how the destructive modifications made to e.scratch while sampling are
// undone before returning: instead of eagerly copying the entire 2*size
// tree into scratch on every call (O(n)), an undo-log of exactly which leaf
// and ancestor indices were touched is kept, and only those are restored
// (O(k log n)). This mirrors the pathTracker pattern used by RSTree, adapted
// to this package's (non-bucketed) binary tree: scratch is invariant to be
// bit-identical to tree before every Draw() call, both on first use (seeded
// via copy in New) and after every subsequent Draw() (restored below).
func (e *Exact) Draw() []uint64 {
	sampled := make([]uint64, 0, e.k)
	touchedLeaves := e.touchedLeaves[:0]
	touchedAncestors := e.touchedAncestors[:0]

	for i := 0; i < e.k; i++ {
		total := e.scratch[1]
		if total <= 0 {
			break
		}

		r := e.rng.Float64() * total
		idx := 1

		for idx < e.leaves {
			left := e.scratch[2*idx]
			if r < left {
				idx = 2 * idx
			} else {
				r -= left
				idx = 2*idx + 1
			}
		}

		res := uint64(idx - e.leaves)
		sampled = append(sampled, res)

		// Remove the sampled item by setting its weight to 0 and updating the tree
		touchedLeaves = append(touchedLeaves, idx)
		e.scratch[idx] = 0
		for idx > 1 {
			idx /= 2
			e.scratch[idx] = e.scratch[2*idx] + e.scratch[2*idx+1]
			touchedAncestors = append(touchedAncestors, idx)
		}
	}

	// Undo: restore every touched leaf to its original weight, then
	// recompute every touched ancestor's sum bottom-up. Ancestor indices are
	// processed in descending order so that, for any node, both of its
	// children (which always have a strictly larger index in this array
	// layout) have already been finalized - either restored above (if
	// touched) or left untouched since Draw started (if not) - before the
	// node's own sum is recomputed. Duplicates (a shared ancestor touched by
	// more than one of the k draws) are harmless: recomputation is
	// idempotent once children are correct.
	for _, leafIdx := range touchedLeaves {
		e.scratch[leafIdx] = e.tree[leafIdx]
	}

	sort.Sort(sort.Reverse(sort.IntSlice(touchedAncestors)))
	for _, aIdx := range touchedAncestors {
		e.scratch[aIdx] = e.scratch[2*aIdx] + e.scratch[2*aIdx+1]
	}

	e.touchedLeaves = touchedLeaves[:0]
	e.touchedAncestors = touchedAncestors[:0]

	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (e *Exact) Space() uint64 {
	return uint64(unsafe.Sizeof(*e)) + uint64(len(e.tree))*8 + uint64(len(e.scratch))*8 +
		uint64(cap(e.touchedLeaves))*8 + uint64(cap(e.touchedAncestors))*8
}
