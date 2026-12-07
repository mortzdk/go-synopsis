//
// bitmap_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package bitmap_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/dense"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/ewah"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/roaring"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/sparse"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/wah"
)

func TestBitmapImplementations_Basic(t *testing.T) {
	factories := []struct {
		name    string
		factory func() bitmap.Bitmap
	}{
		{"Dense", func() bitmap.Bitmap { return dense.New() }},
		{"Sparse", func() bitmap.Bitmap { return sparse.New() }},
		{"WAH", func() bitmap.Bitmap { return wah.New() }},
		{"EWAH", func() bitmap.Bitmap { return ewah.New() }},
		{"Roaring", func() bitmap.Bitmap { return roaring.New() }},
	}

	for _, tf := range factories {
		t.Run(tf.name, func(t *testing.T) {
			b := tf.factory()

			// Check empty properties
			if b.Contains(10) {
				t.Error("Expected empty bitmap not to contain 10")
			}
			if b.Cardinality() != 0 {
				t.Errorf("Expected empty cardinality 0, got %d", b.Cardinality())
			}

			// Add items
			if !b.Add(10) {
				t.Error("Expected Add(10) to return true")
			}
			if b.Add(10) {
				t.Error("Expected redundant Add(10) to return false")
			}

			b.Add(20)
			b.Add(1000)

			if !b.Contains(10) || !b.Contains(20) || !b.Contains(1000) {
				t.Error("Expected added items to be present")
			}
			if b.Contains(30) {
				t.Error("Expected non-added item 30 to not be present")
			}

			if b.Cardinality() != 3 {
				t.Errorf("Expected cardinality 3, got %d", b.Cardinality())
			}

			// Remove items
			if !b.Remove(20) {
				t.Error("Expected Remove(20) to return true")
			}
			if b.Remove(20) {
				t.Error("Expected redundant Remove(20) to return false")
			}
			if b.Contains(20) {
				t.Error("Expected removed item 20 to be gone")
			}
			if b.Cardinality() != 2 {
				t.Errorf("Expected cardinality 2, got %d", b.Cardinality())
			}

			// Reset
			b.Reset()
			if b.Cardinality() != 0 {
				t.Error("Expected cardinality 0 after Reset")
			}
			if b.Contains(10) {
				t.Error("Expected item 10 to be cleared after Reset")
			}
		})
	}
}

func TestBitmapImplementations_ScatteredKeys(t *testing.T) {
	// Tests large integer scales
	bSparse := sparse.New()
	bWAH := wah.New()

	largeVal := uint64(500000)
	bSparse.Add(largeVal)
	bWAH.Add(largeVal)

	if !bSparse.Contains(largeVal) {
		t.Error("Sparse should contain large value")
	}
	if !bWAH.Contains(largeVal) {
		t.Error("WAH should contain large value")
	}
}

func TestBitmapImplementations_UnionAndIntersection(t *testing.T) {
	factories := map[string]func() bitmap.Bitmap{
		"Dense":   func() bitmap.Bitmap { return dense.New() },
		"Sparse":  func() bitmap.Bitmap { return sparse.New() },
		"WAH":     func() bitmap.Bitmap { return wah.New() },
		"EWAH":    func() bitmap.Bitmap { return ewah.New() },
		"Roaring": func() bitmap.Bitmap { return roaring.New() },
	}

	for name1, f1 := range factories {
		for name2, f2 := range factories {
			t.Run(name1+"_with_"+name2, func(t *testing.T) {
				b1 := f1()
				b2 := f2()

				// b1 contains {1, 2, 3}
				b1.Add(1)
				b1.Add(2)
				b1.Add(3)

				// b2 contains {3, 4, 5}
				b2.Add(3)
				b2.Add(4)
				b2.Add(5)

				// Union
				u := b1.Union(b2)
				if u.Cardinality() != 5 {
					t.Errorf("Expected union cardinality 5, got %d", u.Cardinality())
				}
				for _, val := range []uint64{1, 2, 3, 4, 5} {
					if !u.Contains(val) {
						t.Errorf("Expected union to contain %d", val)
					}
				}

				// Intersection
				intersect := b1.Intersection(b2)
				if intersect.Cardinality() != 1 {
					t.Errorf("Expected intersection cardinality 1, got %d", intersect.Cardinality())
				}
				if !intersect.Contains(3) {
					t.Error("Expected intersection to contain 3")
				}
			})
		}
	}
}

func TestBitmap_RankSelect(t *testing.T) {
	factories := []struct {
		name    string
		factory func() bitmap.Bitmap
	}{
		{"Dense", func() bitmap.Bitmap { return dense.New() }},
		{"Sparse", func() bitmap.Bitmap { return sparse.New() }},
		{"WAH", func() bitmap.Bitmap { return wah.New() }},
		{"EWAH", func() bitmap.Bitmap { return ewah.New() }},
		{"Roaring", func() bitmap.Bitmap { return roaring.New() }},
	}

	for _, tf := range factories {
		t.Run(tf.name, func(t *testing.T) {
			b := tf.factory()
			rs, ok := b.(bitmap.RankSelectBitmap)
			if !ok {
				t.Fatalf("Expected %s to implement RankSelectBitmap", tf.name)
			}

			// Empty tests
			if rs.Rank(100) != 0 {
				t.Errorf("Expected empty rank 0, got %d", rs.Rank(100))
			}
			if _, err := rs.Select(1); err == nil {
				t.Error("Expected error calling Select(1) on empty bitmap")
			}

			// Add {10, 20, 30, 1000}
			rs.Add(10)
			rs.Add(20)
			rs.Add(30)
			rs.Add(1000)

			// Rank tests
			// Elements <= 5: 0
			if rs.Rank(5) != 0 {
				t.Errorf("Rank(5): expected 0, got %d", rs.Rank(5))
			}
			// Elements <= 10: 1 (10)
			if rs.Rank(10) != 1 {
				t.Errorf("Rank(10): expected 1, got %d", rs.Rank(10))
			}
			// Elements <= 25: 2 (10, 20)
			if rs.Rank(25) != 2 {
				t.Errorf("Rank(25): expected 2, got %d", rs.Rank(25))
			}
			// Elements <= 1000: 4
			if rs.Rank(1000) != 4 {
				t.Errorf("Rank(1000): expected 4, got %d", rs.Rank(1000))
			}
			// Elements <= 2000: 4
			if rs.Rank(2000) != 4 {
				t.Errorf("Rank(2000): expected 4, got %d", rs.Rank(2000))
			}

			// Select tests
			// 1st smallest: 10
			s1, err := rs.Select(1)
			if err != nil || s1 != 10 {
				t.Errorf("Select(1): expected 10, got %d (err: %v)", s1, err)
			}
			// 3rd smallest: 30
			s3, err := rs.Select(3)
			if err != nil || s3 != 30 {
				t.Errorf("Select(3): expected 30, got %d (err: %v)", s3, err)
			}
			// 4th smallest: 1000
			s4, err := rs.Select(4)
			if err != nil || s4 != 1000 {
				t.Errorf("Select(4): expected 1000, got %d (err: %v)", s4, err)
			}
			// 5th smallest: error
			if _, err := rs.Select(5); err == nil {
				t.Error("Select(5): expected error")
			}
		})
	}
}

