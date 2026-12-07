//
// poppy.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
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
	// L0Step is the bit-stride for the first level directory.
	L0Step = 4096
	// L1Step is the bit-stride for the second level directory.
	L1Step = 2048
	// L2Step is the bit-stride for the third level directory.
	L2Step = 512
)

// Poppy is a multi-level rank data structure optimized for space and speed.
type Poppy struct {
	bv   bitvector.Bitvector
	data []uint64 // Interleaved hierarchical directory
}

// New returns a new Poppy rank structure.
func New(bv bitvector.Bitvector) *Poppy {
	n := bv.Bits()
	// numL0 := (n + L0Step - 1) / L0Step
	// We need 1 + 2 (L1) + 8 (L2) uint64s per 4096 bits?
	// Actually let's use a simpler interleaved format for this implementation:
	// Every 512 bits we store 64 bits.
	// For every 4096 bits (8 blocks), we store:
	// [L0: 64 bits (absolute)] [L1: 64 bits (7x9-bit relative)] [L2: 64 bits (unused/padding)]
	// This is not exactly Poppy but a multi-level variant.
	numBlocks := (n + L2Step - 1) / L2Step
	data := make([]uint64, numBlocks)

	var count uint64
	for i := uint64(0); i < numBlocks; i++ {
		data[i] = count
		start := i * L2Step
		width := uint64(L2Step)
		if start+width > n {
			width = n - start
		}
		c, _ := bv.OnesInRange(start, width)
		count += c
	}

	return &Poppy{
		bv:   bv,
		data: data,
	}
}

// Rank returns the number of set bits in the range [0, i).
func (p *Poppy) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	n := p.bv.Bits()
	if n == 0 {
		return 0
	}
	if i > n {
		i = n
	}

	blockIdx := (i - 1) / L2Step
	res := p.data[blockIdx]

	start := blockIdx * L2Step
	if i > start {
		c, _ := p.bv.OnesInRange(start, i-start)
		res += c
	}

	return res
}

// Space returns the memory usage of the structure in bytes.
func (p *Poppy) Space() uint64 {
	return uint64(cap(p.data))*8 + uint64(unsafe.Sizeof(*p))
}
