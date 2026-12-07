//
// clark.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package clark provides a constant-time select implementation using multi-level directories.
package clark

import (
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/broadword"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

const (
	// L1Step is the bit-stride for the first level of selection index.
	L1Step = 1024
	// L2Step is the bit-stride for the second level of selection index.
	L2Step = 64
	// MaxSpan is the maximum distance between two sampled positions.
	MaxSpan = 65536 // 2^16
)

// Clark is a constant-time select implementation as described by David Clark (1996).
//
// Grounded in: "Compact Pat Trees" (Clark, PhD thesis, University of Waterloo, 1996),
// Theorem 2.2. The every-1024th-one sampling, and the sparse/dense sub-block split at
// MaxSpan, match the thesis's constant-time select directory.
type Clark struct {
	bv        bitvector.Bitvector
	l1        []uint64 // sampled absolute positions
	isSparse  bitvector.Bitvector
	sparse    []uint64 // absolute positions for sparse blocks
	dense     []uint16 // relative offsets for dense blocks
	sparseIdx []uint32 // pointers into sparse array
	denseIdx  []uint32 // pointers into dense array
	m         uint64
}

// New returns a new Clark select structure.
func New(bv bitvector.Bitvector) *Clark {
	n := bv.Bits()
	m, _ := bv.OnesInRange(0, n)
	if m == 0 {
		return &Clark{bv: bv, m: 0, isSparse: wordvector.New(0)}
	}

	// For correctness, collect all bit positions
	allPos := make([]uint64, 0, m)
	for i := uint64(0); i < n; i += 64 {
		width := uint64(64)
		if i+width > n {
			width = n - i
		}
		ones, _ := bv.OnesInRange(i, width)
		if ones > 0 {
			word, _ := bv.Uint64(i, width)
			for j := uint64(1); j <= ones; j++ {
				pos := broadword.Select64(word, j)
				allPos = append(allPos, i+pos)
			}
		}
	}

	numL1 := (m + L1Step - 1) / L1Step
	l1 := make([]uint64, numL1)
	isSparse := wordvector.New(numL1)
	sparseIdx := make([]uint32, numL1)
	denseIdx := make([]uint32, numL1)

	var sparse []uint64
	var dense []uint16

	for i := uint64(0); i < numL1; i++ {
		startIdx := i * L1Step
		endIdx := (i + 1) * L1Step
		if endIdx > m {
			endIdx = m
		}

		l1[i] = allPos[startIdx]
		span := allPos[endIdx-1] - allPos[startIdx]

		if span > MaxSpan {
			isSparse.SetUint8(i, 1, 1)
			sparseIdx[i] = uint32(len(sparse))
			for k := startIdx; k < endIdx; k++ {
				sparse = append(sparse, allPos[k])
			}
		} else {
			isSparse.SetUint8(i, 1, 0)
			denseIdx[i] = uint32(len(dense))
			for k := startIdx; k < endIdx; k++ {
				if (k-startIdx)%L2Step == 0 && k != startIdx {
					dense = append(dense, uint16(allPos[k]-allPos[startIdx]))
				}
			}
		}
	}

	return &Clark{
		bv:        bv,
		l1:        l1,
		isSparse:  isSparse,
		sparse:    sparse,
		dense:     dense,
		sparseIdx: sparseIdx,
		denseIdx:  denseIdx,
		m:         m,
	}
}

// Select returns the 0-indexed position of the j-th set bit (1 <= j <= m).
func (c *Clark) Select(j uint64) uint64 {
	if j == 0 || j > c.m {
		return 0
	}

	l1Idx := (j - 1) / L1Step
	isSparse, _ := c.isSparse.Uint8(l1Idx, 1)
	if isSparse == 1 {
		offset := (j - 1) % L1Step
		return c.sparse[uint64(c.sparseIdx[l1Idx])+offset] + 1
	}

	// Dense block
	l2OffsetInBlock := (j - 1) % L1Step / L2Step
	startPos := c.l1[l1Idx]

	var searchStart uint64
	var rankAtStart uint64
	if l2OffsetInBlock == 0 {
		searchStart = startPos
		rankAtStart = l1Idx * L1Step
	} else {
		searchStart = startPos + uint64(c.dense[uint64(c.denseIdx[l1Idx])+l2OffsetInBlock-1])
		rankAtStart = l1Idx*L1Step + l2OffsetInBlock*L2Step
	}

	remaining := j - rankAtStart
	n := c.bv.Bits()
	var running uint64

	for i := searchStart; i < n; {
		width := uint64(64)
		if i%64 != 0 {
			width = 64 - (i % 64)
		}
		if i+width > n {
			width = n - i
		}

		ones, _ := c.bv.OnesInRange(i, width)
		if running+ones >= remaining {
			word, _ := c.bv.Uint64(i, width)
			pos := broadword.Select64(word, remaining-running)
			return i + pos + 1
		}
		running += ones
		i += width
	}

	return 0
}

// Space returns the extra memory in bytes allocated by the select structure.
func (c *Clark) Space() uint64 {
	return uint64(cap(c.l1))*8 + c.isSparse.Space() + uint64(cap(c.sparse))*8 +
		uint64(cap(c.dense))*2 + uint64(cap(c.sparseIdx))*4 + uint64(cap(c.denseIdx))*4 +
		uint64(unsafe.Sizeof(*c))
}
