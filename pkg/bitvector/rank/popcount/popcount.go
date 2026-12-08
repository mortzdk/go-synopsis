//
// popcount.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package popcount provides a constant-time rank implementation using two-level directories.
package popcount

import (
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

// Popcount is a constant-time data structure for answering rank queries.
// It uses a two-level directory structure as described by Gonzalez et al. (2005).
type Popcount struct {
	bv bitvector.Bitvector
	n  uint64   // Bit length of bv, cached since it is fixed for the structure's lifetime
	rs []uint64 // Superblock directory
	rb []uint16 // Block directory (relative to superblock)
	s  uint64   // Superblock size in bits
	b  uint64   // Block size in bits
}

// New returns a new Popcount rank structure.
func New(bv bitvector.Bitvector) *Popcount {
	N := bv.Bits()
	if N == 0 {
		return &Popcount{bv: bv}
	}

	logSize := math.Log2(float64(N))
	// Standard values from paper: b = log(N)/2, s = b * log(N)
	b := uint64(math.Max(1, math.Floor(logSize/2)))
	s := b * uint64(math.Max(1, math.Floor(logSize)))

	numSuperblocks := (N + s - 1) / s
	numBlocks := (N + b - 1) / b

	rs := make([]uint64, numSuperblocks+1)
	rb := make([]uint16, numBlocks+1)

	var totalCount uint64
	for i := uint64(0); i < numSuperblocks; i++ {
		rs[i] = totalCount

		// Fill blocks within this superblock
		var subCount uint16
		for j := uint64(0); j < s/b; j++ {
			blockIdx := i*(s/b) + j
			if blockIdx >= numBlocks {
				break
			}
			rb[blockIdx] = subCount

			// Count bits in this block
			start := blockIdx * b
			width := b
			if start+width > N {
				width = N - start
			}
			ones, _ := bv.OnesInRange(start, width)
			subCount += uint16(ones)
			totalCount += ones
		}
	}
	rs[numSuperblocks] = totalCount

	return &Popcount{
		bv: bv,
		n:  N,
		rs: rs,
		rb: rb,
		s:  s,
		b:  b,
	}
}

// Rank returns the number of 1s in the bitvector up to (but not including) index i.
func (p *Popcount) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	N := p.n
	if N == 0 {
		return 0
	}
	if i > N {
		i = N
	}

	sbIdx := i / p.s
	blockIdx := i / p.b

	// Start of the block
	blockStart := blockIdx * p.b
	// Width of the remainder in the current block
	remainderWidth := i - blockStart

	count := p.rs[sbIdx] + uint64(p.rb[blockIdx])

	if remainderWidth > 0 {
		ones, _ := p.bv.OnesInRange(blockStart, remainderWidth)
		count += ones
	}

	return count
}

// Space returns the extra memory in bytes allocated by the rank structure.
func (p *Popcount) Space() uint64 {
	return uint64(unsafe.Sizeof(*p)) + uint64(cap(p.rs))*8 + uint64(cap(p.rb))*2
}
