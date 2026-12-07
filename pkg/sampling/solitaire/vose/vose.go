//
// vose.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package vose

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math/bits"
	"unsafe"
)

// Vose implementation of Vose's alias method for sampling from a discrete distribution.
//
// Grounded in: "A Linear Algorithm for Generating Random Numbers with a Given Distribution"
// (Vose, 1991). The small/large-stack construction matches the standard rendition of this
// algorithm exactly.
type Vose struct {
	n      int
	alias  []uint64
	cutoff []uint64
	rng    urand.Source
}

// New creates a new Vose sampler.
func New(weights []uint64, rng urand.Source) *Vose {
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

	scaledProbs := make([]float64, n)
	for i, w := range weights {
		scaledProbs[i] = (float64(w) * float64(n)) / float64(sum)
	}

	alias := make([]uint64, n)
	probs := make([]float64, n)

	small := make([]int, n)
	large := make([]int, n)
	smallPtr := 0
	largePtr := 0

	for i, p := range scaledProbs {
		if p < 1.0 {
			small[smallPtr] = i
			smallPtr++
		} else {
			large[largePtr] = i
			largePtr++
		}
	}

	for smallPtr > 0 && largePtr > 0 {
		// Pop small
		smallPtr--
		l := small[smallPtr]

		// Pop large
		largePtr--
		g := large[largePtr]

		probs[l] = scaledProbs[l]
		alias[l] = uint64(g)

		scaledProbs[g] = (scaledProbs[g] + scaledProbs[l]) - 1.0
		if scaledProbs[g] < 1.0 {
			small[smallPtr] = g
			smallPtr++
		} else {
			large[largePtr] = g
			largePtr++
		}
	}

	for largePtr > 0 {
		largePtr--
		g := large[largePtr]
		probs[g] = 1.0
	}

	for smallPtr > 0 {
		smallPtr--
		l := small[smallPtr]
		probs[l] = 1.0
	}

	cutoff := make([]uint64, n)
	for i := 0; i < n; i++ {
		// Store probability cutoff as fixed-point uint64 [0, 2^64)
		if probs[i] >= 1.0 {
			cutoff[i] = ^uint64(0)
		} else {
			cutoff[i] = uint64(probs[i] * 18446744073709551616.0)
		}
	}

	return &Vose{
		n:      n,
		alias:  alias,
		cutoff: cutoff,
		rng:    rng,
	}
}

// Draw returns a sample from the distribution.
func (v *Vose) Draw() uint64 {
	hi, lo := bits.Mul64(v.rng.Uint64(), uint64(v.n))
	i := int(hi)
	if lo < v.cutoff[i] {
		return uint64(i)
	}
	return v.alias[i]
}

// Space returns the memory usage in bytes of the data structure.
func (v *Vose) Space() uint64 {
	return uint64(unsafe.Sizeof(*v)) + uint64(cap(v.alias))*8 + uint64(cap(v.cutoff))*8
}
