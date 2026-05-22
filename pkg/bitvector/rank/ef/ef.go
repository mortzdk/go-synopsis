//
// ef.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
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
)

// EF (Elias-Fano) is a succinct data structure for representing monotone sequences.
type EF struct {
	upper       bitvector.Bitvector
	lower       bitvector.Bitvector
	upperSelect bitvector.Select
	L           uint64
	m           uint64
	n           uint64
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

	upper := wordvector.New(m + (n >> L) + 1)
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

	return &EF{
		upper:       upper,
		lower:       lower,
		upperSelect: clark.New(upper),
		L:           L,
		m:           m,
		n:           n,
	}
}

// Rank returns the number of set bits in the range [0, i).
func (e *EF) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	n := e.n
	if i > n {
		i = n
	}

	upperTarget := i >> e.L

	// Find position of upperTarget-th zero.
	// A zero at position p in 'upper' represents the start of a bucket.
	// This is slightly complex with standard select which selects 1s.
	// We need to select 0s. Let's just use a linear scan for now if not optimized.
	// Actually, we can use Select on a bit-flipped vector or specialized zero-select.
	// For simplicity, let's use linear scan of the upper part.

	var pos uint64
	var zeros uint64
	var ones uint64

	for zeros < upperTarget && pos < e.upper.Bits() {
		bit, _ := e.upper.Uint8(pos, 1)
		if bit == 0 {
			zeros++
		} else {
			ones++
		}
		pos++
	}

	// Scan the bucket for values < (i % (1 << L))
	rem := i & ((1 << e.L) - 1)

	for pos < e.upper.Bits() {
		bit, _ := e.upper.Uint8(pos, 1)
		if bit == 0 {
			break
		}

		// Read lower bits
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
	return e.upper.Space() + e.lower.Space() + e.upperSelect.Space()
}
