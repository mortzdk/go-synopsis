//
// select9.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package bselect9 provides a directory-based implementation of select.
package bselect9

import (
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/broadword"
)

// secondaryWordSpanThreshold is the word-span above which a primary block is
// considered "sparse" and gets an explicit secondary inventory (see the
// Select9 doc comment). Chosen empirically with
// BenchmarkSelect9ThresholdSweep (select9_threshold_bench_test.go), which
// rebuilds a 20M-bit bitmap at four densities (0.5, 0.25, 0.15, 0.10 -- the
// range where a block's expected span of roughly 8/density words actually
// straddles the 8-64 candidate thresholds, unlike the much sparser
// 10%-0.01% range this fix targets, where every candidate threshold from 8
// to 64 triggers the secondary index identically) and measures Select's
// cost and Space() for each candidate threshold:
//
//	density=0.50 (span~16 words): threshold  8/16 -> sparse, ~98.9MB,  180-234ns/op
//	                               threshold 32/64 -> dense,  ~0.33MB, 418-465ns/op
//	density=0.25 (span~32 words): threshold  8/16/32 -> sparse, ~40.5MB, 195-270ns/op
//	                               threshold 64       -> dense,  ~0.18MB, 534ns/op
//	density=0.15 (span~53 words): threshold  8/16/32 -> sparse, ~25.9MB, 167-257ns/op
//	                               threshold 64       -> dense,  ~0.10MB, 841ns/op
//	density=0.10 (span~80 words): all four thresholds -> sparse, ~16.6MB, 165-225ns/op
//
// This shows the threshold only matters in the 15%-50% density band: below
// it (the sparse regime this fix is actually for) every candidate behaves
// identically, and above roughly 50% the span is small enough that no
// candidate triggers the secondary index. 32 was chosen because it is the
// largest candidate that still captures the 15%-25% win (257-270ns vs.
// 533-841ns for threshold=64) while avoiding the 98MB blowup threshold 8/16
// pay at 50% density for a bitmap whose blocks are in fact already cheap to
// scan (328KB instead, a ~300x reduction) -- i.e. it is the point past
// which a block is sparse enough that the secondary index's cost clearly
// buys back more latency than it costs in space.
//
// This is a package-level var rather than a const purely so
// BenchmarkSelect9ThresholdSweep can override it to reproduce the sweep;
// production code always uses this default of 32 and nothing in the public
// API lets a caller change it.
var secondaryWordSpanThreshold uint64 = 32

// noSecondary marks a primary block that has no secondary inventory entry
// (i.e. it is dense enough that the existing linear scan is already cheap).
const noSecondary = ^uint64(0)

// Select9 is a space-efficient data structure for answering select queries.
//
// Grounded in: "Broadword Implementation of Rank/Select Queries" (Vigna, WEA 2008),
// Section 5 ("select9"). The paper's select9 construction has two inventories:
//
//  1. A primary inventory that records the absolute position of one bit out
//     of every d*sqrt(d) ones (512 in the paper's worked example, d=64).
//     This repo uses a fixed step of 512, which is the same idea with the
//     sqrt(sqrt(N))-adaptive sizing replaced by a fixed constant -- a
//     reasonable simplification, since the paper's own example already
//     settles on 512 as the practical value.
//  2. A secondary inventory that adaptively encodes the positions of the
//     ones *within* each primary block, using six density-dependent tiers
//     (spans of <2, <16, <128 words use compact interleaved counts tied to
//     rank9's internal structure; spans of <256, <512 words use explicit
//     16-bit/32-bit offsets; otherwise explicit full positions) so that
//     Select is worst-case O(1) -- "four cache misses" per the paper --
//     regardless of how sparse the bitmap is.
//
// This implementation adds a secondary inventory, but as a deliberately
// *simplified two-tier* adaptation of the paper's six-tier scheme, not a
// byte-for-byte reproduction:
//
//   - Tier 1 ("dense enough"): if a primary block's span, measured in 64-bit
//     words from its first bit to its last sampled bit, is below
//     secondaryWordSpanThreshold, no secondary data is stored for that block
//     at all, and Select falls back to the original word-by-word linear
//     scan (OnesInRange/Uint64 in a loop), exactly as before this change.
//   - Tier 2 ("sparse"): if the span is at or above the threshold, every
//     one-bit's absolute position within that block is stored explicitly in
//     a flat []uint64 (secPos), with one []uint64 offset per block
//     (secOffset) pointing at where that block's run of positions begins.
//     Locating the j-th one in such a block becomes a single array index:
//     O(1), no scanning, no per-query allocation.
//
// The tradeoff against the paper's six-tier scheme is a known, larger
// constant space overhead for sparse blocks (this stores one full uint64 per
// one-bit, rather than packing into 16/32-bit offsets or counts), in
// exchange for a much simpler, lower-risk implementation. The secondary
// index is built once in New (preprocessing cost is paid there) and is
// intentionally isolated behind secOffset/secPos and
// secondaryWordSpanThreshold so that a later, separate piece of work can
// swap in the paper's full six-tier encoding and compare the two schemes
// on space/latency without touching the primary inventory or Select9's
// public API.
type Select9 struct {
	bv   bitvector.Bitvector
	pos  []uint64 // Position of every 512th 1-bit
	step uint64   // Number of 1-bits between sampled positions
	ones uint64   // Total number of 1-bits in bv (cached, used for tail-block bounds)

	// Secondary inventory (simplified two-tier adaptation of the paper's
	// six-tier scheme, see doc comment above). secOffset has one entry per
	// primary block (len(pos)+1 blocks: the len(pos) full step-sized blocks
	// plus one trailing partial block after the last sample, if any); each
	// entry is either noSecondary (use the linear scan) or an index into
	// secPos where that block's ones are stored, in order, as absolute bit
	// positions.
	secOffset []uint64
	secPos    []uint64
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

	s := &Select9{
		bv:   bv,
		pos:  positions,
		step: step,
		ones: count,
	}
	s.buildSecondary(N)

	return s
}

// buildSecondary scans every primary block once and, for those whose
// word-span is at or above secondaryWordSpanThreshold, records the absolute
// position of every one-bit in the block into the flat secPos array. This
// is a one-time preprocessing cost paid in New; see the Select9 doc comment
// for the design.
func (s *Select9) buildSecondary(N uint64) {
	numFullBlocks := uint64(len(s.pos))

	hasTail := s.ones > numFullBlocks*s.step
	numBlocks := numFullBlocks
	if hasTail {
		numBlocks++
	}

	if numBlocks == 0 {
		return
	}

	secOffset := make([]uint64, numBlocks)
	var secPos []uint64

	for b := uint64(0); b < numBlocks; b++ {
		var startBit uint64
		if b > 0 {
			startBit = s.pos[b-1] + 1
		}

		var endBit uint64
		if b < numFullBlocks {
			endBit = s.pos[b]
		} else {
			// Trailing partial block: no sampled last bit, so conservatively
			// bound the scan at the end of the bit array. This can only
			// over-estimate the span (and so over-trigger the secondary
			// index) for this single trailing block, never under-estimate
			// it and risk missing a secondary entry that Select would need.
			if N == 0 {
				secOffset[b] = noSecondary
				continue
			}
			endBit = N - 1
		}

		if endBit < startBit {
			secOffset[b] = noSecondary
			continue
		}

		startWord := startBit / 64
		endWord := endBit / 64
		span := endWord - startWord + 1

		if span < secondaryWordSpanThreshold {
			secOffset[b] = noSecondary
			continue
		}

		secOffset[b] = uint64(len(secPos))

		for w := startWord; w <= endWord; w++ {
			wordBit := w * 64
			width := uint64(64)
			if wordBit+width > N {
				width = N - wordBit
			}

			word, _ := s.bv.Uint64(wordBit, width)
			for word != 0 {
				tz := uint64(bits.TrailingZeros64(word))
				bitPos := wordBit + tz
				if bitPos >= startBit && bitPos <= endBit {
					secPos = append(secPos, bitPos)
				}
				word &= word - 1
			}
		}
	}

	s.secOffset = secOffset
	s.secPos = secPos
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
	blockIdx := uint64(0)

	if sampleIdx > 0 {
		if sampleIdx-1 < uint64(len(s.pos)) {
			startPos = s.pos[sampleIdx-1] + 1
			remaining = j - (sampleIdx * s.step)
			blockIdx = sampleIdx
		} else {
			// j might be beyond the last sample.
			if len(s.pos) == 0 {
				startPos = 0
				remaining = j
				blockIdx = 0
			} else {
				startPos = s.pos[len(s.pos)-1] + 1
				remaining = j - (uint64(len(s.pos)) * s.step)
				blockIdx = uint64(len(s.pos))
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

	// Secondary inventory lookup: if this primary block was sparse enough at
	// construction time (span >= secondaryWordSpanThreshold) to have an
	// explicit inventory of every one's absolute position, this resolves
	// Select in O(1) with a single array index, independent of how sparse
	// the underlying bitmap is. Otherwise fall through to the linear scan
	// exactly as before this secondary index existed.
	if blockIdx < uint64(len(s.secOffset)) {
		if off := s.secOffset[blockIdx]; off != noSecondary {
			blockCount := s.step
			if blockIdx == uint64(len(s.pos)) {
				blockCount = s.ones - uint64(len(s.pos))*s.step
			}
			if remaining <= blockCount {
				return s.secPos[off+remaining-1] + 1
			}
			// remaining > blockCount means j is out of range (beyond the
			// total number of ones); fall through so the scan below runs
			// off the end of the bit array and returns 0, matching the
			// pre-existing out-of-range behavior.
		}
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
	return uint64(unsafe.Sizeof(*s)) + uint64(cap(s.pos))*8 +
		uint64(cap(s.secOffset))*8 + uint64(cap(s.secPos))*8
}
