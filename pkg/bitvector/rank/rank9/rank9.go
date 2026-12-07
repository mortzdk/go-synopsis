//
// rank9.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package rank9 provides an implementation of Vigna's Rank9 data structure.
//
// Grounded in: "Broadword Implementation of Rank/Select Queries" (Vigna, WEA 2008). The
// 8-word (512-bit) basic block with 7 interleaved 9-bit relative counts packed into one
// 64-bit word matches the paper's rank9 construction exactly.
package rank9

import (
	"encoding/binary"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

// Rank9 is a space-efficient data structure for answering rank queries.
// It uses interleaved superblocks and blocks to achieve O(1) query time.
type Rank9 struct {
	bv    bitvector.Bitvector
	data  []uint64
	isBE  bool
	count []uint64
}

// New returns a new Rank9 rank structure.
func New(bv bitvector.Bitvector) *Rank9 {
	N := bv.Bits()
	if N == 0 {
		return &Rank9{bv: bv}
	}

	numWords := (N + 63) / 64
	numCount := (1 + (N-1)/512) * 2
	count := make([]uint64, numCount+1)

	var c uint64
	var pos uint64

	for i := uint64(0); i < numWords; i += 8 {
		count[pos] = c
		word, _ := bv.Uint64(i*64, 64)
		c += uint64(bits.OnesCount64(word))

		for j := uint64(1); j < 8; j++ {
			count[pos+1] |= (c - count[pos]) << (63 - 9*j)
			if i+j < numWords {
				word, _ := bv.Uint64((i+j)*64, 64)
				c += uint64(bits.OnesCount64(word))
			}
		}
		pos += 2
	}
	count[numCount] = c

	var data []uint64
	if wv, ok := bv.(*wordvector.Wordvector); ok {
		data = wv.Data()
	} else if sv, ok := bv.(*wordvector.Simdvector); ok {
		data = sv.Data()
	}

	return &Rank9{
		bv:    bv,
		data:  data,
		isBE:  bitvector.NativeEndian == binary.BigEndian,
		count: count,
	}
}

// Rank returns the number of 1s in the bitvector up to (but not including) index i.
func (r *Rank9) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}

	b := r.bv.Bits()
	if i > b {
		i = b
	}

	if b <= 64 {
		count, _ := r.bv.OnesInRange(0, i)
		return count
	}

	wordIdx := (i - 1) / 64
	block := (wordIdx / 4) & ^uint64(1)
	offset := wordIdx % 8

	bitsInWord := i % 64
	if bitsInWord == 0 {
		bitsInWord = 64
	}

	var remainder uint64
	if r.data != nil {
		val := r.data[wordIdx]
		if r.isBE {
			val >>= (64 - bitsInWord)
		} else {
			val &= (uint64(1) << bitsInWord) - 1
		}
		remainder = uint64(bits.OnesCount64(val))
	} else {
		// Calculate the population count of the word up to bit i-1.
		remainder, _ = r.bv.OnesInRange(wordIdx*64, bitsInWord)
	}

	relativeCount := (r.count[block+1] >> (63 - 9*offset)) & 0x1FF

	return r.count[block] + relativeCount + remainder
}

// Space returns the extra memory in bytes allocated by the rank structure.
func (r *Rank9) Space() uint64 {
	if r.count == nil {
		return uint64(unsafe.Sizeof(*r))
	}
	return uint64(unsafe.Sizeof(*r)) + uint64(cap(r.count))*8
}
