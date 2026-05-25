//
// walkers.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package walkers

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math/bits"
	"unsafe"
)

// Walkers implementation of Walker's alias method for sampling from a discrete distribution.
type Walkers struct {
	n      int
	alias  []uint64
	cutoff []uint64
	rng    urand.Source
}

// New creates a new Walkers sampler.
func New(weights []uint64, rng urand.Source) *Walkers {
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

	x := make([]float64, n)
	for i, w := range weights {
		x[i] = float64(w) / float64(sum)
	}

	alias := make([]uint64, n)
	probs := make([]float64, n)

	HL := make([]int, n)
	h := -1
	l := n

	for i := 0; i < n; i++ {
		probs[i] = x[i] * float64(n)
		if probs[i] < 1.0 {
			h++
			HL[h] = i
		} else {
			l--
			HL[l] = i
		}
	}

	if h >= 0 && l < n {
		for k := 0; k < n-1; k++ {
			i := HL[k]
			j := HL[l]
			alias[i] = uint64(j)
			probs[j] += probs[i] - 1.0
			if probs[j] < 1.0 {
				l++
			}
			if l >= n {
				break
			}
		}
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

	return &Walkers{
		n:      n,
		alias:  alias,
		cutoff: cutoff,
		rng:    rng,
	}
}

// Draw returns a sample from the distribution.
func (w *Walkers) Draw() uint64 {
	hi, lo := bits.Mul64(w.rng.Uint64(), uint64(w.n))
	i := int(hi)
	if lo < w.cutoff[i] {
		return uint64(i)
	}
	return w.alias[i]
}

// Space returns the memory usage in bytes of the data structure.
func (w *Walkers) Space() uint64 {
	return uint64(unsafe.Sizeof(*w)) + uint64(cap(w.alias))*8 + uint64(cap(w.cutoff))*8
}
