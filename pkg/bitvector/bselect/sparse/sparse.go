//
// sparse.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package sparse provides an Elias-Fano based implementation of select.
package sparse

import (
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	bselect9 "github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/select9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

// Sparse is an Elias-Fano based select implementation.
// It is highly space-efficient for sparse bitvectors.
//
// Grounded in: Elias, "Efficient Storage and Retrieval by Content and Address of Static
// Files" (JACM, 1974), and Fano, "On the Number of Bits Required to Implement an
// Associative Memory" (MIT CSL memo, 1971). Same high/low bit split as pkg/bitvector/rank/ef.
type Sparse struct {
	bv          bitvector.Bitvector
	lowerBits   bitvector.Bitvector
	upperBits   bitvector.Bitvector
	upperSelect *bselect9.Select9
	L           uint64
	m           uint64
}

// New returns a new Sparse select structure.
func New(bv bitvector.Bitvector) *Sparse {
	n := bv.Bits()
	m, _ := bv.OnesInRange(0, n)
	if m == 0 {
		return &Sparse{bv: bv, m: 0}
	}

	// L = floor(log2(n/m))
	L := uint64(0)
	if n > m {
		L = uint64(bits.Len64(n/m)) - 1
	}

	// lowerBits stores the L low bits of each position.
	lowerBits := wordvector.New(m * L)

	// upperBits stores the high bits in unary encoding.
	// The j-th 1-bit is at position (pos >> L) + j.
	upperSize := (n >> L) + m + 1
	upperBits := wordvector.New(upperSize)

	var count uint64
	for i := uint64(0); i < n; i++ {
		bit, _ := bv.Uint8(i, 1)
		if bit == 1 {
			lower := i & ((uint64(1) << L) - 1)
			upper := i >> L
			if L > 0 {
				lowerBits.SetUint64(count*L, L, lower)
			}
			upperBits.SetUint8(upper+count, 1, 1)
			count++
		}
	}

	return &Sparse{
		bv:          bv,
		lowerBits:   lowerBits,
		upperBits:   upperBits,
		upperSelect: bselect9.New(upperBits),
		L:           L,
		m:           m,
	}
}

// Select returns the 1-indexed position of the j-th set bit (1 <= j <= m).
func (s *Sparse) Select(j uint64) uint64 {
	if j == 0 || j > s.m {
		return 0
	}

	// The j-th 1-bit in upperBits is at position pos = upper + (j-1)
	// If Select(j) returns 1-based index, then pos = (upper + j - 1) + 1 = upper + j
	pos := s.upperSelect.Select(j)
	if pos == 0 {
		return 0
	}

	upper := pos - j
	var lower uint64
	if s.L > 0 {
		lower, _ = s.lowerBits.Uint64((j-1)*s.L, s.L)
	}

	return ((upper << s.L) | lower) + 1
}

// Space returns the extra memory in bytes allocated by the select structure.
func (s *Sparse) Space() uint64 {
	var total uint64
	if s.lowerBits != nil {
		total += s.lowerBits.Space()
	}
	if s.upperBits != nil {
		total += s.upperBits.Space()
	}
	if s.upperSelect != nil {
		total += s.upperSelect.Space()
	}
	return total + uint64(unsafe.Sizeof(*s))
}
