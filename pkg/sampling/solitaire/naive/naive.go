//
// naive.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package naive

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"unsafe"
)

// Naive implementation of a simple linear scan sampling method.
type Naive struct {
	n     int
	probs []float64
	rng   urand.Source
}

// New creates a new Naive sampler.
func New(weights []uint64, rng urand.Source) *Naive {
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

	probs := make([]float64, n)
	cumulative := 0.0
	for i, w := range weights {
		cumulative += float64(w) / float64(sum)
		probs[i] = cumulative
	}

	return &Naive{
		n:     n,
		probs: probs,
		rng:   rng,
	}
}

// Draw returns a sample from the distribution.
func (n *Naive) Draw() uint64 {
	rU := n.rng.Float64()
	for i := 0; i < n.n; i++ {
		if rU <= n.probs[i] {
			return uint64(i)
		}
	}
	return uint64(n.n - 1)
}

// Space returns the memory usage in bytes of the data structure.
func (n *Naive) Space() uint64 {
	return uint64(unsafe.Sizeof(*n)) + uint64(cap(n.probs))*8
}
