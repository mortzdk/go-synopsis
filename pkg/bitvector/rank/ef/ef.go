//
// ef.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package ef implements Elias-Fano succinct representation for monotone sequences.
package ef

import (
	"math"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/clark"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"

	"unsafe"
)

// EF (Elias-Fano) is a succinct data structure for representing monotone sequences.
//
// Grounded in: Elias, "Efficient Storage and Retrieval by Content and Address of Static
// Files" (JACM, 1974), and Fano, "On the Number of Bits Required to Implement an
// Associative Memory" (MIT CSL memo, 1971). The split of each position into high bits
// stored in unary (upper) and L = floor(log2(n/m)) low bits stored packed (lower) matches
// the Elias-Fano encoding both papers independently describe.
type EF struct {
	upper           bitvector.Bitvector
	lower           bitvector.Bitvector
	upperSelect     bitvector.Select
	upperZeroSelect bitvector.Select
	L               uint64
	m               uint64
	n               uint64
}

// New creates a new Elias-Fano representation for a given bitvector.
func New(bv bitvector.Bitvector) *EF {
	n := bv.Bits()
	m, _ := bv.OnesInRange(0, n)
	if m == 0 {
		return &EF{m: 0, n: n}
	}

	L := uint64(0)
	if n > m {
		L = uint64(math.Max(0, math.Floor(math.Log2(float64(n)/float64(m)))))
	}

	upperBits := m + (n >> L) + 1
	upper := wordvector.New(upperBits)
	lower := wordvector.New(m * L)

	curr := uint64(0)
	for i := uint64(0); i < n; i++ {
		bit, _ := bv.Uint8(i, 1)
		if bit == 1 {
			low := i & ((1 << L) - 1)
			high := i >> L
			upper.SetUint8(high+curr, 1, 1)
			if L > 0 {
				lower.SetUint64(curr*L, L, low)
			}
			curr++
		}
	}

	// Create inverted upper for Zero-Selection
	upperZeros := wordvector.New(upperBits)
	for i := uint64(0); i < upperBits; i += 64 {
		width := uint64(64)
		if i+width > upperBits {
			width = upperBits - i
		}
		val, _ := upper.Uint64(i, width)
		upperZeros.SetUint64(i, width, ^val&((uint64(1)<<width)-1))
	}

	return &EF{
		upper:           upper,
		lower:           lower,
		upperSelect:     clark.New(upper),
		upperZeroSelect: clark.New(upperZeros),
		L:               L,
		m:               m,
		n:               n,
	}
}

// Rank returns the number of set bits in the range [0, i).
func (e *EF) Rank(i uint64) uint64 {
	if i == 0 || e.m == 0 {
		return 0
	}
	n := e.n
	if i > n {
		i = n
	}

	upperTarget := i >> e.L
	if upperTarget == 0 {
		// Bucket 0: High bits are 0.
		// Start scanning from the very beginning.
		return e.scanBucket(0, 0, i&((1<<e.L)-1))
	}

	// Find position of the upperTarget-th zero.
	// This zero represents the boundary between bucket (upperTarget-1) and (upperTarget).
	pos := e.upperZeroSelect.Select(upperTarget)
	if pos == 0 {
		// This should not happen if the bitvector was correctly constructed.
		return e.m
	}

	// Number of ones before this zero is exactly (pos - upperTarget).
	// Because Select returns 1-based index, and there are upperTarget zeros up to pos.
	ones := pos - upperTarget

	// Scan the bucket (starting after the zero at 'pos')
	rem := i & ((1 << e.L) - 1)
	return e.scanBucket(pos, ones, rem)
}

func (e *EF) scanBucket(pos, ones, rem uint64) uint64 {
	upperBits := e.upper.Bits()
	for pos < upperBits {
		bit, _ := e.upper.Uint8(pos, 1)
		if bit == 0 {
			// End of bucket
			break
		}

		// Read lower bits for this element
		var low uint64
		if e.L > 0 {
			low, _ = e.lower.Uint64(ones*e.L, e.L)
		}

		if low >= rem {
			break
		}
		ones++
		pos++
	}
	return ones
}

// Select returns the position of the i-th set bit (1-based).
func (e *EF) Select(i uint64) uint64 {
	if i == 0 || i > e.m {
		return 0
	}

	// Position of i-th one in upper
	pos := e.upperSelect.Select(i)
	// high = pos - i + 1 ? No, upper has m ones and (n >> L) zeros.
	// The number of zeros before pos is the high part.
	// Since Select returns 1-based index, pos = high + i
	high := pos - i

	var low uint64
	if e.L > 0 {
		low, _ = e.lower.Uint64((i-1)*e.L, e.L)
	}

	return ((high << e.L) | low) + 1
}

// Space returns the memory usage of the structure in bytes.
func (e *EF) Space() uint64 {
	if e.m == 0 {
		return 0
	}
	return uint64(unsafe.Sizeof(*e)) +
		e.upper.Space() +
		e.lower.Space() +
		e.upperSelect.Space() +
		e.upperZeroSelect.Space()
}
