//
// decode_internal_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package rrr

import (
	"math/bits"
	"testing"
)

// oldSelectInBlock is a verbatim re-implementation of the pre-optimization,
// two-pass Select logic this package used to contain: it fully reconstructs
// the block value via decodeOffset (still used by Rank, so it stays in
// production code), then re-scans the decoded value bit-by-bit, counting
// set bits from the LSB upward, to find the target-th one (1-based).
//
// This is kept purely as a permanent differential-testing oracle for
// selectBit (the fused decode+search replacement in rrr.go): the two must
// always agree, since selectBit is supposed to be mathematically equivalent
// to this, just fused into a single pass. Do not "simplify" this away even
// though it duplicates logic that no longer exists in rrr.go - that
// duplication is the point.
func oldSelectInBlock(offset uint16, class uint8, target uint64) uint16 {
	val := decodeOffset(offset, class)
	var pos uint16
	for pos < uint16(BlockSize) {
		if (val>>pos)&1 == 1 {
			target--
			if target == 0 {
				break
			}
		}
		pos++
	}
	return pos
}

// TestSelectBitExhaustive differentially tests selectBit (the fused
// decode+search path used by Select) against oldSelectInBlock (the old,
// separate decode-then-scan path) for every possible BlockSize-bit block
// value (2^15 = 32768, small enough to enumerate exhaustively) and every
// valid target position within each block.
func TestSelectBitExhaustive(t *testing.T) {
	if BlockSize != 15 {
		t.Fatalf("this test assumes BlockSize == 15 to exhaustively enumerate all blocks, got %d", BlockSize)
	}

	const total = 1 << BlockSize // 32768
	for val := 0; val < total; val++ {
		v := uint16(val)
		class := uint8(bits.OnesCount16(v))
		offset := computeOffset(v, class)

		// Sanity check: decodeOffset must round-trip computeOffset's output
		// back to the original value. If this ever fails, the shared decode
		// used by both the oracle and selectBit is broken, and the rest of
		// the comparisons below are meaningless.
		if got := decodeOffset(offset, class); got != v {
			t.Fatalf("decodeOffset(computeOffset(%015b, %d), %d) = %015b, want %015b", v, class, class, got, v)
		}

		for target := uint64(1); target <= uint64(class); target++ {
			want := oldSelectInBlock(offset, class, target)
			got := selectBit(offset, class, target)
			if got != want {
				t.Fatalf("selectBit(offset=%d, class=%d, target=%d) = %d, want %d (block=%015b)",
					offset, class, target, got, want, v)
			}
		}
	}
}

// TestSelectBitAdversarialPatterns specifically exercises the patterns
// called out as most likely to expose off-by-one errors in the MSB->LSB
// walk / LSB-target conversion: all-zeros, all-ones, a single bit set at
// every position, and alternating patterns. These are a subset of what
// TestSelectBitExhaustive already covers, but are kept as individually
// named, fast-to-read cases.
func TestSelectBitAdversarialPatterns(t *testing.T) {
	patterns := map[string]uint16{
		"all-zeros":      0,
		"all-ones":       (1 << BlockSize) - 1,
		"alternating-10": 0b010101010101010,
		"alternating-01": 0b101010101010101,
		"low-half-set":   0b000000001111111,
		"high-half-set":  0b111111100000000,
	}
	for i := 0; i < BlockSize; i++ {
		patterns["single-bit-"+string(rune('a'+i))] = 1 << uint(i)
	}

	for name, v := range patterns {
		class := uint8(bits.OnesCount16(v))
		offset := computeOffset(v, class)

		if got := decodeOffset(offset, class); got != v {
			t.Fatalf("%s: decodeOffset(computeOffset(%015b, %d), %d) = %015b, want %015b", name, v, class, class, got, v)
		}

		for target := uint64(1); target <= uint64(class); target++ {
			want := oldSelectInBlock(offset, class, target)
			got := selectBit(offset, class, target)
			if got != want {
				t.Errorf("%s: selectBit(offset=%d, class=%d, target=%d) = %d, want %d (block=%015b)",
					name, offset, class, target, got, want, v)
			}
		}
	}
}
