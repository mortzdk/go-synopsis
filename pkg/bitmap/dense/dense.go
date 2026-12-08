//
// dense.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package dense

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"

	"github.com/mortzdk/go-synopsis/pkg/bitmap"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

// DenseBitmap is a flat, continuous bitmap implementation backed by Wordvector.
type DenseBitmap struct {
	bv          *wordvector.Wordvector
	cardinality uint64
}

// New creates an empty DenseBitmap.
func New() *DenseBitmap {
	return &DenseBitmap{
		bv:          wordvector.New(64),
		cardinality: 0,
	}
}

// Add inserts an integer x into the bitmap. Returns true if added, false if already present.
func (db *DenseBitmap) Add(x uint64) bool {
	if db.Contains(x) {
		return false
	}
	if x == math.MaxUint64 {
		// Cannot grow to cover this index: doing so would require
		// Bits() == 2^64, which overflows uint64's representable range.
		return false
	}
	if x >= db.bv.Bits() {
		db.grow(x + 1)
	}
	db.bv.SetUint8(x, 1, 1)
	db.cardinality++
	return true
}

// Contains checks if the integer x is present.
func (db *DenseBitmap) Contains(x uint64) bool {
	if x >= db.bv.Bits() {
		return false
	}
	val, err := db.bv.Uint8(x, 1)
	return err == nil && val == 1
}

// Remove deletes the integer x from the bitmap. Returns true if removed, false if not present.
func (db *DenseBitmap) Remove(x uint64) bool {
	if !db.Contains(x) {
		return false
	}
	db.bv.SetUint8(x, 1, 0)
	db.cardinality--
	return true
}

// Union computes the union of this bitmap and another, returning a new Bitmap.
func (db *DenseBitmap) Union(other bitmap.Bitmap) bitmap.Bitmap {
	// Fast path: both are DenseBitmap
	if odb, ok := other.(*DenseBitmap); ok {
		maxBits := db.bv.Bits()
		if odb.bv.Bits() > maxBits {
			maxBits = odb.bv.Bits()
		}

		bv1 := wordvector.New(maxBits)
		copy(bv1.Data(), db.bv.Data())

		bv2 := wordvector.New(maxBits)
		copy(bv2.Data(), odb.bv.Data())

		unionBv, _ := bv1.Union(bv2)
		res := &DenseBitmap{
			bv: unionBv.(*wordvector.Wordvector),
		}
		res.recomputeCardinality()
		return res
	}

	// General path using ForEach
	res := New()
	res.grow(db.bv.Bits())
	copy(res.bv.Data(), db.bv.Data())
	res.cardinality = db.cardinality

	other.ForEach(func(x uint64) {
		res.Add(x)
	})
	return res
}

// Intersection computes the intersection of this bitmap and another, returning a new Bitmap.
func (db *DenseBitmap) Intersection(other bitmap.Bitmap) bitmap.Bitmap {
	// Fast path: both are DenseBitmap
	if odb, ok := other.(*DenseBitmap); ok {
		minBits := db.bv.Bits()
		if odb.bv.Bits() < minBits {
			minBits = odb.bv.Bits()
		}

		bv1 := wordvector.New(minBits)
		copy(bv1.Data(), db.bv.Data())

		bv2 := wordvector.New(minBits)
		copy(bv2.Data(), odb.bv.Data())

		intersectBv, _ := bv1.Intersection(bv2)
		res := &DenseBitmap{
			bv: intersectBv.(*wordvector.Wordvector),
		}
		res.recomputeCardinality()
		return res
	}

	// General path
	res := New()
	other.ForEach(func(x uint64) {
		if db.Contains(x) {
			res.Add(x)
		}
	})
	return res
}

// Cardinality returns the number of set bits in the bitmap.
func (db *DenseBitmap) Cardinality() uint64 {
	return db.cardinality
}

func (db *DenseBitmap) recomputeCardinality() {
	db.cardinality, _ = db.bv.OnesInRange(0, db.bv.Bits())
}

// Reset clears all elements.
func (db *DenseBitmap) Reset() {
	data := db.bv.Data()
	for i := range data {
		data[i] = 0
	}
	db.cardinality = 0
}

func (db *DenseBitmap) grow(newSize uint64) {
	if newSize <= db.bv.Bits() {
		return
	}
	// Grow size exponentially to prevent frequent allocations
	doubleSize := db.bv.Bits() * 2
	if doubleSize > newSize {
		newSize = doubleSize
	}
	newBv := wordvector.New(newSize)
	copy(newBv.Data(), db.bv.Data())
	db.bv = newBv
}

// ForEach calls f for each set bit in the bitmap, in ascending order.
func (db *DenseBitmap) ForEach(f func(uint64)) {
	isBE := bitvector.NativeEndian == binary.BigEndian
	data := db.bv.Data()
	totalBits := db.bv.Bits()

	for i, w := range data {
		if w == 0 {
			continue
		}
		base := uint64(i) * 64
		if base >= totalBits {
			break
		}
		temp := w
		if !isBE {
			for temp != 0 {
				offset := uint64(bits.TrailingZeros64(temp))
				idx := base + offset
				if idx >= totalBits {
					break
				}
				f(idx)
				temp &= temp - 1
			}
		} else {
			for temp != 0 {
				lz := uint64(bits.LeadingZeros64(temp))
				idx := base + lz
				if idx >= totalBits {
					break
				}
				f(idx)
				temp &= ^(uint64(1) << (63 - lz))
			}
		}
	}
}

// Rank returns the number of elements in the bitmap that are <= x.
func (db *DenseBitmap) Rank(x uint64) uint64 {
	if x >= db.bv.Bits() {
		return db.cardinality
	}
	ones, _ := db.bv.OnesInRange(0, x+1)
	return ones
}

// Select returns the k-th smallest element (1-based).
func (db *DenseBitmap) Select(k uint64) (uint64, error) {
	if k == 0 || k > db.cardinality {
		return 0, fmt.Errorf("index out of bounds: %d", k)
	}

	isBE := bitvector.NativeEndian == binary.BigEndian
	data := db.bv.Data()
	accumulated := uint64(0)

	for i, w := range data {
		ones := uint64(bits.OnesCount64(w))
		if accumulated+ones >= k {
			targetK := k - accumulated
			temp := w
			if !isBE {
				for j := uint64(0); j < targetK-1; j++ {
					temp &= temp - 1
				}
				offset := uint64(bits.TrailingZeros64(temp))
				return uint64(i)*64 + offset, nil
			} else {
				for j := uint64(0); j < targetK-1; j++ {
					lz := bits.LeadingZeros64(temp)
					temp &= ^(uint64(1) << (63 - lz))
				}
				offset := uint64(bits.LeadingZeros64(temp))
				return uint64(i)*64 + offset, nil
			}
		}
		accumulated += ones
	}
	return 0, fmt.Errorf("element not found")
}

// Space returns the space (memory footprint) of the bitmap in bytes.
func (db *DenseBitmap) Space() uint64 {
	if db.bv == nil {
		return 0
	}
	return db.bv.Space()
}

// Bitvector returns the underlying Bitvector structure.
func (db *DenseBitmap) Bitvector() bitvector.Bitvector {
	return db.bv
}
