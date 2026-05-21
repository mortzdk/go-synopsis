//go:build amd64 && !nosasm

package wordvector

import (
	"math/bits"
	"golang.org/x/sys/cpu"
)

var hasAVX2 = cpu.X86.HasAVX2

func popcount(data []uint64) uint64 {
	if len(data) == 0 {
		return 0
	}
	if hasAVX2 && len(data) >= 4 {
		// Process 32-byte chunks with AVX2
		simdLen := (len(data) / 4) * 4
		count := popcountAVX2(data[:simdLen])
		
		// Tail
		for i := simdLen; i < len(data); i++ {
			count += uint64(bits.OnesCount64(data[i]))
		}
		return count
	}

	// Fallback to scalar
	var count uint64
	for _, v := range data {
		count += uint64(bits.OnesCount64(v))
	}
	return count
}

func skipZeros(data []uint64) int {
	if len(data) == 0 {
		return 0
	}
	if hasAVX2 && len(data) >= 4 {
		simdLen := (len(data) / 4) * 4
		skipped := skipZerosAVX2(data[:simdLen])
		if skipped < simdLen {
			return skipped
		}
		// If all SIMD blocks were zero, check the tail
		for i := simdLen; i < len(data); i++ {
			if data[i] != 0 {
				return i
			}
		}
		return len(data)
	}

	for i, v := range data {
		if v != 0 {
			return i
		}
	}
	return len(data)
}

func skipZerosReverse(data []uint64) int {
	if len(data) == 0 {
		return 0
	}
	if hasAVX2 && len(data) >= 4 {
		// Aligned from the end
		rem := len(data) % 4
		for i := len(data) - 1; i >= len(data)-rem; i-- {
			if data[i] != 0 {
				return len(data) - 1 - i
			}
		}
		
		simdBlocks := len(data) / 4
		if simdBlocks > 0 {
			skipped := skipZerosReverseAVX2(data[:len(data)-rem])
			if skipped < simdBlocks * 4 {
				return skipped + rem
			}
		}
		return len(data)
	}

	for i := len(data) - 1; i >= 0; i-- {
		if data[i] != 0 {
			return len(data) - 1 - i
		}
	}
	return len(data)
}

// popcountAVX2 is implemented in simd_amd64.s
// It requires data to be a multiple of 4 uint64s (32 bytes).
func popcountAVX2(data []uint64) uint64

// skipZerosAVX2 returns the index of the first non-zero uint64.
// If all are zero, it returns len(data).
func skipZerosAVX2(data []uint64) int

// skipZerosReverseAVX2 returns the number of zero uint64s from the end.
func skipZerosReverseAVX2(data []uint64) int
