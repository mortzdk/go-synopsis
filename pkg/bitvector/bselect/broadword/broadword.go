//
// broadword.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package broadword provides a BMI2-accelerated implementation of select.
package broadword

import (
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

// Broadword is a sequential scan implementation of Select that uses
// BMI2 hardware acceleration for the final bit selection within a word.
//
// Grounded in: "Broadword Implementation of Rank/Select Queries" (Vigna, WEA 2008), whose
// broadword word-select technique this accelerates with the BMI2 PDEP/TZCNT instructions.
type Broadword struct {
	bv bitvector.Bitvector
}

// New returns a new Broadword select structure.
func New(bv bitvector.Bitvector) *Broadword {
	return &Broadword{bv: bv}
}

// Select returns the 1-indexed position of the j-th set bit (1 <= j <= total_ones).
func (bw *Broadword) Select(j uint64) uint64 {
	if j == 0 {
		return 0 // fmt.Errorf("Select index j must be greater than 0")
	}

	N := bw.bv.Bits()
	var runningCount uint64

	// Process in 64-bit chunks
	for i := uint64(0); i < N; i += 64 {
		width := uint64(64)
		if i+width > N {
			width = N - i
		}

		ones, _ := bw.bv.OnesInRange(i, width)
		if runningCount+ones >= j {
			// The j-th bit is in this chunk.
			// relativeJ is 1st, 2nd, etc bit within this chunk.
			relativeJ := j - runningCount

			word, _ := bw.bv.Uint64(i, width)

			pos := Select64(word, relativeJ)
			if pos >= width {
				return 0 // fmt.Errorf("Select logic error: pos %d > width %d", pos, width)
			}

			return i + pos + 1
		}
		runningCount += ones
	}

	return 0 // fmt.Errorf("Bitvector does not contain %d set bits", j)
}

// Space returns the extra memory in bytes allocated by the select structure.
func (bw *Broadword) Space() uint64 {
	return uint64(unsafe.Sizeof(*bw))
}

// Select64 finds the position of the j-th set bit (1st, 2nd, etc) in a 64-bit word.
// Implementation is hardware-specific.
func Select64(word uint64, j uint64) uint64 {
	if hasBMI2 {
		return select64BMI2(word, j)
	}

	// Software fallback: simple bit scan
	var count uint64
	for i := uint64(0); i < 64; i++ {
		if (word>>i)&1 == 1 {
			count++
			if count == j {
				return i
			}
		}
	}
	return 64
}
