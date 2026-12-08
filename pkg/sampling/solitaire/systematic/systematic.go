//
// systematic.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package systematic

import (
	"math/bits"

	"github.com/mortzdk/go-synopsis/pkg/urand"

	"unsafe"
)

// Systematic implementation of the systematic sampling method from Bringmann and Larsen (2013).
//
// Draw's hot path uses the same fixed-point technique as vose.New/vose.Draw:
// a single rng.Uint64() draw is split via bits.Mul64 into an unbiased index
// hi in [0, len(a)) and a full-64-bit-precision uniform remainder lo in
// [0, 2^64), used for the first-occurrence rejection test instead of
// reusing a float64's shared, and therefore narrower, mantissa bits for
// both the index and the rejection draw.
type Systematic struct {
	weights      []uint64
	a            []uint32
	acceptCutoff []uint64
	nOverSum     float64
	rng          urand.Source
}

// New creates a new Systematic sampler.
func New(weights []uint64, rng urand.Source) *Systematic {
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

	// Calculate size of array A
	totalA := 0
	for _, w := range weights {
		totalA += int(float64(w)*nOverSum) + 1
	}

	a := make([]uint32, totalA)
	offset := 0
	for i, w := range weights {
		amount := int(float64(w)*nOverSum) + 1
		for j := 0; j < amount; j++ {
			a[offset+j] = uint32(i)
		}
		offset += amount
	}

	// Precompute, for each original item, the fixed-point accept cutoff
	// used on first occurrence of that item in A: accept iff lo >= cutoff,
	// where cutoff = (1-frac)*2^64 and frac is the fractional part of
	// weights[i]*nOverSum. This replaces recomputing frac from scratch on
	// every Draw() call.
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

	return &Systematic{
		weights:      weights,
		a:            a,
		acceptCutoff: acceptCutoff,
		nOverSum:     nOverSum,
		rng:          rng,
	}
}

// Draw returns a sample from the distribution.
func (s *Systematic) Draw() uint64 {
	for {
		hi, lo := bits.Mul64(s.rng.Uint64(), uint64(len(s.a)))
		k := hi
		res := s.a[k]

		if k == 0 || s.a[k-1] != res {
			// First occurrence of this value in A: redraw unless lo lands
			// in the accept region, which happens with probability frac
			// (see acceptCutoff's construction in New).
			if lo < s.acceptCutoff[res] {
				continue
			}
		}

		return uint64(res)
	}
}

// Space returns the memory usage in bytes of the data structure.
func (s *Systematic) Space() uint64 {
	return uint64(cap(s.a))*4 + uint64(cap(s.acceptCutoff))*8 + uint64(unsafe.Sizeof(*s)) + uint64(cap(s.weights))*8
}
