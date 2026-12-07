//
// dense_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package dense_test

import (
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap/dense"
)

func TestDenseBitmap_Basic(t *testing.T) {
	b := dense.New()

	if b.Contains(5) {
		t.Error("New bitmap should not contain 5")
	}

	if !b.Add(5) {
		t.Error("Expected Add(5) to return true")
	}

	if b.Add(5) {
		t.Error("Expected redundant Add(5) to return false")
	}

	if !b.Contains(5) {
		t.Error("Expected Contains(5) to be true")
	}

	if b.Cardinality() != 1 {
		t.Errorf("Expected cardinality 1, got %d", b.Cardinality())
	}

	if !b.Remove(5) {
		t.Error("Expected Remove(5) to return true")
	}

	if b.Contains(5) {
		t.Error("Expected Contains(5) to be false after removal")
	}

	if b.Cardinality() != 0 {
		t.Errorf("Expected cardinality 0, got %d", b.Cardinality())
	}
}

func TestDenseBitmap_Grow(t *testing.T) {
	b := dense.New()

	// Add high index to trigger exponential growth
	if !b.Add(500) {
		t.Error("Expected Add(500) to return true")
	}

	if !b.Contains(500) {
		t.Error("Expected Contains(500) to be true")
	}

	// Make sure we can iterate and find the element
	found := false
	b.ForEach(func(x uint64) {
		if x == 500 {
			found = true
		}
	})

	if !found {
		t.Error("ForEach failed to iterate to 500")
	}
}

// TestDenseBitmap_AddMaxUint64NoPanic reproduces an out-of-bounds slice write:
// Add(x) computes x+1 to size the backing storage, which overflows to 0 when
// x is math.MaxUint64; the subsequent growth check is skipped, and the write
// deep inside the backing wordvector indexes far past its length. x ==
// math.MaxUint64 cannot be represented by this bitmap (doing so would need
// Bits() == 2^64, which doesn't fit in a uint64), so Add must reject it
// instead of corrupting memory.
func TestDenseBitmap_AddMaxUint64NoPanic(t *testing.T) {
	b := dense.New()

	if b.Add(math.MaxUint64) {
		t.Error("Expected Add(math.MaxUint64) to return false")
	}

	if b.Contains(math.MaxUint64) {
		t.Error("Expected Contains(math.MaxUint64) to be false")
	}

	if b.Cardinality() != 0 {
		t.Errorf("Expected cardinality 0, got %d", b.Cardinality())
	}
}
