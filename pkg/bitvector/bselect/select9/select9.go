//
// select9.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package bselect9 provides a directory-based implementation of select.
package bselect9

import (
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/broadword"
)

// Select9 is a space-efficient data structure for answering select queries.
//
// Grounded in: "Broadword Implementation of Rank/Select Queries" (Vigna, WEA 2008). The
// 512-one sampling interval matches the paper's select9 construction.
// It stores the absolute position of every 512th 1-bit to allow fast scanning.
type Select9 struct {
	bv   bitvector.Bitvector
	pos  []uint64 // Position of every 512th 1-bit
	step uint64   // Number of 1-bits between sampled positions
}

// New returns a new Select9 select structure.
func New(bv bitvector.Bitvector) *Select9 {
	N := bv.Bits()
	step := uint64(512)

	var positions []uint64
	var count uint64

	for i := uint64(0); i < N; i += 64 {
		width := uint64(64)
		if i+width > N {
			width = N - i
		}

		ones, _ := bv.OnesInRange(i, width)

		// If we cross a sampling boundary (count/512 != (count+ones)/512)
		for nextSample := ((count / step) + 1) * step; nextSample <= count+ones; nextSample += step {
			// The next sample bit is in this word.
			targetRankInWord := nextSample - count

			// Find position of this bit within the current word
			word, _ := bv.Uint64(i, width)
			pos := broadword.Select64(word, targetRankInWord)
			positions = append(positions, i+pos)
		}
		count += ones
	}

	return &Select9{
		bv:   bv,
		pos:  positions,
		step: step,
	}
}

// Select returns the 1-indexed position of the j-th set bit (1 <= j <= total_ones).
func (s *Select9) Select(j uint64) uint64 {
	if j == 0 {
		return 0
	}

	// Index into our sampled positions
	sampleIdx := (j / s.step)

	startPos := uint64(0)
	remaining := j

	if sampleIdx > 0 {
		if sampleIdx-1 < uint64(len(s.pos)) {
			startPos = s.pos[sampleIdx-1] + 1
			remaining = j - (sampleIdx * s.step)
		} else {
			// j might be beyond the last sample.
			if len(s.pos) == 0 {
				startPos = 0
				remaining = j
			} else {
				startPos = s.pos[len(s.pos)-1] + 1
				remaining = j - (uint64(len(s.pos)) * s.step)
			}
		}
	}

	if remaining == 0 {
		// j was exactly a sampled bit
		if sampleIdx > 0 && sampleIdx-1 < uint64(len(s.pos)) {
			return s.pos[sampleIdx-1] + 1
		}
		return 0
	}

	// Sequential scan from startPos
	N := s.bv.Bits()
	var running uint64

	// Start with the first word (potentially skewed)
	if startPos < N && startPos%64 != 0 {
		width := 64 - (startPos % 64)
		if startPos+width > N {
			width = N - startPos
		}

		val, _ := s.bv.OnesInRange(startPos, width)
		if running+val >= remaining {
			word, _ := s.bv.Uint64(startPos, width)
			pos := broadword.Select64(word, remaining-running)
			return startPos + pos + 1
		}
		running += val
		startPos += width
	}

	// Fast scan in 64-bit blocks
	for i := startPos; i < N; i += 64 {
		width := uint64(64)
		if i+width > N {
			width = N - i
		}

		val, _ := s.bv.OnesInRange(i, width)
		if running+val >= remaining {
			word, _ := s.bv.Uint64(i, width)
			pos := broadword.Select64(word, remaining-running)
			return i + pos + 1
		}
		running += val
	}

	return 0
}

// Space returns the extra memory in bytes allocated by the select structure.
func (s *Select9) Space() uint64 {
	return uint64(unsafe.Sizeof(*s)) + uint64(cap(s.pos))*8
}
