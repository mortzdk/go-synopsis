//
// bytevector_wordpath_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package bytevector

import (
	"math/rand"
	"testing"
)

// These tests exercise the word-granularity (8-byte) fast paths added to
// OnesInRange, LeadingZerosInRange, TrailingZerosInRange, and the
// byte-aligned fast path added to SetRange, with ranges deliberately chosen
// to start/end mid-word, span whole words, and span multiple words, so the
// bulk word step and its per-byte remainder handling are both covered.
//
// All results are checked against naive, bit-by-bit oracles operating
// directly on a raw []byte buffer (bit 0 of byte i is the LSB, matching
// this package's existing convention), independent of Bytevector's own
// internals, so a bug in the fast path can't be masked by a shared bug in
// the oracle.

func naiveBit(data []byte, pos uint64) uint8 {
	return (data[pos/8] >> (pos % 8)) & 1
}

func naiveOnesInRange(data []byte, offset, width uint64) uint64 {
	var count uint64
	for i := uint64(0); i < width; i++ {
		count += uint64(naiveBit(data, offset+i))
	}
	return count
}

func naiveLeadingZerosInRange(data []byte, offset, width uint64) uint64 {
	var leading uint64
	for i := uint64(0); i < width; i++ {
		if naiveBit(data, offset+i) == 1 {
			break
		}
		leading++
	}
	return leading
}

func naiveTrailingZerosInRange(data []byte, offset, width uint64) uint64 {
	var trailing uint64
	for i := uint64(0); i < width; i++ {
		if naiveBit(data, offset+width-1-i) == 1 {
			break
		}
		trailing++
	}
	return trailing
}

// checkRangeOps compares OnesInRange/LeadingZerosInRange/TrailingZerosInRange
// against the naive oracles for every (offset, width) pair in offsets x
// widths that fits within totalBits.
func checkRangeOps(t *testing.T, name string, raw []byte, totalBits uint64, offsets, widths []uint64) {
	t.Helper()

	bv := New(totalBits)
	copy(bv.data, raw)

	for _, offset := range offsets {
		for _, width := range widths {
			if offset+width > totalBits {
				continue
			}

			wantOnes := naiveOnesInRange(raw, offset, width)
			gotOnes, err := bv.OnesInRange(offset, width)
			if err != nil {
				t.Fatalf("%s: OnesInRange(%d, %d) returned error: %v", name, offset, width, err)
			}
			if gotOnes != wantOnes {
				t.Errorf("%s: OnesInRange(%d, %d) = %d, want %d", name, offset, width, gotOnes, wantOnes)
			}

			wantLeading := naiveLeadingZerosInRange(raw, offset, width)
			gotLeading, err := bv.LeadingZerosInRange(offset, width)
			if err != nil {
				t.Fatalf("%s: LeadingZerosInRange(%d, %d) returned error: %v", name, offset, width, err)
			}
			if gotLeading != wantLeading {
				t.Errorf("%s: LeadingZerosInRange(%d, %d) = %d, want %d", name, offset, width, gotLeading, wantLeading)
			}

			wantTrailing := naiveTrailingZerosInRange(raw, offset, width)
			gotTrailing, err := bv.TrailingZerosInRange(offset, width)
			if err != nil {
				t.Fatalf("%s: TrailingZerosInRange(%d, %d) returned error: %v", name, offset, width, err)
			}
			if gotTrailing != wantTrailing {
				t.Errorf("%s: TrailingZerosInRange(%d, %d) = %d, want %d", name, offset, width, gotTrailing, wantTrailing)
			}
		}
	}
}

// boundaryOffsetsAndWidths returns offsets and widths covering: 0, mid-word,
// word-aligned, and multi-word positions/spans, for a buffer of totalBits
// bits (expected to be several words wide).
func boundaryOffsetsAndWidths(totalBits uint64) (offsets, widths []uint64) {
	offsets = []uint64{0, 1, 3, 7, 8, 9, 15, 16, 31, 32, 63, 64, 65, 70, 100, 127, 128, 129}
	widths = []uint64{0, 1, 3, 7, 8, 9, 15, 16, 17, 31, 32, 33, 63, 64, 65, 100, 127, 128, 129, 191, 192, 193}

	var filtered []uint64
	for _, o := range offsets {
		if o < totalBits {
			filtered = append(filtered, o)
		}
	}
	offsets = filtered

	filtered = nil
	for _, w := range widths {
		if w <= totalBits {
			filtered = append(filtered, w)
		}
	}
	widths = filtered
	return
}

func TestBytevectorWordPathAllZeros(t *testing.T) {
	const totalBits = 300
	raw := make([]byte, (totalBits+7)/8)
	offsets, widths := boundaryOffsetsAndWidths(totalBits)
	checkRangeOps(t, "all-zeros", raw, totalBits, offsets, widths)
}

func TestBytevectorWordPathAllOnes(t *testing.T) {
	const totalBits = 300
	raw := make([]byte, (totalBits+7)/8)
	for i := range raw {
		raw[i] = 0xFF
	}
	offsets, widths := boundaryOffsetsAndWidths(totalBits)
	checkRangeOps(t, "all-ones", raw, totalBits, offsets, widths)
}

func TestBytevectorWordPathSingleBitSetAtEveryPosition(t *testing.T) {
	// Covers a single bit set at every position within and around a word
	// (0..127), so the "found in the bulk word, locate exact bit" branch of
	// LeadingZerosInRange/TrailingZerosInRange is exercised at every
	// possible bit offset within a word.
	const totalBits = 192
	offsets, widths := boundaryOffsetsAndWidths(totalBits)

	for pos := uint64(0); pos < totalBits; pos++ {
		raw := make([]byte, (totalBits+7)/8)
		raw[pos/8] |= 1 << (pos % 8)
		checkRangeOps(t, "single-bit", raw, totalBits, offsets, widths)
	}
}

func TestBytevectorWordPathAlternating(t *testing.T) {
	const totalBits = 300
	raw := make([]byte, (totalBits+7)/8)
	for i := range raw {
		raw[i] = 0xAA // 10101010
	}
	offsets, widths := boundaryOffsetsAndWidths(totalBits)
	checkRangeOps(t, "alternating", raw, totalBits, offsets, widths)
}

func TestBytevectorWordPathRandom(t *testing.T) {
	const totalBits = 300
	rng := rand.New(rand.NewSource(1234))
	offsets, widths := boundaryOffsetsAndWidths(totalBits)

	for trial := 0; trial < 10; trial++ {
		raw := make([]byte, (totalBits+7)/8)
		rng.Read(raw)
		checkRangeOps(t, "random", raw, totalBits, offsets, widths)
	}
}

// TestBytevectorOnesInRangeWordGranularityCount specifically checks a range
// that spans several whole aligned words in the middle, to directly
// exercise the bulk bits.OnesCount64 loop (not just its agreement with the
// oracle, but that it actually covers a multi-word middle region).
func TestBytevectorOnesInRangeWordGranularityCount(t *testing.T) {
	q := New(512)
	for i := 0; i < 8; i++ {
		q.data[i] = 0xFF
	}
	// Range spans bytes 1..6 inclusive in the middle (a mix of a partial
	// start byte, several full words, and a partial end byte).
	ones, err := q.OnesInRange(4, 500)
	if err != nil {
		t.Fatalf("OnesInRange returned error: %v", err)
	}
	// Bits [4, 64) are set among the all-0xFF prefix (60 bits), rest are 0.
	if ones != 60 {
		t.Errorf("expected 60 ones, got %d", ones)
	}
}

// TestBytevectorSetRangeByteAligned verifies the new byte-aligned fast path
// in SetRange against the naive oracle for a variety of byte-aligned
// offsets and widths, including a final partial byte.
func TestBytevectorSetRangeByteAligned(t *testing.T) {
	rng := rand.New(rand.NewSource(99))

	cases := []struct {
		offset uint64
		width  uint64
	}{
		{0, 8},
		{0, 64},
		{8, 16},
		{16, 100},
		{64, 65},
		{64, 129},
		{0, 3},
		{8, 5},
		{32, 37},
	}

	for _, c := range cases {
		data := make([]byte, (c.width+7)/8)
		rng.Read(data)
		// Mask off the unused high bits of the final byte so the input
		// mirrors what a real caller would pass (only `width` meaningful
		// bits across `data`).
		if c.width%8 != 0 {
			lastIdx := len(data) - 1
			data[lastIdx] &= (1 << (c.width % 8)) - 1
		}

		q := New(c.offset + c.width + 64) // pad so no resize path triggers
		if _, err := q.SetRange(c.offset, c.width, data); err != nil {
			t.Fatalf("SetRange(%d, %d) returned error: %v", c.offset, c.width, err)
		}

		for i := uint64(0); i < c.width; i++ {
			want := (data[i/8] >> (i % 8)) & 1
			got, _ := q.Uint8(c.offset+i, 1)
			if got != want {
				t.Fatalf("SetRange(%d, %d): bit %d = %d, want %d", c.offset, c.width, i, got, want)
			}
		}

		// Bits outside the written range must remain untouched (zero, since
		// q started empty).
		for i := uint64(0); i < c.offset; i++ {
			if got, _ := q.Uint8(i, 1); got != 0 {
				t.Fatalf("SetRange(%d, %d): bit %d before range = %d, want 0", c.offset, c.width, i, got)
			}
		}
	}
}

// TestBytevectorSetRangeByteAlignedResize verifies the fast path still
// triggers the dynamic-resize branch correctly when offset+width exceeds
// the current size.
func TestBytevectorSetRangeByteAlignedResize(t *testing.T) {
	q := New(8)
	data := []byte{0xAB, 0xCD, 0xEF}
	if _, err := q.SetRange(8, 24, data); err != nil {
		t.Fatalf("SetRange returned error: %v", err)
	}
	if q.Bits() != 32 {
		t.Fatalf("expected bits to grow to 32, got %d", q.Bits())
	}
	for i, want := range data {
		got, _ := q.Uint8(8+uint64(i)*8, 8)
		if got != want {
			t.Errorf("byte %d: got 0x%X, want 0x%X", i, got, want)
		}
	}
}
