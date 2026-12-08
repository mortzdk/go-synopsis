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
// always 64); the small-sum branch uses a precomputed fixed-point cutoff,
// identical in spirit to systematic.go/succinct.go's acceptCutoff.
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
	acceptCutoff []uint64 // small-sum case only
	w64          uint64
	wc64         uint64
	totalB       uint64 // small-sum case only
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

		// Precompute, for each original item, the fixed-point accept
		// cutoff used on the designated rejection-test slot of that
		// item's run: accept iff lo >= cutoff, where cutoff =
		// (1-frac)*2^64 and frac is the fractional part of
		// weights[i]*nOverSum. weights[i] is used directly here (rather
		// than re-deriving it from the compressed bitvector, as Draw used
		// to) since the compression is lossless and decodes back to the
		// exact same value.
		acceptCutoff := make([]uint64, n)
		for i, weight := range weights {
			val := float64(weight) * nOverSum
			frac := val - float64(int(val))
			oneMinusFrac := 1.0 - frac
			if oneMinusFrac >= 1.0 {
				acceptCutoff[i] = ^uint64(0)
			} else {
				acceptCutoff[i] = uint64(oneMinusFrac * 18446744073709551616.0)
			}
		}
		ns.acceptCutoff = acceptCutoff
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

			bit, _ := ns.bBv.Uint8(k+1, 1)
			if k == 0 || bit == 1 {
				if lo < ns.acceptCutoff[res] {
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
		total += ns.iBv.Space() + ns.iRank.Space() + ns.bBv.Space() + ns.bRank.Space() + uint64(cap(ns.acceptCutoff))*8
	}
	return total
}
