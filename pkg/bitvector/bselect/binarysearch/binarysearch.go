//
// binarysearch.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package binarysearch provides a binary search implementation of select using a rank structure.
package binarysearch

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
)

// BinarySearch is an O(log N) select implementation that uses a rank data structure.
type BinarySearch struct {
	bv   bitvector.Bitvector
	rank rank.Rank
}

// New returns a new BinarySearch select structure.
func New(bv bitvector.Bitvector) *BinarySearch {
	return &BinarySearch{
		bv:   bv,
		rank: rank9.New(bv),
	}
}

// Select returns the 0-indexed position of the j-th set bit (1 <= j <= total_ones).
func (bs *BinarySearch) Select(j uint64) uint64 {
	if j == 0 {
		return 0
	}

	N := bs.bv.Bits()
	// rank.Rank returns the number of set bits in [0, i)
	totalOnes := bs.rank.Rank(N)

	if j > totalOnes {
		return 0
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
			return res + 1
		}
	}

	return 0
}

// Space returns the extra memory in bytes allocated by the select structure (excluding the rank structure).
func (bs *BinarySearch) Space() uint64 {
	return 0
}
