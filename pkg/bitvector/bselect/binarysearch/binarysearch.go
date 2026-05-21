//
// binarysearch.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package binarysearch provides a binary search implementation of select using a rank structure.
package binarysearch

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank"
)

// BinarySearch is an O(log N) select implementation that uses a rank data structure.
type BinarySearch struct {
	bv   bitvector.Bitvector
	rank rank.Rank
}

// New returns a new BinarySearch select structure.
func New(bv bitvector.Bitvector, r rank.Rank) *BinarySearch {
	return &BinarySearch{
		bv:   bv,
		rank: r,
	}
}

// Select returns the 0-indexed position of the j-th set bit (1 <= j <= total_ones).
func (bs *BinarySearch) Select(j uint64) (uint64, error) {
	if j == 0 {
		return 0, fmt.Errorf("Select index j must be greater than 0")
	}

	N := bs.bv.Bits()
	totalOnes := bs.rank.Rank(N)
	// Check if the last bit is set
	lastBit, _ := bs.bv.Uint8(N-1, 1)
	if lastBit == 1 {
		totalOnes++
	}

	if j > totalOnes {
		return 0, fmt.Errorf("Bitvector does not contain %d set bits", j)
	}

	low := uint64(0)
	high := N - 1
	res := N

	for low <= high {
		mid := low + (high-low)/2
		r := bs.rank.Rank(mid + 1)
		
		if r >= j {
			res = mid
			if mid == 0 {
				break
			}
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	if res < N {
		// Verify it's actually a 1 bit
		bit, _ := bs.bv.Uint8(res, 1)
		if bit == 1 {
			return res, nil
		}
	}

	return 0, fmt.Errorf("Select failed to find bit %d", j)
}

// Space returns the extra memory in bytes allocated by the select structure (excluding the rank structure).
func (bs *BinarySearch) Space() uint64 {
	return 0
}
