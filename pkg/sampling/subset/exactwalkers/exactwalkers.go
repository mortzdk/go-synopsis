//
// exactwalkers.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package exactwalkers

import (
	"unsafe"
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/walkers"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// ExactWalkers implementation for sampling exactly k items without replacement
// using Walker's Alias method and rejection sampling.
type ExactWalkers struct {
	k       int
	n       int
	w       *walkers.Walkers
	rng     urand.Source
}

// New creates a new ExactWalkers sampler.
func New(k int, weights []uint64, rng urand.Source) *ExactWalkers {
	if k <= 0 || len(weights) == 0 {
		return nil
	}
	w := walkers.New(weights, rng)
	if w == nil {
		return nil
	}
	return &ExactWalkers{
		k:   k,
		n:   len(weights),
		w:   w,
		rng: rng,
	}
}

// Draw returns a sample of exactly k unique indices.
func (e *ExactWalkers) Draw() []uint64 {
	sampled := make([]uint64, 0, e.k)
	words := (e.n + 63) / 64
	bv := make([]uint64, words)

	q := 0
	for q < e.k {
		d := e.w.Draw()
		word := d / 64
		idx := d % 64
		pattern := uint64(1) << idx
		
		if (bv[word] & pattern) == 0 {
			bv[word] |= pattern
			sampled = append(sampled, d)
			q++
		}
	}
	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (e *ExactWalkers) Space() uint64 {
	return uint64(unsafe.Sizeof(*e)) + e.w.Space()
}
