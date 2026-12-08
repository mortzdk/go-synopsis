//
// poppy.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package poppy provides a multi-level rank data structure.
package poppy

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector"

	"unsafe"
)

const (
	// L2Step is the bit-stride of a basic block (the lowest level of aggregation).
	L2Step = 512
	// L1Step is the bit-stride of a lower block: 4 basic blocks.
	L1Step = 4 * L2Step
	// L0Step is the bit-stride of an upper block, i.e. the range a single 32-bit
	// L1 counter can cover.
	L0Step = uint64(1) << 32
)

// Poppy is a multi-level rank data structure optimized for space and speed.
//
// Grounded in: "Space-Efficient, High-Performance Rank & Select Structures on
// Uncompressed Bit Sequences" (Zhou, Andersen & Kaminsky, SEA 2013). l0 holds one
// 64-bit absolute count per L0Step (2^32) bits. l1l2 holds one 64-bit word per
// L1Step (2048-bit) lower block, packing a 32-bit L1 count (cumulative within the
// current upper block) interleaved with three 10-bit L2 counts (the raw, non-
// cumulative popcount of each of the first three 512-bit basic blocks in that
// lower block) - the same interleaving technique as pkg/bitvector/rank/rank9
// (itself from Vigna), which this paper explicitly credits and reuses.
type Poppy struct {
	bv   bitvector.Bitvector
	n    uint64 // Bit length of bv, cached since it is fixed for the structure's lifetime
	l0   []uint64
	l1l2 []uint64
}

// New returns a new Poppy rank structure.
func New(bv bitvector.Bitvector) *Poppy {
	n := bv.Bits()
	if n == 0 {
		return &Poppy{bv: bv}
	}

	numL0 := (n + L0Step - 1) / L0Step
	numL1 := (n + L1Step - 1) / L1Step

	l0 := make([]uint64, numL0)
	l1l2 := make([]uint64, numL1)

	var upperCount uint64
	var totalBeforeUpper uint64
	currentUpper := uint64(0)

	for j := uint64(0); j < numL1; j++ {
		start := j * L1Step
		upperIdx := start / L0Step
		if upperIdx != currentUpper {
			totalBeforeUpper += upperCount
			l0[upperIdx] = totalBeforeUpper
			upperCount = 0
			currentUpper = upperIdx
		}

		var c [3]uint64
		var blockTotal uint64
		for b := uint64(0); b < 4; b++ {
			blockStart := start + b*L2Step
			if blockStart >= n {
				break
			}
			width := uint64(L2Step)
			if blockStart+width > n {
				width = n - blockStart
			}
			cnt, _ := bv.OnesInRange(blockStart, width)
			blockTotal += cnt
			if b < 3 {
				c[b] = cnt
			}
		}

		l1l2[j] = (upperCount << 32) | ((c[0] & 0x3FF) << 22) | ((c[1] & 0x3FF) << 12) | ((c[2] & 0x3FF) << 2)
		upperCount += blockTotal
	}

	return &Poppy{
		bv:   bv,
		n:    n,
		l0:   l0,
		l1l2: l1l2,
	}
}

// Rank returns the number of set bits in the range [0, i).
func (p *Poppy) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	n := p.n
	if n == 0 {
		return 0
	}
	if i > n {
		i = n
	}

	basicBlockIdx := (i - 1) / L2Step
	lowerBlockIdx := basicBlockIdx / 4
	subBlock := basicBlockIdx % 4
	upperIdx := (lowerBlockIdx * L1Step) / L0Step

	res := p.l0[upperIdx]

	word := p.l1l2[lowerBlockIdx]
	res += word >> 32
	if subBlock >= 1 {
		res += (word >> 22) & 0x3FF
	}
	if subBlock >= 2 {
		res += (word >> 12) & 0x3FF
	}
	if subBlock >= 3 {
		res += (word >> 2) & 0x3FF
	}

	blockStart := basicBlockIdx * L2Step
	if i > blockStart {
		c, _ := p.bv.OnesInRange(blockStart, i-blockStart)
		res += c
	}

	return res
}

// Space returns the memory usage of the structure in bytes.
func (p *Poppy) Space() uint64 {
	return uint64(cap(p.l0))*8 + uint64(cap(p.l1l2))*8 + uint64(unsafe.Sizeof(*p))
}
