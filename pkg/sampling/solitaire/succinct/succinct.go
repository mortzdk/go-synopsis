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
type Succinct struct {
	n            int
	acceptCutoff []uint64
	bv           *wordvector.Wordvector
	rank         bitvector.Rank
	sum          float64
	totalB       uint64
	nOverSum     float64
	rng          urand.Source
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

	// Precompute, for each original item, the fixed-point accept cutoff
	// used on the designated rejection-test slot of that item's run:
	// accept iff lo >= cutoff, where cutoff = (1-frac)*2^64 and frac is
	// the fractional part of weights[i]*nOverSum. This replaces
	// recomputing frac from scratch on every Draw() call.
	acceptCutoff := make([]uint64, n)
	for i, w := range weights {
		val := float64(w) * nOverSum
		frac := val - float64(int(val))
		oneMinusFrac := 1.0 - frac
		if oneMinusFrac >= 1.0 {
			acceptCutoff[i] = ^uint64(0)
		} else {
			acceptCutoff[i] = uint64(oneMinusFrac * 18446744073709551616.0)
		}
	}

	return &Succinct{
		n:            n,
		acceptCutoff: acceptCutoff,
		bv:           bv,
		rank:         rankIndex,
		sum:          float64(sum),
		totalB:       uint64(offset),
		nOverSum:     nOverSum,
		rng:          rng,
	}
}

// Draw returns a sample from the distribution.
func (s *Succinct) Draw() uint64 {
	for {
		hi, lo := bits.Mul64(s.rng.Uint64(), s.totalB)
		k := hi
		res := s.rank.Rank(k + 1)

		bit, _ := s.bv.Uint8(k+1, 1)
		if k == 0 || bit == 1 {
			if lo < s.acceptCutoff[res] {
				continue
			}
		}

		return res
	}
}

// Space returns the memory usage in bytes of the data structure.
func (s *Succinct) Space() uint64 {
	return s.bv.Space() + s.rank.Space() + uint64(unsafe.Sizeof(*s)) + uint64(cap(s.acceptCutoff))*8
}
