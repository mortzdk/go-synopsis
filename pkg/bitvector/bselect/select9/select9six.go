//
// select9six.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package bselect9

import (
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/broadword"
)

// Select9Six is a faithful, six-tier adaptation of "Broadword Implementation
// of Rank/Select Queries" (Vigna, WEA 2008), Section 5's select9
// construction, kept as a separate, isolated type so it can be benchmarked
// side-by-side against the already-merged, deliberately simplified two-tier
// Select9 in this same package without disturbing Select9's public API or
// its internal secOffset/secPos/secondaryWordSpanThreshold fields.
//
// Like Select9, it shares the same primary inventory (the absolute position
// of every 512th one). It differs only in the secondary inventory, which
// here follows the paper's actual six density-dependent tiers instead of
// Select9's two:
//
//  1. span < 8 words ("s<2" in the paper): no secondary data at all; the bit
//     is found directly by a broadword scan of the block's own words (the
//     paper's "the bit can be located inside the basic block").
//  2. span < 64 words ("s<16"): an 8-lane, single-level index of cumulative
//     one-counts (one uint16 per lane, 2 words total) narrows the search to
//     one of 8 roughly-equal sub-ranges of the block, each at most 8 words
//     wide, which is then scanned directly.
//  3. span < 512 words ("s<128"): a two-level, 8x8-lane index (72 uint16
//     entries total, 18 words -- matching the paper's own count exactly)
//     narrows the search to one of 64 sub-ranges, each still at most 8 words
//     wide, in two lookups instead of one.
//  4. span < 1024 words ("s<256"): every one's bit offset relative to the
//     block's start is stored explicitly as a uint16 (this fits exactly,
//     since the maximum possible offset for a sub-1024-word span is
//     1023*64+63 = 65535).
//  5. span < 2048 words ("s<512"): same as (4), but as a uint32 (needed once
//     a span can exceed 65536 bits).
//  6. span >= 2048 words (otherwise): every one's absolute bit position is
//     stored explicitly as a uint64 -- the same encoding Select9's two-tier
//     scheme uses unconditionally for every block at or above its own
//     (much lower) threshold.
//
// The paper derives these boundaries from a quantity s = (q\d)\alpha -
// (p\d)\alpha (d=64 the word size, alpha=4, p and q the bit positions of the
// two primary-inventory samples bracketing the block, "\" integer
// division), i.e. the number of 64-bit "secondary storage" words available
// for that block at a fixed allocation ratio of one secondary word per
// alpha=4 data words. This implementation approximates s directly from the
// block's word span W (the same quantity Select9's own threshold already
// measures) via s ~= W/alpha, so the six conditions on s (s<2, s<16, s<128,
// s<256, s<512, else) become the six conditions on W used above (W<8, W<64,
// W<512, W<1024, W<2048, else) -- consistent up to the rounding effects of
// the nested integer divisions in the original s, which do not change which
// tier a block falls into except possibly exactly at a boundary. This
// mirrors how Select9's own secondaryWordSpanThreshold already measures a
// block's span in words rather than reconstructing s exactly.
//
// In the worst case this answers Select in a small, input-size-independent
// number of array lookups plus at most one bounded (<=8-word) linear scan --
// the same O(1), "four cache misses" guarantee the paper claims for its
// construction -- while using asymptotically less secondary-inventory space
// than Select9's two-tier scheme for sparse blocks, which always pays one
// full uint64 per one-bit once a block crosses its (much lower) threshold.
type Select9Six struct {
	bv   bitvector.Bitvector
	pos  []uint64 // Position of every 512th 1-bit (same primary inventory as Select9).
	step uint64   // Number of 1-bits between sampled positions.
	ones uint64   // Total number of 1-bits in bv.

	// blockTier/blockOffset parallel s.pos (plus one trailing entry for a
	// partial tail block, if any): blockTier[b] identifies which of the six
	// encodings below block b uses, and blockOffset[b] is the starting
	// index of that block's data in the corresponding flat array.
	blockTier   []sixTier
	blockOffset []uint64

	small  []uint16 // Tier 2 data: 8 uint16 lanes per block.
	medium []uint16 // Tier 3 data: 9 uint16 lanes per block (1 upper + 8 sub, interleaved).
	off16  []uint16 // Tier 4 data: one relative bit offset per one-bit.
	off32  []uint32 // Tier 5 data: one relative bit offset per one-bit.
	abs64  []uint64 // Tier 6 data: one absolute bit position per one-bit.
}

// sixTier identifies which of the paper's six secondary-index encodings a
// given primary block uses.
type sixTier uint8

const (
	sixTierScan sixTier = iota
	sixTierSmall
	sixTierMedium
	sixTier16
	sixTier32
	sixTier64
)

// Word-span thresholds approximating the paper's s<2, s<16, s<128, s<256,
// s<512 boundaries (see the Select9Six doc comment for the derivation).
const (
	sixSpanScan   = 8
	sixSpanSmall  = 64
	sixSpanMedium = 512
	sixSpan16     = 1024
	sixSpan32     = 2048
)

// fanOut is sqrt(d) for d=64 (the word size): the number of lanes in each
// level of the tier-2/tier-3 packed indexes, matching the paper's own choice
// of d=64, alpha=4.
const fanOut = 8

// NewSix returns a new Select9Six select structure: the paper's full
// six-tier secondary-inventory construction, built on the same 512-one
// primary inventory as Select9. See the Select9Six doc comment.
func NewSix(bv bitvector.Bitvector) *Select9Six {
	pos, ones := buildPrimaryInventorySix(bv)

	s := &Select9Six{
		bv:   bv,
		pos:  pos,
		step: 512,
		ones: ones,
	}
	s.buildSecondary(bv.Bits())

	return s
}

// buildPrimaryInventorySix constructs the same primary inventory as
// Select9.New (the absolute position of every 512th one-bit), duplicated
// here rather than shared so that this file never needs to touch Select9's
// own (already-merged) fields or constructor.
func buildPrimaryInventorySix(bv bitvector.Bitvector) ([]uint64, uint64) {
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

		for nextSample := ((count / step) + 1) * step; nextSample <= count+ones; nextSample += step {
			targetRankInWord := nextSample - count
			word, _ := bv.Uint64(i, width)
			p := broadword.Select64(word, targetRankInWord)
			positions = append(positions, i+p)
		}
		count += ones
	}

	return positions, count
}

// buildSecondary scans every primary block once and records, for each, the
// tier-appropriate secondary data (see the Select9Six doc comment).
func (s *Select9Six) buildSecondary(N uint64) {
	numFullBlocks := uint64(len(s.pos))

	hasTail := s.ones > numFullBlocks*s.step
	numBlocks := numFullBlocks
	if hasTail {
		numBlocks++
	}

	if numBlocks == 0 {
		return
	}

	s.blockTier = make([]sixTier, numBlocks)
	s.blockOffset = make([]uint64, numBlocks)

	for b := uint64(0); b < numBlocks; b++ {
		var startBit uint64
		if b > 0 {
			startBit = s.pos[b-1] + 1
		}

		var endBit uint64
		if b < numFullBlocks {
			endBit = s.pos[b]
		} else {
			if N == 0 {
				s.blockTier[b] = sixTierScan
				continue
			}
			endBit = N - 1
		}

		if endBit < startBit {
			s.blockTier[b] = sixTierScan
			continue
		}

		startWord := startBit / 64
		endWord := endBit / 64
		span := endWord - startWord + 1

		// Cumulative one-count of this block's own bits (bits strictly
		// within [startBit, endBit]), one entry per word boundary plus a
		// leading zero. A block's first/last word can be shared with a
		// neighboring block when a sample position does not fall on a word
		// boundary, so this must filter by bit position, not just use raw
		// per-word popcounts.
		cum := make([]uint64, span+1)
		var running uint64
		for i := uint64(0); i < span; i++ {
			w := startWord + i
			wordBit := w * 64
			width := uint64(64)
			if wordBit+width > N {
				width = N - wordBit
			}

			word, _ := s.bv.Uint64(wordBit, width)
			for wd := word; wd != 0; wd &= wd - 1 {
				tz := uint64(bits.TrailingZeros64(wd))
				bitPos := wordBit + tz
				if bitPos >= startBit && bitPos <= endBit {
					running++
				}
			}
			cum[i+1] = running
		}

		switch {
		case span < sixSpanScan:
			s.blockTier[b] = sixTierScan

		case span < sixSpanSmall:
			s.blockTier[b] = sixTierSmall
			s.blockOffset[b] = uint64(len(s.small))
			segWidth := ceilDiv(span, fanOut)
			for k := uint64(0); k < fanOut; k++ {
				idx := k * segWidth
				if idx > span {
					idx = span
				}
				s.small = append(s.small, uint16(cum[idx]))
			}

		case span < sixSpanMedium:
			s.blockTier[b] = sixTierMedium
			s.blockOffset[b] = uint64(len(s.medium))
			segWidth1 := ceilDiv(span, fanOut)
			segWidth2 := ceilDiv(segWidth1, fanOut)
			for k := uint64(0); k < fanOut; k++ {
				upperIdx := k * segWidth1
				if upperIdx > span {
					upperIdx = span
				}
				upperCount := cum[upperIdx]
				s.medium = append(s.medium, uint16(upperCount))
				for j := uint64(0); j < fanOut; j++ {
					subIdx := upperIdx + j*segWidth2
					if subIdx > span {
						subIdx = span
					}
					s.medium = append(s.medium, uint16(cum[subIdx]-upperCount))
				}
			}

		case span < sixSpan16:
			s.blockTier[b] = sixTier16
			s.blockOffset[b] = uint64(len(s.off16))
			s.forEachOne(startWord, endWord, startBit, endBit, N, func(bitPos uint64) {
				s.off16 = append(s.off16, uint16(bitPos-startBit))
			})

		case span < sixSpan32:
			s.blockTier[b] = sixTier32
			s.blockOffset[b] = uint64(len(s.off32))
			s.forEachOne(startWord, endWord, startBit, endBit, N, func(bitPos uint64) {
				s.off32 = append(s.off32, uint32(bitPos-startBit))
			})

		default:
			s.blockTier[b] = sixTier64
			s.blockOffset[b] = uint64(len(s.abs64))
			s.forEachOne(startWord, endWord, startBit, endBit, N, func(bitPos uint64) {
				s.abs64 = append(s.abs64, bitPos)
			})
		}
	}
}

// forEachOne invokes fn, in ascending order, once per one-bit in
// [startBit, endBit] found while scanning words startWord..endWord
// (inclusive).
func (s *Select9Six) forEachOne(startWord, endWord, startBit, endBit, N uint64, fn func(bitPos uint64)) {
	for w := startWord; w <= endWord; w++ {
		wordBit := w * 64
		width := uint64(64)
		if wordBit+width > N {
			width = N - wordBit
		}

		word, _ := s.bv.Uint64(wordBit, width)
		for wd := word; wd != 0; wd &= wd - 1 {
			tz := uint64(bits.TrailingZeros64(wd))
			bitPos := wordBit + tz
			if bitPos >= startBit && bitPos <= endBit {
				fn(bitPos)
			}
		}
	}
}

// ceilDiv returns ceil(a/b) for positive b.
func ceilDiv(a, b uint64) uint64 {
	return (a + b - 1) / b
}

// findSegment returns the index of the last lane in prefix (a monotonically
// non-decreasing array of fanOut cumulative counts, prefix[0] == 0) whose
// value is strictly less than remaining, along with remaining's value
// relative to that lane's start. Used to locate which of the fanOut
// sub-ranges of a tier-2/tier-3 block contains the target rank.
func findSegment(prefix [fanOut]uint16, remaining uint64) (idx uint64, local uint64) {
	for k := uint64(1); k < fanOut; k++ {
		if uint64(prefix[k]) < remaining {
			idx = k
		} else {
			break
		}
	}
	local = remaining - uint64(prefix[idx])
	return idx, local
}

// scanFromBit performs the same bounded forward broadword scan used by
// Select9's own fallback path: starting at an arbitrary (not necessarily
// word-aligned) absolute bit position, it returns the 0-indexed absolute
// position of the target-th one-bit encountered from there onward, or
// s.bv.Bits() if fewer than target ones remain from that point on (so the
// caller can detect "not found"/"out of range" without a separate sentinel
// type).
func (s *Select9Six) scanFromBit(startBit, target uint64) uint64 {
	N := s.bv.Bits()
	var running uint64
	pos := startBit

	if pos < N && pos%64 != 0 {
		width := 64 - (pos % 64)
		if pos+width > N {
			width = N - pos
		}

		val, _ := s.bv.OnesInRange(pos, width)
		if running+val >= target {
			word, _ := s.bv.Uint64(pos, width)
			off := broadword.Select64(word, target-running)
			return pos + off
		}
		running += val
		pos += width
	}

	for i := pos; i < N; i += 64 {
		width := uint64(64)
		if i+width > N {
			width = N - i
		}

		val, _ := s.bv.OnesInRange(i, width)
		if running+val >= target {
			word, _ := s.bv.Uint64(i, width)
			off := broadword.Select64(word, target-running)
			return i + off
		}
		running += val
	}

	return N
}

// Select returns the 1-indexed position of the j-th set bit (1 <= j <= total_ones).
func (s *Select9Six) Select(j uint64) uint64 {
	if j == 0 {
		return 0
	}

	N := s.bv.Bits()

	sampleIdx := j / s.step
	var startPos, remaining, blockIdx uint64
	remaining = j

	if sampleIdx > 0 {
		if sampleIdx-1 < uint64(len(s.pos)) {
			startPos = s.pos[sampleIdx-1] + 1
			remaining = j - sampleIdx*s.step
			blockIdx = sampleIdx
		} else if len(s.pos) == 0 {
			startPos = 0
			remaining = j
			blockIdx = 0
		} else {
			startPos = s.pos[len(s.pos)-1] + 1
			remaining = j - uint64(len(s.pos))*s.step
			blockIdx = uint64(len(s.pos))
		}
	}

	if remaining == 0 {
		if sampleIdx > 0 && sampleIdx-1 < uint64(len(s.pos)) {
			return s.pos[sampleIdx-1] + 1
		}
		return 0
	}

	if blockIdx < uint64(len(s.blockTier)) {
		blockCount := s.step
		if blockIdx == uint64(len(s.pos)) {
			blockCount = s.ones - uint64(len(s.pos))*s.step
		}

		if remaining <= blockCount {
			var endBit uint64
			if blockIdx < uint64(len(s.pos)) {
				endBit = s.pos[blockIdx]
			} else if N > 0 {
				endBit = N - 1
			}
			startWord := startPos / 64
			endWord := endBit / 64

			switch s.blockTier[blockIdx] {
			case sixTierSmall:
				base := s.blockOffset[blockIdx]
				var prefix [fanOut]uint16
				copy(prefix[:], s.small[base:base+fanOut])
				k, local := findSegment(prefix, remaining)

				span := endWord - startWord + 1
				segWidth := ceilDiv(span, fanOut)
				segStartBit := startPos
				if k > 0 {
					segStartBit = (startWord + k*segWidth) * 64
				}
				if pos := s.scanFromBit(segStartBit, local); pos < N {
					return pos + 1
				}
				return 0

			case sixTierMedium:
				base := s.blockOffset[blockIdx]
				var upper [fanOut]uint16
				for k := uint64(0); k < fanOut; k++ {
					upper[k] = s.medium[base+k*(fanOut+1)]
				}
				uk, ulocal := findSegment(upper, remaining)

				var sub [fanOut]uint16
				subBase := base + uk*(fanOut+1) + 1
				copy(sub[:], s.medium[subBase:subBase+fanOut])
				sk, slocal := findSegment(sub, ulocal)

				span := endWord - startWord + 1
				segWidth1 := ceilDiv(span, fanOut)
				segWidth2 := ceilDiv(segWidth1, fanOut)
				segStartBit := startPos
				if uk > 0 || sk > 0 {
					segStartBit = (startWord + uk*segWidth1 + sk*segWidth2) * 64
				}
				if pos := s.scanFromBit(segStartBit, slocal); pos < N {
					return pos + 1
				}
				return 0

			case sixTier16:
				base := s.blockOffset[blockIdx]
				return startPos + uint64(s.off16[base+remaining-1]) + 1

			case sixTier32:
				base := s.blockOffset[blockIdx]
				return startPos + uint64(s.off32[base+remaining-1]) + 1

			case sixTier64:
				base := s.blockOffset[blockIdx]
				return s.abs64[base+remaining-1] + 1
			}
			// sixTierScan: no secondary data, fall through to the generic
			// scan below.
		}
	}

	if pos := s.scanFromBit(startPos, remaining); pos < N {
		return pos + 1
	}
	return 0
}

// Space returns the extra memory in bytes allocated by the select structure.
func (s *Select9Six) Space() uint64 {
	return uint64(unsafe.Sizeof(*s)) +
		uint64(cap(s.pos))*8 +
		uint64(cap(s.blockTier))*1 +
		uint64(cap(s.blockOffset))*8 +
		uint64(cap(s.small))*2 +
		uint64(cap(s.medium))*2 +
		uint64(cap(s.off16))*2 +
		uint64(cap(s.off32))*4 +
		uint64(cap(s.abs64))*8
}
