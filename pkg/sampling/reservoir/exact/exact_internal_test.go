//
// exact_internal_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package exact

import (
	"math/bits"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// TestDrawRestoresScratchExactly validates the undo-log restoration, one of
// Draw's two restore strategies (see Draw's doc comment) - the other,
// drawEagerCopy, intentionally does not maintain this invariant (it copies
// fresh at the start of the *next* call instead), so this test forces
// e.useUndoLog = true after construction rather than relying on New's
// threshold, which would route some of these small n/k combinations to
// drawEagerCopy instead. The invariant that must hold both before the first
// Draw() and after every subsequent Draw() is that e.scratch is
// bit-identical to e.tree - i.e. exactly what a fresh copy(scratch, tree)
// would have produced.
//
// This is a stronger and more direct check than comparing against a
// parallel old-copy-based implementation: it proves the undo-log reverses
// every destructive modification made while sampling, for every seed and
// tree size exercised. Floating point addition is deterministic for
// identical operands, so recomputing a touched ancestor's sum from
// bit-identical children must reproduce the bit-identical original sum -
// an exact (non-tolerance) comparison is therefore the right check.
func TestDrawRestoresScratchExactly(t *testing.T) {
	sizes := []int{1, 2, 3, 5, 8, 17, 64, 200, 1000}
	seeds := []uint64{1, 2, 3, 7, 42, 12345, 999999}

	for _, n := range sizes {
		for _, seed := range seeds {
			weights := make([]float64, n)
			g := mwc.New(seed ^ uint64(n)*2654435761)
			for i := range weights {
				weights[i] = g.Float64()*100 + 0.001
			}

			for _, k := range []int{1, 2, 3, n} {
				if k > n {
					continue
				}

				rng := mwc.New(seed)
				e := New(k, weights, rng)
				if e == nil {
					t.Fatalf("New returned nil for n=%d k=%d", n, k)
				}
				if !e.useUndoLog {
					e.useUndoLog = true
					e.touchedLeaves = make([]int, 0, k)
					levels := 0
					if e.leaves > 1 {
						levels = bits.Len64(uint64(e.leaves)) - 1
					}
					e.touchedAncestors = make([]int, 0, k*levels)
				}

				// Invariant must hold immediately after construction.
				assertScratchMatchesTree(t, e, n, k, -1)

				for draw := 0; draw < 50; draw++ {
					_ = e.Draw()
					assertScratchMatchesTree(t, e, n, k, draw)
				}
			}
		}
	}
}

func assertScratchMatchesTree(t *testing.T, e *Exact, n, k, draw int) {
	t.Helper()
	if len(e.scratch) != len(e.tree) {
		t.Fatalf("n=%d k=%d draw=%d: scratch length %d != tree length %d", n, k, draw, len(e.scratch), len(e.tree))
	}
	for i := range e.tree {
		if e.scratch[i] != e.tree[i] {
			t.Fatalf("n=%d k=%d draw=%d: scratch[%d]=%v != tree[%d]=%v (undo-log failed to fully restore scratch)",
				n, k, draw, i, e.scratch[i], i, e.tree[i])
		}
	}
}
