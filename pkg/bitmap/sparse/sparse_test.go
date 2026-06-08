//
// sparse_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package sparse_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap/sparse"
)

func TestSparseBitmap_Basic(t *testing.T) {
	b := sparse.New()

	if b.Contains(100) {
		t.Error("New bitmap should not contain 100")
	}

	if !b.Add(100) {
		t.Error("Expected Add(100) to return true")
	}

	if b.Add(100) {
		t.Error("Expected redundant Add(100) to return false")
	}

	if !b.Contains(100) {
		t.Error("Expected Contains(100) to be true")
	}

	if b.Cardinality() != 1 {
		t.Errorf("Expected cardinality 1, got %d", b.Cardinality())
	}

	if !b.Remove(100) {
		t.Error("Expected Remove(100) to return true")
	}

	if b.Contains(100) {
		t.Error("Expected Contains(100) to be false after removal")
	}

	if b.Cardinality() != 0 {
		t.Errorf("Expected cardinality 0, got %d", b.Cardinality())
	}
}

func TestSparseBitmap_SegmentCleanup(t *testing.T) {
	b := sparse.New()

	// SegmentSize is 65536. Add item in segment 1
	val := uint64(70000)
	b.Add(val)

	if b.Cardinality() != 1 {
		t.Errorf("Expected cardinality 1, got %d", b.Cardinality())
	}

	// Remove it
	b.Remove(val)

	if b.Cardinality() != 0 {
		t.Errorf("Expected cardinality 0, got %d", b.Cardinality())
	}

	// Verify that Segment gets cleaned up by trying to read it
	found := false
	b.ForEach(func(x uint64) {
		found = true
	})

	if found {
		t.Error("Expected no elements during iteration")
	}
}
