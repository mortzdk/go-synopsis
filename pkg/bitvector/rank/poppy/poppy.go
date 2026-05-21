//
// poppy.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package poppy provides a multi-level directory implementation of rank (Poppy-like).
package poppy

import (
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

const (
	L0Step = 4096
	L1Step = 2048
	L2Step = 512
)

// Poppy is a multi-level rank data structure optimized for space and speed.
type Poppy struct {
	bv   bitvector.Bitvector
	data []uint64 // Interleaved hierarchical directory
}

// New returns a new Poppy rank structure.
func New(bv bitvector.Bitvector) *Poppy {
	N := bv.Bits()
	numL0 := (N + L0Step - 1) / L0Step
	
	// Each L0 superblock (4096 bits) uses 3 uint64s:
	// data[3*i]   = L0 absolute rank
	// data[3*i+1] = [L2_1 (10) | L2_2 (10) | L2_3 (10) | L1_1 (32) | unused (2)]
	// data[3*i+2] = [L2_5 (10) | L2_6 (10) | L2_7 (10) | unused (34)]
	data := make([]uint64, 3*numL0+3)

	var total uint64
	for i := uint64(0); i < numL0; i++ {
		data[3*i] = total
		
		var rel [8]uint16
		var subTotal uint64
		for j := uint64(0); j < 8; j++ {
			rel[j] = uint16(subTotal)
			start := i*L0Step + j*L2Step
			width := uint64(L2Step)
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
		
		// L1_1 is rank at bit 2048 (j=4)
		l1_1 := uint64(rel[4])
		
		// Pack word 1: [L2_1, L2_2, L2_3, L1_1]
		data[3*i+1] = (uint64(rel[1]) & 0x3FF) | 
		              ((uint64(rel[2]) & 0x3FF) << 10) | 
					  ((uint64(rel[3]) & 0x3FF) << 20) | 
					  (l1_1 << 30)
		
		// Pack word 2: [L2_5, L2_6, L2_7] relative to L0?
		// Better make them relative to L1_1 if j >= 4, but let's keep all relative to L0 for simplicity.
		// Maximum rank in 4096 bits is 4096, which fits in 12 bits. 10 bits only fits 1024.
		// So L2 entries (relative to start of L1) fit in 10 bits.
		
		// rel[5,6,7] relative to L1_1
		rel5 := uint64(rel[5]) - l1_1
		rel6 := uint64(rel[6]) - l1_1
		rel7 := uint64(rel[7]) - l1_1
		
		data[3*i+2] = (rel5 & 0x3FF) | ((rel6 & 0x3FF) << 10) | ((rel7 & 0x3FF) << 20)
		
		total += subTotal
	}
	data[3*numL0] = total

	return &Poppy{
		bv:   bv,
		data: data,
	}
}

// Rank returns the number of 1s in the bitvector up to (but not including) index i.
func (p *Poppy) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	N := p.bv.Bits()
	if i > N {
		i = N
	}

	l0Idx := i / L0Step
	l2Idx := (i % L0Step) / L2Step
	
	absRank := p.data[3*l0Idx]
	var relRank uint64
	
	word1 := p.data[3*l0Idx+1]
	l1_1 := word1 >> 30
	
	if l2Idx < 4 {
		// Use word1
		switch l2Idx {
		case 1: relRank = word1 & 0x3FF
		case 2: relRank = (word1 >> 10) & 0x3FF
		case 3: relRank = (word1 >> 20) & 0x3FF
		}
	} else {
		// Use word2 + L1_1
		word2 := p.data[3*l0Idx+2]
		relRank = l1_1
		switch l2Idx {
		case 5: relRank += word2 & 0x3FF
		case 6: relRank += (word2 >> 10) & 0x3FF
		case 7: relRank += (word2 >> 20) & 0x3FF
		}
	}
	
	remainderStart := (i / L2Step) * L2Step
	remainderWidth := i % L2Step
	
	count := absRank + relRank
	if remainderWidth > 0 {
		ones, _ := p.bv.OnesInRange(remainderStart, remainderWidth)
		count += ones
	}

	return count
}

// Space returns the extra memory in bytes allocated by the rank structure.
func (p *Poppy) Space() uint64 {
	return uint64(len(p.data))*8 + uint64(unsafe.Sizeof(*p))
}
