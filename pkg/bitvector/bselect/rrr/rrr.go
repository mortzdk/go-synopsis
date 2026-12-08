//
// rrr.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package rrr provides a succinct Rank/Select implementation using RRR.
package rrr

import (
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

const (
	// BlockSize is the number of bits in an RRR block.
	BlockSize = 15
	// SuperStep is the number of blocks per superblock.
	SuperStep = 32 // Blocks per superblock
)

var binom [16][16]uint16

func init() {
	for n := 0; n <= 15; n++ {
		binom[n][0] = 1
		for k := 1; k <= n; k++ {
			binom[n][k] = binom[n-1][k-1] + binom[n-1][k]
		}
	}
}

// RRR is a succinct dictionary implementation using Raman, Raman, and Rao (2002).
//
// Grounded in: "Succinct Indexable Dictionaries with Applications to Encoding k-ary Trees,
// Prefix Sums and Multisets" (Raman, Raman & Rao, SODA 2002). Each block is stored as a
// (class, offset) pair via the standard combinatorial number system, matching the paper's
// construction.
type RRR struct {
	bv      bitvector.Bitvector
	classes []uint8  // popcount of each block
	offsets []uint16 // combinatorial offset within class
	sb      []uint64 // super-block rank values
	n       uint64
}

// New creates a new RRR index for the given bitvector.
func New(bv bitvector.Bitvector) *RRR {
	n := bv.Bits()
	numBlocks := (n + BlockSize - 1) / BlockSize
	numSB := (numBlocks + SuperStep - 1) / SuperStep

	classes := make([]uint8, numBlocks)
	offsets := make([]uint16, numBlocks)
	sb := make([]uint64, numSB)

	var runningRank uint64
	for i := uint64(0); i < numBlocks; i++ {
		if i%SuperStep == 0 {
			sb[i/SuperStep] = runningRank
		}

		start := i * BlockSize
		length := uint64(BlockSize)
		if start+length > n {
			length = n - start
		}

		val, _ := bv.Uint16(start, length)
		class := uint8(bits.OnesCount16(val))
		classes[i] = class
		offsets[i] = computeOffset(val, class)
		runningRank += uint64(class)
	}

	return &RRR{
		bv:      bv,
		classes: classes,
		offsets: offsets,
		sb:      sb,
		n:       n,
	}
}

func computeOffset(val uint16, class uint8) uint16 {
	if class == 0 || class == uint8(BlockSize) {
		return 0
	}
	var offset uint16
	n := int8(BlockSize)
	k := int8(class)
	for i := int8(BlockSize - 1); i >= 0 && k > 0; i-- {
		if (val>>uint(i))&1 == 1 {
			offset += binom[n-1][k]
			k--
		}
		n--
	}
	return offset
}

func decodeOffset(offset uint16, class uint8) uint16 {
	if class == 0 {
		return 0
	}
	if class == uint8(BlockSize) {
		return (1 << uint(BlockSize)) - 1
	}
	var val uint16
	n := int8(BlockSize)
	k := int8(class)
	for i := int8(BlockSize - 1); i >= 0 && k > 0; i-- {
		b := binom[n-1][k]
		if offset >= b {
			val |= (1 << uint(i))
			offset -= b
			k--
		}
		n--
	}
	return val
}

// selectBit returns the 0-based bit position, within a single BlockSize-wide
// block, of the target-th set bit counted from the LSB (bit 0), 1-based.
// class is the block's popcount and offset its combinatorial rank among
// blocks of that class (as produced by computeOffset). Callers must ensure
// 1 <= target <= class, which Select's super-block and in-super-block scans
// already guarantee before reaching here.
//
// This performs the exact same combinatorial-number-system reconstruction as
// decodeOffset, but fuses it with the position search instead of
// materializing the full block value and re-scanning it afterwards:
// decodeOffset walks bit positions MSB -> LSB (i = BlockSize-1 down to 0),
// placing a one whenever offset >= binom[n-1][k]. The m-th one placed by
// that walk (m = 1 for the first / highest-position one placed) is therefore
// the (class-m+1)-th one in LSB order. To find the target-th one in LSB
// order we just stop the walk as soon as we have placed the
// (class-target+1)-th one, and return its bit position directly - no
// separate re-scan of a decoded value is needed.
func selectBit(offset uint16, class uint8, target uint64) uint16 {
	if class == 0 || target == 0 || target > uint64(class) {
		// Invariant violated by caller; mirror decodeOffset+scan's
		// fallback of "ran off the end of the block".
		return BlockSize
	}
	if class == uint8(BlockSize) {
		// Every position is set; the target-th one in LSB order is simply
		// target-1.
		return uint16(target - 1)
	}

	wantPlacement := uint64(class) - target + 1

	var placed uint64
	n := int8(BlockSize)
	k := int8(class)
	for i := int8(BlockSize - 1); i >= 0 && k > 0; i-- {
		b := binom[n-1][k]
		if offset >= b {
			placed++
			if placed == wantPlacement {
				return uint16(i)
			}
			offset -= b
			k--
		}
		n--
	}

	// Unreachable given 1 <= target <= class, as guaranteed by callers.
	return BlockSize
}

// Rank returns the number of set bits in the range [0, i).
func (r *RRR) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	if r.n == 0 {
		return 0
	}
	if i > r.n {
		i = r.n
	}

	blockIdx := (i - 1) / BlockSize
	sbIdx := blockIdx / SuperStep
	res := r.sb[sbIdx]

	// Sum classes from start of super-block
	for j := sbIdx * SuperStep; j < blockIdx; j++ {
		res += uint64(r.classes[j])
	}

	// Partial block
	lastBlockStart := blockIdx * BlockSize
	rem := i - lastBlockStart
	if rem > 0 {
		val := decodeOffset(r.offsets[blockIdx], r.classes[blockIdx])
		res += uint64(bits.OnesCount16(val & ((1 << uint(rem)) - 1)))
	}

	return res
}

// Select returns the position of the i-th set bit (1-based).
func (r *RRR) Select(i uint64) uint64 {
	if i == 0 {
		return 0
	}

	if len(r.sb) == 0 {
		return 0
	}

	if i > r.sb[len(r.sb)-1] {
		// We need to check the last few blocks after the last superblock as well?
		// No, RRR initialization should populate sb with last count.
		// Let's re-verify initialization.
	}

	// 1. Binary search super-blocks
	sbIdx := uint64(0)
	{
		low, high := 0, len(r.sb)-1
		for low <= high {
			mid := (low + high) / 2
			if r.sb[mid] < i {
				sbIdx = uint64(mid)
				low = mid + 1
			} else {
				high = mid - 1
			}
		}
	}

	count := r.sb[sbIdx]
	blockIdx := sbIdx * SuperStep

	// 2. Linear scan blocks within super-block
	for blockIdx < uint64(len(r.classes)) {
		c := uint64(r.classes[blockIdx])
		if count+c >= i {
			break
		}
		count += c
		blockIdx++
	}

	if blockIdx >= uint64(len(r.classes)) {
		return 0
	}

	// 3. Decode the block and locate the target-th set bit in one fused
	// pass, instead of decoding the full block value and re-scanning it.
	target := i - count
	pos := uint64(selectBit(r.offsets[blockIdx], r.classes[blockIdx], target))

	res := blockIdx*BlockSize + pos + 1
	if res > r.n {
		return 0
	}
	return res
}

// Space returns the memory usage of the RRR index in bytes.
func (r *RRR) Space() uint64 {
	return uint64(unsafe.Sizeof(*r)) +
		uint64(cap(r.classes)) +
		uint64(cap(r.offsets))*2 +
		uint64(cap(r.sb))*8 +
		uint64(16*16)*8 //binom
}
