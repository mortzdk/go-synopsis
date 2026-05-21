//
// rrr.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package rrr provides an entropy-compressed select implementation based on RRR (2002).
package rrr

import (
	"fmt"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

const (
	BlockSize = 15
	SuperStep = 32 // Blocks per superblock
)

var binom [16][16]uint16

func init() {
	for n := 0; n <= 15; n++ {
		binom[n][0] = 1
		for k := 1; k <= n; k++ {
			if n > 0 {
				binom[n][k] = binom[n-1][k-1] + binom[n-1][k]
			}
		}
	}
}

// RRR is an entropy-compressed index for answering select queries.
type RRR struct {
	bv      bitvector.Bitvector
	classes []uint8             // Number of ones in each block
	offsets bitvector.Bitvector // Variable-length bitstream of offsets
	d1Rank  []uint64            // Absolute rank at each superblock
	d1Pos   []uint64            // Absolute bit position in 'offsets' at each superblock
	d2Rank  []uint16            // Relative rank within superblock
	d2Pos   []uint16            // Relative bit position in 'offsets' within superblock
	m       uint64
	nBlocks uint64
}

// New returns a new RRR select structure.
func New(bv bitvector.Bitvector) *RRR {
	n := bv.Bits()
	nBlocks := (n + BlockSize - 1) / BlockSize
	nSuper := (nBlocks + SuperStep - 1) / SuperStep

	classes := make([]uint8, nBlocks)
	d1Rank := make([]uint64, nSuper+1)
	d1Pos := make([]uint64, nSuper+1)
	d2Rank := make([]uint16, nBlocks)
	d2Pos := make([]uint16, nBlocks)

	var totalRank uint64
	var totalBitPos uint64
	
	tempOffsets := []struct {
		val   uint16
		width int
	}{}

	for i := uint64(0); i < nBlocks; i++ {
		if i%SuperStep == 0 {
			d1Rank[i/SuperStep] = totalRank
			d1Pos[i/SuperStep] = totalBitPos
		}
		d2Rank[i] = uint16(totalRank - d1Rank[i/SuperStep])
		d2Pos[i] = uint16(totalBitPos - d1Pos[i/SuperStep])

		start := i * BlockSize
		width := uint64(BlockSize)
		if start+width > n { width = n - start }
		
		val, _ := bv.Uint16(start, width)
		// We encode based on logical bits 0..width-1
		c := uint8(bits.OnesCount16(val))
		classes[i] = c
		
		offset := encodeBlock(val, c, uint8(width))
		oWidth := int(mathBits(binom[width][c]))
		
		tempOffsets = append(tempOffsets, struct {
			val   uint16
			width int
		}{offset, oWidth})
		
		totalRank += uint64(c)
		totalBitPos += uint64(oWidth)
	}
	d1Rank[nSuper] = totalRank
	d1Pos[nSuper] = totalBitPos

	offsets := wordvector.New(totalBitPos)
	var curr uint64
	for _, to := range tempOffsets {
		if to.width > 0 {
			offsets.SetUint64(curr, uint64(to.width), uint64(to.val))
			curr += uint64(to.width)
		}
	}

	return &RRR{
		bv:      bv,
		classes: classes,
		offsets: offsets,
		d1Rank:  d1Rank,
		d1Pos:   d1Pos,
		d2Rank:  d2Rank,
		d2Pos:   d2Pos,
		m:       totalRank,
		nBlocks: nBlocks,
	}
}

// Select returns the 0-indexed position of the j-th set bit (1 <= j <= m).
func (r *RRR) Select(j uint64) (uint64, error) {
	if j == 0 || j > r.m {
		return 0, fmt.Errorf("Select index j out of bounds")
	}

	// 1. Find Superblock
	low := uint64(0)
	high := uint64(len(r.d1Rank)) - 1
	sbIdx := uint64(0)
	for low <= high {
		mid := low + (high-low)/2
		if r.d1Rank[mid] < j {
			sbIdx = mid
			low = mid + 1
		} else {
			if mid == 0 { break }
			high = mid - 1
		}
	}

	// 2. Find Block
	blockIdx := sbIdx * SuperStep
	for k := uint64(0); k < SuperStep; k++ {
		idx := blockIdx + k
		if idx >= r.nBlocks { break }
		
		rankBeforeNext := r.d1Rank[sbIdx] + uint64(r.d2Rank[idx]) + uint64(r.classes[idx])
		if rankBeforeNext >= j {
			blockIdx = idx
			break
		}
	}

	// 3. Decode block and find bit
	c := r.classes[blockIdx]
	
	n := r.bv.Bits()
	width := uint64(BlockSize)
	if (blockIdx+1)*BlockSize > n { width = n - blockIdx*BlockSize }
	
	oWidth := int(mathBits(binom[width][c]))
	var o uint16
	if oWidth > 0 {
		val, _ := r.offsets.Uint64(r.d1Pos[sbIdx]+uint64(r.d2Pos[blockIdx]), uint64(oWidth))
		o = uint16(val)
	}
	
	blockVal := decodeBlock(o, c, uint8(width))
	
	rankInBlock := j - (r.d1Rank[sbIdx] + uint64(r.d2Rank[blockIdx]))
	var count uint64
	for k := uint64(0); k < width; k++ {
		if (blockVal >> k) & 1 == 1 {
			count++
			if count == rankInBlock {
				return blockIdx*BlockSize + k, nil
			}
		}
	}

	return 0, fmt.Errorf("Select logic error")
}

func encodeBlock(val uint16, c uint8, b uint8) uint16 {
	var offset uint16
	remC := c
	for i := int8(b - 1); i >= 0 && remC > 0; i-- {
		if (val >> uint(i)) & 1 == 1 {
			offset += binom[i][remC]
			remC--
		}
	}
	return offset
}

func decodeBlock(offset uint16, c uint8, b uint8) uint16 {
	var val uint16
	remC := c
	remO := offset
	for i := int8(b - 1); i >= 0 && remC > 0; i-- {
		threshold := binom[i][remC]
		if remO >= threshold {
			val |= (1 << uint(i))
			remO -= threshold
			remC--
		}
	}
	return val
}

func mathBits(n uint16) uint8 {
	if n <= 1 { return 0 }
	return uint8(bits.Len16(n - 1))
}

func (r *RRR) Space() uint64 {
	return uint64(len(r.classes)) + r.offsets.Space() + uint64(len(r.d1Rank))*8 + 
		uint64(len(r.d1Pos))*8 + uint64(len(r.d2Rank))*2 + uint64(len(r.d2Pos))*2 +
		uint64(unsafe.Sizeof(*r))
}
