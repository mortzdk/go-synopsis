//
// simd_generic.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Generic fallbacks for SIMD-accelerated bit manipulation operations.
//
// Distributed under terms of the MIT license.
//

//go:build !amd64 || nosasm

package wordvector

import "math/bits"

func popcount(data []uint64) uint64 {
	var count uint64
	for _, v := range data {
		count += uint64(bits.OnesCount64(v))
	}
	return count
}

func skipZeros(data []uint64) int {
	for i, v := range data {
		if v != 0 {
			return i
		}
	}
	return len(data)
}

func skipZerosReverse(data []uint64) int {
	for i := len(data) - 1; i >= 0; i-- {
		if data[i] != 0 {
			return len(data) - 1 - i
		}
	}
	return len(data)
}
