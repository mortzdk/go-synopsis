//
// wah_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package wah_test

import (
	"bytes"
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
