//
// select9.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package select9 provides a directory-based implementation of select.
package bselect9

import (
	"fmt"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/broadword"
)

// Select9 is a space-efficient data structure for answering select queries.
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

// Select returns the 0-indexed position of the j-th set bit (1 <= j <= total_ones).
func (s *Select9) Select(j uint64) (uint64, error) {
	if j == 0 {
		return 0, fmt.Errorf("Select index j must be greater than 0")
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
			startPos = s.pos[len(s.pos)-1] + 1
			remaining = j - (uint64(len(s.pos)) * s.step)
		}
	}
	
	if remaining == 0 {
		// j was exactly a sampled bit
		return s.pos[sampleIdx-1], nil
	}

	// Sequential scan from startPos
	N := s.bv.Bits()
	var running uint64
	
	// Start with the first word (potentially skewed)
	if startPos % 64 != 0 {
		width := 64 - (startPos % 64)
		if startPos + width > N {
			width = N - startPos
		}
		
		val, _ := s.bv.OnesInRange(startPos, width)
		if running + val >= remaining {
			word, _ := s.bv.Uint64(startPos, width)
			pos := broadword.Select64(word, remaining-running)
			return startPos + pos, nil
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
		if running + val >= remaining {
			word, _ := s.bv.Uint64(i, width)
			pos := broadword.Select64(word, remaining-running)
			return i + pos, nil
		}
		running += val
	}

	return 0, fmt.Errorf("Bitvector does not contain %d set bits", j)
}

// Space returns the extra memory in bytes allocated by the select structure.
func (s *Select9) Space() uint64 {
	return uint64(unsafe.Sizeof(*s)) + uint64(len(s.pos))*8
}
