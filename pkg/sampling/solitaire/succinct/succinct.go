//
// succinct.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package succinct

import (
	"math/bits"

	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/urand"

	"unsafe"
)

// Succinct implementation of the succinct systematic sampling method from Bringmann and Larsen (2013).
//
// Draw's hot path uses the same fixed-point technique as vose.New/vose.Draw:
// a single rng.Uint64() draw is split via bits.Mul64 into an unbiased slot
// index hi in [0, totalB) and a full-64-bit-precision uniform remainder lo
// in [0, 2^64), used for the rejection test instead of reusing a float64's
// shared, and therefore narrower, mantissa bits for both the index and the
// rejection draw.
//
// Unlike an earlier version of this file, the per-item rejection-test cutoff
// is computed on demand in Draw (see acceptCutoff below) from a retained
// reference to the caller's own weights slice, rather than precomputed once
// into a separate owned []uint64 of the same length. The reference
// implementation this package ports (Bringmann & Larsen's own succinct.c)
// does the same: it keeps a pointer into the caller's weights array and
// recomputes the rejection fraction from it on every Draw call, and its own
// reported "redundancy" (the paper's succinctness measure) excludes that
// array's bytes entirely, since the caller already holds it as the problem's
// input regardless of which sampling method is used on it - it is not
// overhead this structure introduces. A precomputed, separately-owned cutoff
// array (the earlier version's approach) is measurably faster per Draw call
// (no per-item float64 work on the hot path) but duplicates that same O(n)
// words of data into a second, structure-owned array, which is exactly the
// per-item redundancy a succinct structure exists to avoid; for a type whose
// entire purpose is a small memory footprint, that trade is the wrong one to
// make by default, so this file prefers the reference's choice - a small,
// fixed-point rejection-cutoff computation (still full 64-bit-precision
// fixed-point, not the reference's bare float64, per this repo's own
// preference for fixed-point over float64 in hot sampling paths) once per
// Draw call, in exchange for keeping Space() close to what the paper claims.
//
// Because of this, New no longer takes a one-time snapshot of weights: it
// keeps the caller's slice itself, and Draw reads from it on every call.
// Mutating that slice's contents after New returns silently changes future
// Draw results instead of being safely ignored, unlike the earlier
// precomputed-cutoff version. Callers that need to change weights after
// construction must build a new Succinct instead.
type Succinct struct {
	n        int
	weights  []uint64
	bv       *wordvector.Wordvector
	rank     bitvector.Rank
	totalB   uint64
	nOverSum float64
	rng      urand.Source
}

// acceptCutoff computes, for original item i, the fixed-point accept cutoff
// used on the designated rejection-test slot of that item's run: accept iff
// lo >= cutoff, where cutoff = (1-frac)*2^64 and frac is the fractional part
// of weights[i]*nOverSum. Kept as a small, simple function so the compiler
// can inline it into Draw's hot path despite it now running once per call
// instead of once per item at construction time.
func acceptCutoff(w uint64, nOverSum float64) uint64 {
	val := float64(w) * nOverSum
	frac := val - float64(int(val))
	oneMinusFrac := 1.0 - frac
	if oneMinusFrac >= 1.0 {
		return ^uint64(0)
	}
	return uint64(oneMinusFrac * 18446744073709551616.0)
}

// New creates a new Succinct sampler.
func New(weights []uint64, rng urand.Source) *Succinct {
	n := len(weights)
	if n == 0 {
		return nil
	}

	var sum uint64
	for _, w := range weights {
		sum += w
	}
	if sum == 0 {
		return nil
	}

	nOverSum := float64(n) / float64(sum)

	totalB := 0
	for _, w := range weights {
		totalB += int(float64(w)*nOverSum) + 1
	}

	bv := wordvector.New(uint64(totalB + 1))
	offset := 0
	for _, w := range weights {
		offset += int(float64(w)*nOverSum) + 1
		bv.SetUint8(uint64(offset), 1, 1)
	}

	rankIndex := rank9.New(bv)

	return &Succinct{
		n:        n,
		weights:  weights,
		bv:       bv,
		rank:     rankIndex,
		totalB:   uint64(offset),
		nOverSum: nOverSum,
		rng:      rng,
	}
}

// Draw returns a sample from the distribution.
func (s *Succinct) Draw() uint64 {
	for {
		hi, lo := bits.Mul64(s.rng.Uint64(), s.totalB)
		k := hi
		res := s.rank.Rank(k + 1)

		bit, _ := s.bv.Uint8(k, 1)
		if k == 0 || bit == 1 {
			if lo < acceptCutoff(s.weights[res], s.nOverSum) {
				continue
			}
		}

		return res
	}
}

// Space returns the memory usage in bytes of the data structure, not
// counting the caller-owned weights slice retained in New (see the type's
// doc comment for why: that array is the problem's own input, held by the
// caller regardless of which sampling method is used on it, not overhead
// this structure introduces - matching this package's reference
// implementation's own succinctness accounting).
func (s *Succinct) Space() uint64 {
	return s.bv.Space() + s.rank.Space() + uint64(unsafe.Sizeof(*s))
}
