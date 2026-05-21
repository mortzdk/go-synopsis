//
// simdvector.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// A bitvector implementation using uint64 slices and SIMD acceleration.
//
// Distributed under terms of the MIT license.
//

package wordvector

import (
	"encoding/binary"
	"fmt"
	"math/bits"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
)

// Simdvector datastructure provides a bitvector implementation using a uint64
// slice and SIMD acceleration for counting operations.
type Simdvector struct {
	Wordvector
}

// NewSimd creates a new Simdvector
func NewSimd(bits uint64) *Simdvector {
	wv := New(bits)
	return &Simdvector{
		Wordvector: *wv,
	}
}

// OnesInRange for Simdvector overrides the default implementation to use
// SIMD acceleration for the aligned middle portion of the range.
func (s *Simdvector) OnesInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > s.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width == 0 {
		return 0, nil
	}

	startIndex := offset / WordSize
	endIndex := (offset + width - 1) / WordSize

	startBit := offset % WordSize
	endBit := (offset + width - 1) % WordSize

	if startIndex == endIndex {
		val := s.data[startIndex]
		var mask uint64
		if bitvector.NativeEndian == binary.BigEndian {
			mask = ((uint64(1) << width) - 1) << (WordSize - 1 - endBit)
		} else {
			mask = ((uint64(1) << width) - 1) << startBit
		}
		return uint64(bits.OnesCount64(val & mask)), nil
	}

	var count uint64

	// First word
	if bitvector.NativeEndian == binary.BigEndian {
		maskStart := (uint64(1) << (WordSize - startBit)) - 1
		count += uint64(bits.OnesCount64(s.data[startIndex] & maskStart))
	} else {
		maskStart := ^((uint64(1) << startBit) - 1)
		count += uint64(bits.OnesCount64(s.data[startIndex] & maskStart))
	}

	// Aligned Middle words (SIMD acceleration)
	middleStart := startIndex + 1
	middleEnd := endIndex

	if middleEnd > middleStart {
		count += popcount(s.data[middleStart:middleEnd])
	}

	// Last word
	if bitvector.NativeEndian == binary.BigEndian {
		maskEnd := ^((uint64(1) << (WordSize - 1 - endBit)) - 1)
		count += uint64(bits.OnesCount64(s.data[endIndex] & maskEnd))
	} else {
		maskEnd := (uint64(1) << (endBit + 1)) - 1
		count += uint64(bits.OnesCount64(s.data[endIndex] & maskEnd))
	}

	return count, nil
}

// LeadingZerosInRange for Simdvector overrides the default implementation
// to use SIMD "Skip-Zero" optimization.
func (s *Simdvector) LeadingZerosInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > s.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width == 0 {
		return 0, nil
	}

	startIndex := offset / WordSize
	startBit := offset % WordSize

	var leading uint64
	remainingWidth := width

	// Handle first skewed word
	if startBit > 0 {
		val := s.data[startIndex]
		currentWidth := WordSize - startBit
		if currentWidth > remainingWidth {
			currentWidth = remainingWidth
		}

		var zeros uint64
		if bitvector.NativeEndian == binary.BigEndian {
			shifted := val << startBit
			zeros = uint64(bits.LeadingZeros64(shifted))
		} else {
			shifted := val >> startBit
			zeros = uint64(bits.TrailingZeros64(shifted))
		}

		if zeros > currentWidth {
			zeros = currentWidth
		}

		leading += zeros
		if zeros < currentWidth {
			return leading, nil
		}

		remainingWidth -= currentWidth
		startIndex++
	}

	// Mid-aligned portion (Skip-Zero optimization)
	if remainingWidth >= WordSize {
		words := remainingWidth / WordSize
		skipped := skipZeros(s.data[startIndex : startIndex+words])
		
		leading += uint64(skipped) * WordSize
		if skipped < int(words) {
			// Found a non-zero word, find exact bit
			val := s.data[startIndex+uint64(skipped)]
			var zeros uint64
			if bitvector.NativeEndian == binary.BigEndian {
				zeros = uint64(bits.LeadingZeros64(val))
			} else {
				zeros = uint64(bits.TrailingZeros64(val))
			}
			leading += zeros
			return leading, nil
		}
		
		startIndex += uint64(words)
		remainingWidth %= WordSize
	}

	// Handle last skewed word
	if remainingWidth > 0 {
		val := s.data[startIndex]
		var zeros uint64
		if bitvector.NativeEndian == binary.BigEndian {
			zeros = uint64(bits.LeadingZeros64(val))
		} else {
			zeros = uint64(bits.TrailingZeros64(val))
		}
		if zeros > remainingWidth {
			zeros = remainingWidth
		}
		leading += zeros
	}

	return leading, nil
}

// TrailingZerosInRange for Simdvector overrides the default implementation
// to use SIMD "Skip-Zero" optimization.
func (s *Simdvector) TrailingZerosInRange(offset uint64, width uint64) (uint64, error) {
	if offset+width > s.bits {
		return 0, fmt.Errorf("Range exceed the bits in the bitvector")
	}

	if width == 0 {
		return 0, nil
	}

	endIndex := (offset + width - 1) / WordSize
	endBit := (offset + width - 1) % WordSize

	var trailing uint64
	remainingWidth := width

	// Handle last skewed word
	if endBit < WordSize-1 {
		val := s.data[endIndex]
		currentWidth := uint64(endBit + 1)
		if currentWidth > remainingWidth {
			currentWidth = remainingWidth
		}

		var zeros uint64
		if bitvector.NativeEndian == binary.BigEndian {
			shifted := val >> (WordSize - 1 - endBit)
			mask := (uint64(1) << currentWidth) - 1
			zeros = uint64(bits.TrailingZeros64(shifted & mask))
		} else {
			shifted := val << (WordSize - 1 - endBit)
			mask := ^((uint64(1) << (WordSize - currentWidth)) - 1)
			zeros = uint64(bits.LeadingZeros64(shifted & mask))
		}

		if zeros > currentWidth {
			zeros = currentWidth
		}
		
		trailing += zeros
		if zeros < currentWidth {
			return trailing, nil
		}
		
		remainingWidth -= currentWidth
		endIndex--
	}

	// Mid-aligned portion (Skip-Zero optimization)
	if remainingWidth >= WordSize {
		words := remainingWidth / WordSize
		// Search from the end of the range
		skipped := skipZerosReverse(s.data[endIndex-uint64(words)+1 : endIndex+1])
		
		trailing += uint64(skipped) * WordSize
		if skipped < int(words) {
			val := s.data[endIndex-uint64(skipped)]
			var zeros uint64
			if bitvector.NativeEndian == binary.BigEndian {
				zeros = uint64(bits.TrailingZeros64(val))
			} else {
				zeros = uint64(bits.LeadingZeros64(val))
			}
			trailing += zeros
			return trailing, nil
		}
		
		endIndex -= uint64(words)
		remainingWidth %= WordSize
	}

	// Handle first skewed word
	if remainingWidth > 0 {
		val := s.data[endIndex]
		var zeros uint64
		if bitvector.NativeEndian == binary.BigEndian {
			// Logical trailing on BE is bit 63
			zeros = uint64(bits.TrailingZeros64(val | (^uint64(0) << remainingWidth)))
			if val == 0 {
				zeros = remainingWidth
			} else {
				zeros = uint64(bits.TrailingZeros64(val))
			}
		} else {
			// Logical trailing on LE is bit 0
			zeros = uint64(bits.LeadingZeros64(val << (WordSize - remainingWidth)))
		}
		if zeros > remainingWidth {
			zeros = remainingWidth
		}
		trailing += zeros
	}

	return trailing, nil
}
