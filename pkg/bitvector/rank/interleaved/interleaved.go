//
// interleaved.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package interleaved provides an interleaved directory implementation of rank.
package interleaved

import (
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

const (
	// SuperStep is the bit-stride for superblocks.
	SuperStep = 1024
	// BlockStep is the bit-stride for relative blocks.
	BlockStep = 256
)

// Interleaved is a rank implementation that interleaves absolute and relative counts.
//
// Grounded in: "Practical Implementation of Rank and Select Queries" (González, Grabowski,
// Mäkinen & Navarro, 2005), which recommends word-aligned relative counts over exactly
// log(n)-bit ones because the latter can cross word boundaries and force extra memory
// reads. This structure packs the four 256-bit block counts of a 1024-bit superblock as
// word-aligned 16-bit fields in a single 64-bit word, a direct instance of that
// recommendation, applied at a four-block granularity rather than per block.
type Interleaved struct {
	bv   bitvector.Bitvector
	n    uint64   // Bit length of bv, cached since it is fixed for the structure's lifetime
	data []uint64 // Interleaved Rs (absolute) and 4xRb (relative)
}

// New returns a new Interleaved rank structure.
func New(bv bitvector.Bitvector) *Interleaved {
	N := bv.Bits()
	numSuper := (N + SuperStep - 1) / SuperStep

	// Each superblock entry is 2 uint64s:
	// data[2*i]   = absolute rank at start of superblock i
	// data[2*i+1] = [relative256 | relative512 | relative768 | reserved]
	data := make([]uint64, 2*numSuper+2)

	var total uint64
	for i := uint64(0); i < numSuper; i++ {
		data[2*i] = total

		var rel [4]uint16
		var subTotal uint64
		for j := uint64(0); j < 4; j++ {
			rel[j] = uint16(subTotal)
			start := i*SuperStep + j*BlockStep
			width := uint64(BlockStep)
			if start >= N {
				width = 0
			} else if start+width > N {
				width = N - start
			}
			if width > 0 {
				ones, _ := bv.OnesInRange(start, width)
				subTotal += ones
			}
		}

		// Pack 4x 16-bit relative counts into one 64-bit word
		data[2*i+1] = uint64(rel[0]) | (uint64(rel[1]) << 16) | (uint64(rel[2]) << 32) | (uint64(rel[3]) << 48)
		total += subTotal
	}
	data[2*numSuper] = total

	return &Interleaved{
		bv:   bv,
		n:    N,
		data: data,
	}
}

// Rank returns the number of 1s in the bitvector up to (but not including) index i.
func (il *Interleaved) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	N := il.n
	if i > N {
		i = N
	}

	sbIdx := i / SuperStep
	blockInSb := (i % SuperStep) / BlockStep

	absRank := il.data[2*sbIdx]

	// Unpack relative rank
	relWord := il.data[2*sbIdx+1]
	relRank := (relWord >> (blockInSb * 16)) & 0xFFFF

	remainderStart := (i / BlockStep) * BlockStep
	remainderWidth := i % BlockStep

	count := absRank + relRank
	if remainderWidth > 0 {
		ones, _ := il.bv.OnesInRange(remainderStart, remainderWidth)
		count += ones
	}

	return count
}

// Space returns the extra memory in bytes allocated by the rank structure.
func (il *Interleaved) Space() uint64 {
	return uint64(cap(il.data))*8 + uint64(unsafe.Sizeof(*il))
}
