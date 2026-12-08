//
// roaring.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package roaring

import (
	"fmt"

	"github.com/RoaringBitmap/roaring"
	"github.com/mortzdk/go-synopsis/pkg/bitmap"
)

// RoaringBitmap is a wrapper around github.com/RoaringBitmap/roaring, which
// implements the hybrid array/bitmap/run-container format of "Consistently
// faster and smaller compressed bitmaps with Roaring" by Daniel Lemire,
// Gregory Ssi-Yan-Kai, and Owen Kaser (arXiv:1603.06549, Software: Practice
// and Experience 46(11), 2016).
//
// Union/Intersection fall back to the underlying library's Clone() when the
// other operand is not itself a *RoaringBitmap (see Union/Intersection
// below). This wrapper never calls the underlying library's
// SetCopyOnWrite(true), so that Clone() - per the library's own
// roaringArray.clone() - always performs a full, independent per-container
// copy rather than its optional copy-on-write mode (which would instead
// share containers lazily between the original and the clone, each marked
// to be copied on its *next* write; safe for sequential use but not for
// concurrent writers on both sides of the clone, since the
// check-then-copy-then-clear-flag sequence a write performs is not atomic).
// Because of that, a RoaringBitmap returned by Union/Intersection today is
// always fully independent of its source and safe to mutate concurrently
// with it. This is a property of this wrapper's own usage, not of the
// underlying library in general: if a future change here ever exposes or
// enables the library's copy-on-write mode directly, that guarantee no
// longer holds and callers sharing containers across goroutines would need
// their own synchronization.
type RoaringBitmap struct {
	rb *roaring.Bitmap
}

// New creates an empty RoaringBitmap.
func New() *RoaringBitmap {
	return &RoaringBitmap{
		rb: roaring.New(),
	}
}

// Add inserts an integer x into the bitmap. Returns true if added, false if already present.
func (r *RoaringBitmap) Add(x uint64) bool {
	if x > 0xFFFFFFFF {
		return false
	}
	return r.rb.CheckedAdd(uint32(x))
}

// Contains checks if the integer x is present.
func (r *RoaringBitmap) Contains(x uint64) bool {
	if x > 0xFFFFFFFF {
		return false
	}
	return r.rb.Contains(uint32(x))
}

// Remove deletes the integer x from the bitmap. Returns true if removed, false if not present.
func (r *RoaringBitmap) Remove(x uint64) bool {
	if x > 0xFFFFFFFF {
		return false
	}
	return r.rb.CheckedRemove(uint32(x))
}

// Union computes the union of this bitmap and another, returning a new Bitmap.
func (r *RoaringBitmap) Union(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()
	if orb, ok := other.(*RoaringBitmap); ok {
		res.rb = roaring.Or(r.rb, orb.rb)
		return res
	}

	res.rb = r.rb.Clone()
	other.ForEach(func(x uint64) {
		res.Add(x)
	})
	return res
}

// Intersection computes the intersection of this bitmap and another, returning a new Bitmap.
func (r *RoaringBitmap) Intersection(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()
	if orb, ok := other.(*RoaringBitmap); ok {
		res.rb = roaring.And(r.rb, orb.rb)
		return res
	}

	other.ForEach(func(x uint64) {
		if r.Contains(x) {
			res.Add(x)
		}
	})
	return res
}

// Cardinality returns the number of set bits in the bitmap.
func (r *RoaringBitmap) Cardinality() uint64 {
	return r.rb.GetCardinality()
}

// Reset clears all elements.
func (r *RoaringBitmap) Reset() {
	r.rb.Clear()
}

// ForEach calls f for each set bit in the bitmap.
func (r *RoaringBitmap) ForEach(f func(uint64)) {
	it := r.rb.Iterator()
	for it.HasNext() {
		f(uint64(it.Next()))
	}
}

// Rank returns the number of elements in the bitmap that are <= x.
func (r *RoaringBitmap) Rank(x uint64) uint64 {
	if x > 0xFFFFFFFF {
		return r.Cardinality()
	}
	return r.rb.Rank(uint32(x))
}

// Select returns the k-th smallest element (1-based).
func (r *RoaringBitmap) Select(k uint64) (uint64, error) {
	if k == 0 || k > r.Cardinality() {
		return 0, fmt.Errorf("index out of bounds: %d", k)
	}
	val, err := r.rb.Select(uint32(k - 1))
	if err != nil {
		return 0, err
	}
	return uint64(val), nil
}

// Space returns the space (memory footprint) of the bitmap in bytes.
func (r *RoaringBitmap) Space() uint64 {
	if r.rb == nil {
		return 0
	}
	return r.rb.GetSizeInBytes()
}
