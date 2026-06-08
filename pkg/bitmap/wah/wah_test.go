//
// wah_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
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
