//
// naivepopcount.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package naivepopcount provides a sequential scan implementation of select.
package naivepopcount

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector"

	"unsafe"
)

// NaivePopcount is a sequential scan implementation of Select.
type NaivePopcount struct {
	bv bitvector.Bitvector
}

// New returns a new NaivePopcount select structure.
func New(bv bitvector.Bitvector) *NaivePopcount {
	return &NaivePopcount{bv: bv}
}

// Select returns the 0-indexed position of the j-th set bit (1 <= j <= total_ones).
func (np *NaivePopcount) Select(j uint64) uint64 {
	if j == 0 {
		return 0 // fmt.Errorf("Select index j must be greater than 0")
	}

	N := np.bv.Bits()
	var runningCount uint64

	// Process in 64-bit chunks
	for i := uint64(0); i < N; i += 64 {
		width := uint64(64)
		if i+width > N {
			width = N - i
		}

		ones, _ := np.bv.OnesInRange(i, width)
		if runningCount+ones >= j {
			// The j-th bit is in this chunk. Find it.
			for k := uint64(0); k < width; k++ {
				bit, _ := np.bv.Uint8(i+k, 1)
				if bit == 1 {
					runningCount++
					if runningCount == j {
						return i + k + 1
					}
				}
			}
		}
		runningCount += ones
	}

	return 0 // fmt.Errorf("Bitvector does not contain %d set bits", j)
}

// Space returns the extra memory in bytes allocated by the select structure.
func (np *NaivePopcount) Space() uint64 {
	return uint64(unsafe.Sizeof(*np))
}
