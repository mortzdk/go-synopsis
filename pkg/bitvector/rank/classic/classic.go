//
// classic.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package classic provides the "classic" constant-time rank implementation with a lookup table.
package classic

import (
	"encoding/binary"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

// Classic is a constant-time rank implementation as described by Jacobson (1988).
// It uses two-level directories and a lookup table for all permutations of small blocks.
//
// Grounded in: "Succinct Static Data Structures" (Jacobson, PhD thesis, CMU, 1988). The
// b = log(N)/2, s = b*log(N) two-level directory sizing matches the thesis's construction.
type Classic struct {
	bv bitvector.Bitvector
	n  uint64   // Bit length of bv, cached since it is fixed for the structure's lifetime
	rs []uint64 // Superblock directory
	rb []uint16 // Block directory (relative to superblock)
	rp []uint8  // Lookup table for permutations [bitstring][position]
	s  uint64   // Superblock size
	b  uint64   // Block size
}

// New returns a new Classic rank structure.
func New(bv bitvector.Bitvector) *Classic {
	N := bv.Bits()
	if N == 0 {
		return &Classic{bv: bv}
	}

	logSize := math.Log2(float64(N))
	// Standard values: b = log(N)/2, s = b * log(N)
	b := uint64(math.Max(1, math.Floor(logSize/2)))
	if b > 16 {
		// Cap b at 16 to keep Rp table size reasonable (2^16 entries)
		b = 16
	}
	s := b * uint64(math.Max(1, math.Floor(logSize)))

	numSuperblocks := (N + s - 1) / s
	numBlocks := (N + b - 1) / b

	rs := make([]uint64, numSuperblocks+1)
	rb := make([]uint16, numBlocks+1)

	// Precompute directories
	var totalCount uint64
	for i := uint64(0); i < numSuperblocks; i++ {
		rs[i] = totalCount
		var subCount uint16
		for j := uint64(0); j < s/b; j++ {
			blockIdx := i*(s/b) + j
			if blockIdx > numBlocks {
				break
			}
			rb[blockIdx] = subCount
			if blockIdx == numBlocks {
				break
			}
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

	// Precompute lookup table Rp for all permutations of b bits
	// rp[k * (b+1) + i] stores rank of i bits in bitstring k
	bpow2 := uint64(1) << b
	rp := make([]uint8, bpow2*(b+1))
	for k := uint64(0); k < bpow2; k++ {
		var c uint8
		rp[k*(b+1)] = 0
		for i := uint64(1); i <= b; i++ {
			var isSet bool
			if bitvector.NativeEndian == binary.BigEndian {
				// Logical bit 0 is MSB
				isSet = (k>>(b-i))&1 == 1
			} else {
				// Logical bit 0 is LSB
				isSet = (k>>(i-1))&1 == 1
			}

			if isSet {
				c++
			}
			rp[k*(b+1)+i] = c
		}
	}

	return &Classic{
		bv: bv,
		n:  N,
		rs: rs,
		rb: rb,
		rp: rp,
		s:  s,
		b:  b,
	}
}

// Rank returns the number of 1s in the bitvector up to (but not including) index i.
func (c *Classic) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	N := c.n
	if i > N {
		i = N
	}
	if i == 0 {
		return 0
	}

	sbIdx := i / c.s
	blockIdx := i / c.b

	// Value of the full block
	blockStart := blockIdx * c.b
	remainderWidth := i - blockStart

	// Read the entire block as an integer to index Rp
	// Note: we must read exactly 'c.b' bits. If we are at the end, pad with zeros.
	var blockVal uint64
	if blockStart+c.b <= N {
		blockVal, _ = c.bv.Uint64(blockStart, c.b)
	} else {
		blockVal, _ = c.bv.Uint64(blockStart, N-blockStart)
		if bitvector.NativeEndian == binary.BigEndian {
			blockVal <<= (c.b - (N - blockStart))
		}
		// On Little Endian, bit 0 is LSB, so no shift needed to pad higher bits with 0.
	}

	return c.rs[sbIdx] + uint64(c.rb[blockIdx]) + uint64(c.rp[blockVal*(c.b+1)+remainderWidth])
}

// Space returns the extra memory in bytes allocated by the rank structure.
func (c *Classic) Space() uint64 {
	return uint64(unsafe.Sizeof(*c)) +
		uint64(cap(c.rs))*8 +
		uint64(cap(c.rb))*2 +
		uint64(cap(c.rp))
}
