//
// ef.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package ef provides an Elias-Fano based implementation of rank.
package ef

import (
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	bselect9 "github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/select9"
)

// EF is an Elias-Fano based rank implementation.
// It is highly space-efficient for sparse bitvectors.
type EF struct {
	bv          bitvector.Bitvector
	lowerBits   bitvector.Bitvector
	upperBits   bitvector.Bitvector
	upperSelect *bselect9.Select9 // Index for zeros in upperBits
	L           uint64
	m           uint64
}

// New returns a new EF rank structure.
func New(bv bitvector.Bitvector) *EF {
	n := bv.Bits()
	m, _ := bv.OnesInRange(0, n)
	if m == 0 {
		return &EF{bv: bv, m: 0}
	}

	// L = floor(log2(n/m))
	L := uint64(0)
	if n > m {
		L = uint64(bits.Len64(n/m)) - 1
	}

	lowerBits := wordvector.New(m * L)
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
			// In RRR/Elias-Fano unary: bit 1 is element, bit 0 is separator.
			upperBits.SetUint8(upper+count, 1, 1)
			count++
		}
	}
	
	// Swap 0/1 in upperBits to build a select index for zeros
	upperBitsInverted := wordvector.New(upperSize)
	for i := uint64(0); i < upperSize; i++ {
		bit, _ := upperBits.Uint8(i, 1)
		if bit == 0 {
			upperBitsInverted.SetUint8(i, 1, 1)
		}
	}

	return &EF{
		bv:          bv,
		lowerBits:   lowerBits,
		upperBits:   upperBits,
		upperSelect: bselect9.New(upperBitsInverted),
		L:           L,
		m:           m,
	}
}

// Rank returns the number of 1s in the bitvector up to (but not including) index i.
func (e *EF) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	n := e.bv.Bits()
	if i > n {
		i = n
	}

	upperTarget := i >> e.L
	
	// Find position of upperTarget-th zero.
	// If upperTarget == 0, we start at bit 0.
	var upperBitsScanned uint64
	var count uint64
	
	if upperTarget > 0 {
		posOfZero, err := e.upperSelect.Select(upperTarget)
		if err != nil {
			// upperTarget might be beyond the last zero
			return e.m
		}
		upperBitsScanned = posOfZero + 1
		count = posOfZero + 1 - upperTarget
	}
	
	// Scan the bucket
	for upperBitsScanned < e.upperBits.Bits() {
		bit, _ := e.upperBits.Uint8(upperBitsScanned, 1)
		if bit == 0 {
			break 
		}
		
		var lower uint64
		if e.L > 0 {
			lower, _ = e.lowerBits.Uint64(count*e.L, e.L)
		}
		
		val := (upperTarget << e.L) | lower
		if val >= i {
			break
		}
		
		count++
		upperBitsScanned++
	}

	return count
}

// Space returns the extra memory in bytes allocated by the rank structure.
func (e *EF) Space() uint64 {
	var total uint64
	if e.lowerBits != nil {
		total += e.lowerBits.Space()
	}
	if e.upperBits != nil {
		total += e.upperBits.Space()
	}
	return total + uint64(unsafe.Sizeof(*e))
}
