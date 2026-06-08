//
// roaring_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package roaring_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap/roaring"
)

func TestRoaringBitmap_Basic(t *testing.T) {
	b := roaring.New()

	if b.Contains(10) {
		t.Error("New bitmap should not contain 10")
	}

	if !b.Add(10) {
		t.Error("Expected Add(10) to return true")
	}

	if b.Add(10) {
		t.Error("Expected redundant Add(10) to return false")
	}

	if !b.Contains(10) {
		t.Error("Expected Contains(10) to be true")
	}

	if b.Cardinality() != 1 {
		t.Errorf("Expected cardinality 1, got %d", b.Cardinality())
	}

	if !b.Remove(10) {
		t.Error("Expected Remove(10) to return true")
	}

	if b.Contains(10) {
		t.Error("Expected Contains(10) to be false after removal")
	}

	if b.Cardinality() != 0 {
		t.Errorf("Expected cardinality 0, got %d", b.Cardinality())
	}
}

func TestRoaringBitmap_RankSelect(t *testing.T) {
	b := roaring.New()
	b.Add(10)
	b.Add(20)
	b.Add(30)

	if b.Rank(5) != 0 {
		t.Errorf("Rank(5): expected 0, got %d", b.Rank(5))
	}
	if b.Rank(15) != 1 {
		t.Errorf("Rank(15): expected 1, got %d", b.Rank(15))
	}
	if b.Rank(35) != 3 {
		t.Errorf("Rank(35): expected 3, got %d", b.Rank(35))
	}

	s1, err := b.Select(1)
	if err != nil || s1 != 10 {
		t.Errorf("Select(1): expected 10, got %d (err: %v)", s1, err)
	}

	s3, err := b.Select(3)
	if err != nil || s3 != 30 {
		t.Errorf("Select(3): expected 30, got %d (err: %v)", s3, err)
	}

	if _, err := b.Select(4); err == nil {
		t.Error("Select(4): expected error")
	}
}
