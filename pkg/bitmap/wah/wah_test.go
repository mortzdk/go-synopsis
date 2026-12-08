//
// wah_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package wah_test

import (
	"bytes"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap/wah"
)

func TestWAHBitmap_Basic(t *testing.T) {
	b := wah.New()

	if b.Contains(42) {
		t.Error("New bitmap should not contain 42")
	}

	if !b.Add(42) {
		t.Error("Expected Add(42) to return true")
	}

	if b.Add(42) {
		t.Error("Expected redundant Add(42) to return false")
	}

	if !b.Contains(42) {
		t.Error("Expected Contains(42) to be true")
	}

	if b.Cardinality() != 1 {
		t.Errorf("Expected cardinality 1, got %d", b.Cardinality())
	}

	if !b.Remove(42) {
		t.Error("Expected Remove(42) to return true")
	}

	if b.Contains(42) {
		t.Error("Expected Contains(42) to be false after removal")
	}

	if b.Cardinality() != 0 {
		t.Errorf("Expected cardinality 0, got %d", b.Cardinality())
	}
}

func TestWAHBitmap_CompressionDecompression(t *testing.T) {
	b := wah.New()

	// Add sparse values
	b.Add(10)
	b.Add(100)
	b.Add(1000)

	bv := b.Decompress()
	data := bv.Data()
	if len(data) == 0 {
		t.Fatal("Decompressed data should not be empty")
	}

	// Verify bits in decompressed data
	checkBit := func(x uint64) bool {
		byteIdx := x / 8
		bitIdx := x % 8
		if byteIdx >= uint64(len(data)) {
			return false
		}
		return (data[byteIdx] & (1 << bitIdx)) != 0
	}

	if !checkBit(10) || !checkBit(100) || !checkBit(1000) {
		t.Error("Decompressed byte slice does not have expected bits set")
	}

	// Create another WAH and compress it with the same data
	b2 := wah.New()
	b2.Compress(data, 1001)

	if !b2.Contains(10) || !b2.Contains(100) || !b2.Contains(1000) {
		t.Error("Recompressed WAH does not contain the same bits")
	}

	bv2 := b2.Decompress()
	data2 := bv2.Data()
	if !bytes.Equal(data, data2) {
		t.Error("Decompressed representations differ after compression-decompression cycle")
	}
}

// TestWAHBitmap_CompressDecompressRoundTripFuzz exercises Compress/
// Decompress's batched block I/O (the Bytevector-backed Uint32 block reads
// in Compress, and Decompress's writeLiteral/fillBits bulk writers) against
// many randomized inputs, including numBits values that are NOT multiples of
// the 31-bit block width, so the final-block bit-by-bit fallback path is
// also hit. For every trial, the decompressed byte slice must be
// bit-for-bit identical to the original input (restricted to [0, numBits)),
// and every bit must also agree with Contains/Rank/Select on the compressed
// structure itself.
func TestWAHBitmap_CompressDecompressRoundTripFuzz(t *testing.T) {
	rng := rand.New(rand.NewSource(20261208))

	bitAt := func(data []byte, x uint64) bool {
		byteIdx := x / 8
		bitIdx := x % 8
		if byteIdx >= uint64(len(data)) {
			return false
		}
		return (data[byteIdx]>>bitIdx)&1 != 0
	}

	for trial := 0; trial < 300; trial++ {
		// A mix of tiny, mid-sized (a few blocks), and larger (many fill/
		// literal words) bit-lengths, deliberately including non-multiples
		// of 31.
		var numBits uint64
		switch trial % 4 {
		case 0:
			numBits = uint64(rng.Intn(40)) // sub-block and single-block sizes
		case 1:
			numBits = uint64(31*rng.Intn(20) + rng.Intn(31)) // several blocks, misaligned tail
		case 2:
			numBits = uint64(31 * (rng.Intn(50) + 1)) // block-aligned
		default:
			numBits = uint64(rng.Intn(5000))
		}

		data := make([]byte, (numBits+7)/8)
		rng.Read(data)

		// Bias the data toward long runs of all-0/all-1 bytes so fill-run
		// bulk fills are actually exercised, not just literal words.
		if trial%3 == 0 {
			for i := range data {
				if rng.Intn(3) == 0 {
					data[i] = 0x00
				} else if rng.Intn(3) == 0 {
					data[i] = 0xFF
				}
			}
		}

		b := wah.New()
		b.Compress(data, numBits)

		decompressed := b.Decompress().Data()

		var wantCard uint64
		for x := uint64(0); x < numBits; x++ {
			want := bitAt(data, x)
			if want {
				wantCard++
			}
			if got := bitAt(decompressed, x); got != want {
				t.Fatalf("trial %d (numBits=%d): decompressed bit %d = %v, want %v", trial, numBits, x, got, want)
			}
			if got := b.Contains(x); got != want {
				t.Fatalf("trial %d (numBits=%d): Contains(%d) = %v, want %v", trial, numBits, x, got, want)
			}
		}

		if b.Cardinality() != wantCard {
			t.Fatalf("trial %d (numBits=%d): Cardinality() = %d, want %d", trial, numBits, b.Cardinality(), wantCard)
		}

		if wantCard > 0 {
			var rank uint64
			for x := uint64(0); x < numBits; x++ {
				if bitAt(data, x) {
					rank++
				}
				if got := b.Rank(x); got != rank {
					t.Fatalf("trial %d (numBits=%d): Rank(%d) = %d, want %d", trial, numBits, x, got, rank)
				}
			}

			k := uint64(1)
			for x := uint64(0); x < numBits; x++ {
				if !bitAt(data, x) {
					continue
				}
				sel, err := b.Select(k)
				if err != nil {
					t.Fatalf("trial %d (numBits=%d): Select(%d) error: %v", trial, numBits, k, err)
				}
				if sel != x {
					t.Fatalf("trial %d (numBits=%d): Select(%d) = %d, want %d", trial, numBits, k, sel, x)
				}
				k++
			}
		}
	}
}

// TestWAHBitmap_AddHugeGapNoCorruption reproduces a silent data-corruption
// bug: a single fill word can only encode up to 0x3FFFFFFF blocks (its
// 30-bit fill-length field), but Add's append path built the fallback fill
// word as (1<<31)|uint32(gapBlocks) with no cap or split. For gapBlocks with
// bit 30 or 31 set (reachable at x >= ~33.3 billion), those high bits
// collided with the fill-marker/fill-type bits, producing a corrupted word
// that silently lost the bit being added.
func TestWAHBitmap_AddHugeGapNoCorruption(t *testing.T) {
	b := wah.New()

	// gapBlocks = 2^30 exactly: uint32(gapBlocks) == 0x40000000, which used
	// to collide with the fill-type bit (30) when OR'd with the fill marker.
	const gapBlocks = uint64(1) << 30
	x := gapBlocks * 31

	if !b.Add(x) {
		t.Fatal("Add(x) returned false unexpectedly")
	}
	if !b.Contains(x) {
		t.Error("Contains(x) = false after Add(x), want true (bit lost to fill-length overflow corruption)")
	}
	if b.Cardinality() != 1 {
		t.Errorf("Cardinality() = %d, want 1", b.Cardinality())
	}

	// Gap spans multiple max-length fill words (2.5 * 0x3FFFFFFF blocks):
	// confirms the chunk-splitting itself produces a consistent bitmap.
	b2 := wah.New()
	const bigGapBlocks = uint64(0x3FFFFFFF)*2 + uint64(0x3FFFFFFF)/2
	x2 := bigGapBlocks * 31

	if !b2.Add(x2) {
		t.Fatal("Add(x2) returned false unexpectedly")
	}
	if !b2.Contains(x2) {
		t.Error("Contains(x2) = false after Add(x2), want true")
	}
	if b2.Cardinality() != 1 {
		t.Errorf("Cardinality() = %d, want 1", b2.Cardinality())
	}
	// Nothing inside the gap should read as set.
	for _, probe := range []uint64{0, x2 / 2, x2 - 1} {
		if b2.Contains(probe) {
			t.Errorf("Contains(%d) = true, want false (inside the gap)", probe)
		}
	}
}

// TestWAHBitmap_CompressUpdatesCardinality reproduces a stale-cardinality
// bug: Compress() set w.words and w.numBits but never touched
// w.cardinality, so a direct call to the public Compress() method (as
// opposed to going through Union/Intersection, which separately recompute
// and overwrite it) left Cardinality()/Select() out of sync with the
// compressed data.
func TestWAHBitmap_CompressUpdatesCardinality(t *testing.T) {
	b := wah.New()
	data := []byte{0b00010101} // bits 0, 2, 4 set -> 3 ones
	b.Compress(data, 8)

	if b.Cardinality() != 3 {
		t.Errorf("Cardinality() = %d, want 3", b.Cardinality())
	}
	if !b.Contains(0) || !b.Contains(2) || !b.Contains(4) {
		t.Error("Contains mismatch after Compress")
	}
	if _, err := b.Select(3); err != nil {
		t.Errorf("Select(3) failed: %v", err)
	}

	// Recompressing a reused bitmap must not carry over the old count.
	b.Compress([]byte{0b00000001}, 8)
	if b.Cardinality() != 1 {
		t.Errorf("Cardinality() = %d, want 1 after recompressing with fewer bits", b.Cardinality())
	}
}
