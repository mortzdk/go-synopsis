//
// wah.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package wah

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/bitmap"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bytevector"
)

// WAHBitmap implements the Word-Aligned Hybrid (WAH) compressed bitmap.
// It uses 32-bit words where:
// - MSB (bit 31) = 0: Literal word (remaining 31 bits are data).
// - MSB (bit 31) = 1: Fill word.
//   - Bit 30 = Fill type (0 or 1).
//   - Bits 29-0 = Fill length (number of 31-bit blocks).
type WAHBitmap struct {
	words       []uint32
	numBits     uint64
	cardinality uint64
}

// New creates an empty WAHBitmap.
func New() *WAHBitmap {
	return &WAHBitmap{
		words:       []uint32{},
		numBits:     0,
		cardinality: 0,
	}
}

// Add inserts an integer x into the bitmap. Returns true if added, false if already present.
func (w *WAHBitmap) Add(x uint64) bool {
	if w.Contains(x) {
		return false
	}
	bv := w.Decompress()
	if x >= bv.Bits() {
		newBv := bytevector.New(x + 1)
		copy(newBv.Data(), bv.Data())
		bv = newBv
		w.numBits = x + 1
	}

	bv.SetUint8(x, 1, 1)
	w.Compress(bv.Data(), w.numBits)
	w.cardinality++
	return true
}

// Contains checks if the integer x is present.
func (w *WAHBitmap) Contains(x uint64) bool {
	if x >= w.numBits {
		return false
	}
	bv := w.Decompress()
	val, err := bv.Uint8(x, 1)
	return err == nil && val == 1
}

// Remove deletes the integer x from the bitmap. Returns true if removed, false if not present.
func (w *WAHBitmap) Remove(x uint64) bool {
	if !w.Contains(x) {
		return false
	}
	bv := w.Decompress()
	bv.SetUint8(x, 1, 0)
	w.Compress(bv.Data(), w.numBits)
	w.cardinality--
	return true
}

// Union computes the union of this bitmap and another, returning a new Bitmap.
func (w *WAHBitmap) Union(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()
	maxBits := w.numBits
	if other.Cardinality() > 0 {
		// General path: decompress both, bitwise OR, and compress
		bv1 := w.Decompress()
		d1 := bv1.Data()
		var d2 []byte
		var otherBits uint64
		if ow, ok := other.(*WAHBitmap); ok {
			bv2 := ow.Decompress()
			d2 = bv2.Data()
			otherBits = ow.numBits
		} else {
			// Convert other to slice using ForEach
			d2 = make([]byte, (other.Cardinality()+7)/8)
			other.ForEach(func(x uint64) {
				byteIdx := x / 8
				bitIdx := x % 8
				if byteIdx >= uint64(len(d2)) {
					nd := make([]byte, byteIdx+1)
					copy(nd, d2)
					d2 = nd
				}
				d2[byteIdx] |= (1 << bitIdx)
				if x >= otherBits {
					otherBits = x + 1
				}
			})
		}

		if otherBits > maxBits {
			maxBits = otherBits
		}

		tempBv := bytevector.New(maxBits)
		resData := tempBv.Data()
		resLen := (maxBits + 7) / 8
		for i := uint64(0); i < resLen; i++ {
			var b1, b2 byte
			if i < uint64(len(d1)) {
				b1 = d1[i]
			}
			if i < uint64(len(d2)) {
				b2 = d2[i]
			}
			resData[i] = b1 | b2
		}
		res.Compress(resData, maxBits)
		card, _ := tempBv.OnesInRange(0, maxBits)
		res.cardinality = card
	} else {
		// other is empty, copy this
		res.numBits = w.numBits
		res.words = make([]uint32, len(w.words))
		copy(res.words, w.words)
		res.cardinality = w.cardinality
	}
	return res
}

// Intersection computes the intersection of this bitmap and another, returning a new Bitmap.
func (w *WAHBitmap) Intersection(other bitmap.Bitmap) bitmap.Bitmap {
	res := New()
	if w.numBits == 0 || other.Cardinality() == 0 {
		return res
	}

	bv1 := w.Decompress()
	d1 := bv1.Data()
	var d2 []byte
	var otherBits uint64
	if ow, ok := other.(*WAHBitmap); ok {
		bv2 := ow.Decompress()
		d2 = bv2.Data()
		otherBits = ow.numBits
	} else {
		d2 = make([]byte, (other.Cardinality()+7)/8)
		other.ForEach(func(x uint64) {
			byteIdx := x / 8
			bitIdx := x % 8
			if byteIdx >= uint64(len(d2)) {
				nd := make([]byte, byteIdx+1)
				copy(nd, d2)
				d2 = nd
			}
			d2[byteIdx] |= (1 << bitIdx)
			if x >= otherBits {
				otherBits = x + 1
			}
		})
	}

	minBits := w.numBits
	if otherBits < minBits {
		minBits = otherBits
	}

	resLen := (minBits + 7) / 8
	tempBv := bytevector.New(minBits)
	resData := tempBv.Data()
	for i := uint64(0); i < resLen; i++ {
		var b1, b2 byte
		if i < uint64(len(d1)) {
			b1 = d1[i]
			}
		if i < uint64(len(d2)) {
			b2 = d2[i]
		}
		resData[i] = b1 & b2
	}
	res.Compress(resData, minBits)
	card, _ := tempBv.OnesInRange(0, minBits)
	res.cardinality = card
	return res
}

// Cardinality returns the number of set bits in the bitmap.
func (w *WAHBitmap) Cardinality() uint64 {
	return w.cardinality
}

// Reset clears all elements.
func (w *WAHBitmap) Reset() {
	w.words = w.words[:0]
	w.numBits = 0
	w.cardinality = 0
}

// Compress encodes the raw bit bytes into WAH compressed words.
func (w *WAHBitmap) Compress(data []byte, numBits uint64) {
	w.words = w.words[:0]
	w.numBits = numBits
	if numBits == 0 {
		return
	}

	// Read bits in 31-bit blocks
	totalBlocks := (numBits + 30) / 31
	var currentFill uint32 // 0 for 0-fill, 1 for 1-fill, 2 for literal accumulation
	var fillLen uint32

	flushFill := func() {
		if fillLen > 0 {
			// Fill word format: MSB=1, Bit 30=fill type, Bits 29-0=fill len
			word := uint32(1 << 31)
			if currentFill == 1 {
				word |= (1 << 30)
			}
			word |= (fillLen & 0x3FFFFFFF)
			w.words = append(w.words, word)
			fillLen = 0
		}
	}

	for blockIdx := uint64(0); blockIdx < totalBlocks; blockIdx++ {
		// Read 31 bits from byte slice starting at bit offset blockIdx * 31
		var blockVal uint32
		startBit := blockIdx * 31
		for i := uint64(0); i < 31; i++ {
			bitPos := startBit + i
			if bitPos >= numBits {
				break
			}
			byteIdx := bitPos / 8
			bitIdx := bitPos % 8
			if byteIdx < uint64(len(data)) {
				if (data[byteIdx] & (1 << bitIdx)) != 0 {
					blockVal |= (1 << i)
				}
			}
		}

		// Categorize the block
		if blockVal == 0 {
			if fillLen > 0 && currentFill == 0 {
				fillLen++
				if fillLen == 0x3FFFFFFF {
					flushFill()
				}
			} else {
				flushFill()
				currentFill = 0
				fillLen = 1
			}
		} else if blockVal == 0x7FFFFFFF {
			if fillLen > 0 && currentFill == 1 {
				fillLen++
				if fillLen == 0x3FFFFFFF {
					flushFill()
				}
			} else {
				flushFill()
				currentFill = 1
				fillLen = 1
			}
		} else {
			flushFill()
			// Literal word format: MSB=0, Bits 30-0=data
			w.words = append(w.words, blockVal&0x7FFFFFFF)
		}
	}
	flushFill()
}

// Decompress decodes the WAH compressed words back into a Bytevector.
func (w *WAHBitmap) Decompress() *bytevector.Bytevector {
	if w.numBits == 0 {
		return bytevector.New(0)
	}

	bv := bytevector.New(w.numBits)
	var bitPos uint64

	writeBlock := func(val uint32) {
		for i := uint64(0); i < 31; i++ {
			if bitPos >= w.numBits {
				return
			}
			if (val & (1 << i)) != 0 {
				bv.SetUint8(bitPos, 1, 1)
			}
			bitPos++
		}
	}

	for _, word := range w.words {
		if (word & (1 << 31)) == 0 {
			// Literal word
			writeBlock(word & 0x7FFFFFFF)
		} else {
			// Fill word
			fillType := (word & (1 << 30)) != 0
			fillLen := word & 0x3FFFFFFF
			var blockVal uint32
			if fillType {
				blockVal = 0x7FFFFFFF
			}
			for i := uint32(0); i < fillLen; i++ {
				writeBlock(blockVal)
			}
		}
	}

	return bv
}

// ForEach calls f for each set bit in the bitmap.
func (w *WAHBitmap) ForEach(f func(uint64)) {
	bv := w.Decompress()
	bits := bv.Bits()
	for i := uint64(0); i < bits; i++ {
		val, err := bv.Uint8(i, 1)
		if err == nil && val == 1 {
			f(i)
		}
	}
}

// Rank returns the number of elements in the bitmap that are <= x.
func (w *WAHBitmap) Rank(x uint64) uint64 {
	if x >= w.numBits {
		return w.cardinality
	}
	bv := w.Decompress()
	ones, _ := bv.OnesInRange(0, x+1)
	return ones
}

// Select returns the k-th smallest element (1-based).
func (w *WAHBitmap) Select(k uint64) (uint64, error) {
	if k == 0 || k > w.cardinality {
		return 0, fmt.Errorf("index out of bounds: %d", k)
	}
	bv := w.Decompress()
	low, high := uint64(0), bv.Bits()-1
	res := uint64(0)
	for low <= high {
		mid := low + (high-low)/2
		ones, _ := bv.OnesInRange(0, mid+1)
		if ones >= k {
			res = mid
			if mid == 0 {
				break
			}
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return res, nil
}

// Space returns the space (memory footprint) of the bitmap in bytes.
func (w *WAHBitmap) Space() uint64 {
	return uint64(len(w.words) * 4)
}

// Bitvector returns the decompressed Bitvector representation.
func (w *WAHBitmap) Bitvector() bitvector.Bitvector {
	return w.Decompress()
}
