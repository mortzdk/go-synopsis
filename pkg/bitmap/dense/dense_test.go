//
// dense_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package dense_test

import (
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
