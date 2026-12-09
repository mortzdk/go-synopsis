//
// nonsystematic.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package nonsystematic

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/urand"

	"math/bits"
	"unsafe"
)

// Nonsystematic implementation of the non-systematic sampling method from Bringmann and Larsen (2013).
//
// Draw's hot path uses the same fixed-point technique as vose.New/vose.Draw:
// a single rng.Uint64() draw is split via bits.Mul64 into an unbiased index
// (hi) and a full-64-bit-precision uniform remainder (lo), used for the
// per-branch rejection test instead of reusing a float64's shared, and
// therefore narrower, mantissa bits for both the index and the rejection
// draw. The large-sum branch compares lo directly against the raw stored
// weight (both are already scaled to the same 2^64 denominator, since w is
// always 64).
//
// The small-sum branch's rejection-test cutoff is decoded from weights (the
// compressed, bit-packed representation already built in New - see acceptCutoff
// below) on every Draw call, rather than cached in a separate owned []uint64
// of the same length (an earlier version of this file did that, identical in
// spirit to systematic.go/succinct.go's own acceptCutoff cache). weights
// already stores this exact information, just packed at w or w-c bits per
// item instead of a flat 64 bits, and the whole point of that packing is to
// keep this structure's size close to the paper's succinct bound; a separate
// full-width cache duplicates that same O(n) words of data a second time,
// which is exactly the per-item redundancy succinctness exists to avoid - see
// succinct.go's own doc comment for the fuller version of this argument,
// which applies identically here.
type Nonsystematic struct {
	n       int
	c       uint8
	w       uint8
	t       bool // True if large sum case
	sum     float64
	weights *wordvector.Wordvector // Compressed or plain weights
	iBv     *wordvector.Wordvector
	iRank   bitvector.Rank
	bBv     *wordvector.Wordvector
	bRank   bitvector.Rank
	rng     urand.Source
	// Cached fields
	w64      uint64
	wc64     uint64
	totalB   uint64  // small-sum case only
	nOverSum float64 // small-sum case only
}

// acceptCutoff computes the fixed-point accept cutoff for a decoded weight
// w, identical in spirit to succinct.go's own acceptCutoff: accept iff
// lo >= cutoff, where cutoff = (1-frac)*2^64 and frac is the fractional
// part of w*nOverSum. Kept as a small, simple function so the compiler can
// inline it into Draw's hot path.
func acceptCutoff(w uint64, nOverSum float64) uint64 {
	val := float64(w) * nOverSum
	frac := val - float64(int(val))
	oneMinusFrac := 1.0 - frac
	if oneMinusFrac >= 1.0 {
		return ^uint64(0)
	}
	return uint64(oneMinusFrac * 18446744073709551616.0)
}

// New returns a new Nonsystematic sampler.
func New(weights []uint64, rng urand.Source) *Nonsystematic {
	n := len(weights)
	if n == 0 {
		return nil
	}

	c := uint8(7)
	w := uint8(64)
	wc := w - c
	twoWc := uint64(1) << wc

	var sum uint64
	for _, weight := range weights {
		sum += weight
	}
	if sum == 0 {
		return nil
	}

	sumF := float64(sum)

	// Large Sum condition (*) from paper
	// t := sum >= 2^(w-c-1) * n
	t := sumF >= float64(uint64(1)<<(wc-1))*float64(n)

	ns := &Nonsystematic{
		n:    n,
		c:    c,
		w:    w,
		t:    t,
		sum:  sumF,
		rng:  rng,
		w64:  uint64(w),
		wc64: uint64(wc),
	}

	if t {
		// Large Sum case: store weights plainly
		bv := wordvector.New(uint64(n) * uint64(w))
		for i, weight := range weights {
			bv.SetUint64(uint64(i)*uint64(w), uint64(w), weight)
		}
		ns.weights = bv
	} else {
		// Small Sum case: compress weights
		iBv := wordvector.New(uint64(n))

		var totalBitPos uint64
		for i, weight := range weights {
			if weight >= twoWc {
				totalBitPos += uint64(w)
				iBv.SetUint8(uint64(i), 1, 1)
			} else {
				totalBitPos += uint64(wc)
				iBv.SetUint8(uint64(i), 1, 0)
			}
		}

		compressedWeights := wordvector.New(totalBitPos)
		var currPos uint64
		for i, weight := range weights {
			bit, _ := iBv.Uint8(uint64(i), 1)
			if bit == 1 {
				compressedWeights.SetUint64(currPos, uint64(w), weight)
				currPos += uint64(w)
			} else {
				compressedWeights.SetUint64(currPos, uint64(wc), weight)
				currPos += uint64(wc)
			}
		}
		ns.weights = compressedWeights
		ns.iBv = iBv
		ns.iRank = rank9.New(iBv)

		nOverSum := float64(n) / sumF

		var totalB uint64
		for _, weight := range weights {
			totalB += uint64(float64(weight)*nOverSum) + 1
		}

		bBv := wordvector.New(totalB + 1)
		var offset uint64
		for _, weight := range weights {
			offset += uint64(float64(weight)*nOverSum) + 1
			bBv.SetUint8(offset, 1, 1)
		}
		ns.bBv = bBv
		ns.bRank = rank9.New(bBv)
		ns.totalB = bBv.Bits() - 1
		ns.nOverSum = nOverSum
	}

	return ns
}

// Draw returns a sample from the distribution.
func (ns *Nonsystematic) Draw() uint64 {
	if ns.t {
		for {
			// w is always 64 (see New), so the raw stored weight p and lo
			// share the same 2^64 denominator: accepting iff lo < p is
			// exactly equivalent to accepting with probability p/2^64,
			// without needing any float64 multiply or precomputed cutoff.
			hi, lo := bits.Mul64(ns.rng.Uint64(), uint64(ns.n))
			i := hi
			p, _ := ns.weights.Uint64(i*ns.w64, ns.w64)

			if lo >= p {
				continue
			}
			return i
		}
	} else {
		for {
			hi, lo := bits.Mul64(ns.rng.Uint64(), ns.totalB)
			k := hi

			res := ns.bRank.Rank(k + 1)

			bit, _ := ns.bBv.Uint8(k, 1)
			if k == 0 || bit == 1 {
				countHigh := ns.iRank.Rank(res)
				offset := countHigh*ns.w64 + (res-countHigh)*ns.wc64

				var p uint64
				bitI, _ := ns.iBv.Uint8(res, 1)
				if bitI == 1 {
					p, _ = ns.weights.Uint64(offset, ns.w64)
				} else {
					p, _ = ns.weights.Uint64(offset, ns.wc64)
				}

				if lo < acceptCutoff(p, ns.nOverSum) {
					continue
				}
			}
			return res
		}
	}
}

// Space returns the memory usage in bytes of the data structure.
func (ns *Nonsystematic) Space() uint64 {
	total := ns.weights.Space() + uint64(unsafe.Sizeof(*ns))
	if !ns.t {
		total += ns.iBv.Space() + ns.iRank.Space() + ns.bBv.Space() + ns.bRank.Space()
	}
	return total
}
