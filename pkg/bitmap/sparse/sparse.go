//
// sparse.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package sparse

import (
	"encoding/binary"
	"fmt"
	"math/bits"
	"sort"

	"github.com/mortzdk/go-synopsis/pkg/bitmap"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

const (
	// SegmentSize is the number of bits in each segment (65536 bits = 8KB).
	SegmentSize = 65536
)

// SparseBitmap represents a segmented/map-based bitmap for scattered integer keys.
type SparseBitmap struct {
	segments    map[uint64]*wordvector.Wordvector
	cardinality uint64
}

// New creates an empty SparseBitmap.
func New() *SparseBitmap {
	return &SparseBitmap{
		segments:    make(map[uint64]*wordvector.Wordvector),
		cardinality: 0,
	}
}

// Add inserts an integer x into the bitmap. Returns true if added, false if already present.
func (sb *SparseBitmap) Add(x uint64) bool {
	segIdx := x / SegmentSize
	offset := x % SegmentSize

	bv, exists := sb.segments[segIdx]
	if !exists {
		bv = wordvector.New(SegmentSize)
		sb.segments[segIdx] = bv
	}

	val, err := bv.Uint8(offset, 1)
	if err == nil && val == 1 {
		return false // already present
	}

	bv.SetUint8(offset, 1, 1)
	sb.cardinality++
	return true
}

// Contains checks if the integer x is present.
func (sb *SparseBitmap) Contains(x uint64) bool {
	segIdx := x / SegmentSize
	offset := x % SegmentSize

	bv, exists := sb.segments[segIdx]
	if !exists {
		return false
	}

	val, err := bv.Uint8(offset, 1)
	return err == nil && val == 1
}

// Remove deletes the integer x from the bitmap. Returns true if removed, false if not present.
func (sb *SparseBitmap) Remove(x uint64) bool {
	segIdx := x / SegmentSize
	offset := x % SegmentSize

	bv, exists := sb.segments[segIdx]
	if !exists {
		return false
	}

	val, err := bv.Uint8(offset, 1)
	if err != nil || val == 0 {
		return false // not present
	}

	bv.SetUint8(offset, 1, 0)
	sb.cardinality--

	// Optimize: clean up empty segments
	ones, _ := bv.OnesInRange(0, SegmentSize)
	if ones == 0 {
		delete(sb.segments, segIdx)
	}

	return true
}

// Union computes the union of this bitmap and another, returning a new Bitmap.
func (sb *SparseBitmap) Union(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()

	// Copy all segments from sb
	for k, v := range sb.segments {
		newBv := wordvector.New(SegmentSize)
		copy(newBv.Data(), v.Data())
		res.segments[k] = newBv
	}
	res.cardinality = sb.cardinality

	if osb, ok := other.(*SparseBitmap); ok {
		// Fast path for two SparseBitmaps
		for k, v := range osb.segments {
			resBv, exists := res.segments[k]
			if !exists {
				resBv = wordvector.New(SegmentSize)
				copy(resBv.Data(), v.Data())
				res.segments[k] = resBv
			} else {
				// OR word by word
				rd := resBv.Data()
				od := v.Data()
				for i := range rd {
					rd[i] |= od[i]
				}
			}
		}
		// Recompute cardinality for fast path
		res.recomputeCardinality()
	} else {
		other.ForEach(func(x uint64) {
			res.Add(x)
		})
	}
	return res
}

// Intersection computes the intersection of this bitmap and another, returning a new Bitmap.
func (sb *SparseBitmap) Intersection(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()

	if osb, ok := other.(*SparseBitmap); ok {
		// Fast path for two SparseBitmaps
		for k, v := range sb.segments {
			ov, exists := osb.segments[k]
			if exists {
				resBv := wordvector.New(SegmentSize)
				rd := resBv.Data()
				sd := v.Data()
				od := ov.Data()
				for i := range rd {
					rd[i] = sd[i] & od[i]
				}

				// Check if the resulting segment has ones
				ones, _ := resBv.OnesInRange(0, SegmentSize)
				if ones > 0 {
					res.segments[k] = resBv
					res.cardinality += ones
				}
			}
		}
	} else {
		other.ForEach(func(x uint64) {
			if sb.Contains(x) {
				res.Add(x)
			}
		})
	}
	return res
}

// Cardinality returns the number of set bits in the bitmap.
func (sb *SparseBitmap) Cardinality() uint64 {
	return sb.cardinality
}

// Reset clears all elements.
func (sb *SparseBitmap) Reset() {
	sb.segments = make(map[uint64]*wordvector.Wordvector)
	sb.cardinality = 0
}

func (sb *SparseBitmap) recomputeCardinality() {
	sb.cardinality = 0
	for _, v := range sb.segments {
		ones, _ := v.OnesInRange(0, SegmentSize)
		sb.cardinality += ones
	}
}

// ForEach calls f for each set bit in the bitmap, in ascending order.
func (sb *SparseBitmap) ForEach(f func(uint64)) {
	keys := make([]uint64, 0, len(sb.segments))
	for k := range sb.segments {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	isBE := bitvector.NativeEndian == binary.BigEndian

	for _, k := range keys {
		v := sb.segments[k]
		base := k * SegmentSize
		data := v.Data()
		for i, w := range data {
			if w == 0 {
				continue
			}
			wordBase := base + uint64(i)*64
			temp := w
			if !isBE {
				for temp != 0 {
					offset := uint64(bits.TrailingZeros64(temp))
					f(wordBase + offset)
					temp &= temp - 1
				}
			} else {
				for temp != 0 {
					lz := uint64(bits.LeadingZeros64(temp))
					f(wordBase + lz)
					temp &= ^(uint64(1) << (63 - lz))
				}
			}
		}
	}
}

// Rank returns the number of elements in the bitmap that are <= x.
func (sb *SparseBitmap) Rank(x uint64) uint64 {
	var count uint64
	segIdx := x / SegmentSize
	offset := x % SegmentSize

	for k, v := range sb.segments {
		if k < segIdx {
			ones, _ := v.OnesInRange(0, SegmentSize)
			count += ones
		} else if k == segIdx {
			ones, _ := v.OnesInRange(0, offset+1)
			count += ones
		}
	}
	return count
}

// Select returns the k-th smallest element (1-based).
func (sb *SparseBitmap) Select(k uint64) (uint64, error) {
	if k == 0 || k > sb.cardinality {
		return 0, fmt.Errorf("index out of bounds: %d", k)
	}

	// Get and sort active segment keys
	keys := make([]uint64, 0, len(sb.segments))
	for key := range sb.segments {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	isBE := bitvector.NativeEndian == binary.BigEndian
	var accumulated uint64
	for _, key := range keys {
		bv := sb.segments[key]
		ones, _ := bv.OnesInRange(0, SegmentSize)
		if accumulated+ones >= k {
			targetK := k - accumulated
			data := bv.Data()
			segAccumulated := uint64(0)
			for i, w := range data {
				wOnes := uint64(bits.OnesCount64(w))
				if segAccumulated+wOnes >= targetK {
					remK := targetK - segAccumulated
					temp := w
					var offset uint64
					if !isBE {
						for j := uint64(0); j < remK-1; j++ {
							temp &= temp - 1
						}
						offset = uint64(bits.TrailingZeros64(temp))
					} else {
						for j := uint64(0); j < remK-1; j++ {
							lz := bits.LeadingZeros64(temp)
							temp &= ^(uint64(1) << (63 - lz))
						}
						offset = uint64(bits.LeadingZeros64(temp))
					}
					return key*SegmentSize + uint64(i)*64 + offset, nil
				}
				segAccumulated += wOnes
			}
		}
		accumulated += ones
	}
	return 0, fmt.Errorf("element not found")
}

// Space returns the space (memory footprint) of the bitmap in bytes.
func (sb *SparseBitmap) Space() uint64 {
	var total uint64
	// Approximate map overhead
	total += 48
	for _, bv := range sb.segments {
		total += 24
		if bv != nil {
			total += bv.Space()
		}
	}
	return total
}
