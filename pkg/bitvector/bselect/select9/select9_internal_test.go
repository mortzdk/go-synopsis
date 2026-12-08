//
// select9_internal_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package bselect9

import (
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

// secondaryIndexedBlockCount returns how many primary blocks were given an
// explicit secondary inventory entry (as opposed to noSecondary, meaning
// "fall back to the linear scan"). This is a white-box accessor used only by
// tests, so the sparse code path added by the secondary index has real
// coverage, not just the dense fallback.
func (s *Select9) secondaryIndexedBlockCount() int {
	n := 0
	for _, off := range s.secOffset {
		if off != noSecondary {
			n++
		}
	}
	return n
}

// TestSecondaryIndexTriggersForSparseBitmaps verifies that, for a
// sufficiently sparse and large bitmap, at least one primary block actually
// gets a secondary inventory entry (span >= secondaryWordSpanThreshold),
// exercising the O(1) array-index path in Select rather than only the
// pre-existing linear-scan fallback.
func TestSecondaryIndexTriggersForSparseBitmaps(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	size := uint64(2_000_000)
	bv := wordvector.New(size)

	// 0.01% density: on average one bit every 10,000 positions, so a
	// 512-one primary block spans roughly 5,120,000 bits ~= 80,000 words,
	// far above any reasonable threshold.
	for i := uint64(0); i < size; i++ {
		if r.Float64() < 0.0001 {
			bv.SetUint8(i, 1, 1)
		}
	}

	s := New(bv)

	if got := s.secondaryIndexedBlockCount(); got == 0 {
		t.Fatalf("expected at least one secondary-indexed block for a sparse bitmap, got 0 (secOffset len=%d, secPos len=%d)", len(s.secOffset), len(s.secPos))
	}
	if len(s.secPos) == 0 {
		t.Fatalf("expected secPos to be populated for a sparse bitmap, got empty")
	}
}

// TestSecondaryIndexSkippedForDenseBitmaps verifies the complementary case:
// a dense bitmap (every primary block's span is small) should not pay for
// any secondary inventory at all.
func TestSecondaryIndexSkippedForDenseBitmaps(t *testing.T) {
	size := uint64(100000)
	bv := wordvector.New(size)
	for i := uint64(0); i < size; i++ {
		bv.SetUint8(i, 1, 1)
	}

	s := New(bv)

	if got := s.secondaryIndexedBlockCount(); got != 0 {
		t.Fatalf("expected no secondary-indexed blocks for an all-ones (fully dense) bitmap, got %d", got)
	}
	if len(s.secPos) != 0 {
		t.Fatalf("expected secPos to be empty for a dense bitmap, got len=%d", len(s.secPos))
	}
}

// TestThresholdBoundaryBlocks verifies correctness when a primary block's
// span lands exactly on secondaryWordSpanThreshold (the boundary condition:
// "at or above the threshold" must use the secondary index, not the scan).
func TestThresholdBoundaryBlocks(t *testing.T) {
	// Construct a bitmap where ones are spaced so each primary block's span
	// is exactly secondaryWordSpanThreshold words: step (512) ones, spread
	// evenly across exactly secondaryWordSpanThreshold*64 bits per block.
	const step = 512
	blockBits := secondaryWordSpanThreshold * 64
	numBlocks := uint64(10)
	size := numBlocks * uint64(blockBits)

	bv := wordvector.New(size)
	var expected []uint64

	spacing := uint64(blockBits) / step
	if spacing == 0 {
		spacing = 1
	}
	for b := uint64(0); b < numBlocks; b++ {
		base := b * uint64(blockBits)
		for k := uint64(0); k < step; k++ {
			pos := base + k*spacing
			if pos >= size {
				break
			}
			bv.SetUint8(pos, 1, 1)
			expected = append(expected, pos)
		}
	}

	s := New(bv)

	for j := uint64(1); j <= uint64(len(expected)); j++ {
		got := s.Select(j)
		want := expected[j-1] + 1
		if got != want {
			t.Fatalf("Select(%d) = %d, want %d", j, got, want)
		}
	}
}
