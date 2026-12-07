//
// algr.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package algr

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// AlgorithmR implementation of Waterman's Algorithm R for reservoir sampling.
type AlgorithmR[T any] struct {
	k         int
	n         uint64
	reservoir []T
	rng       urand.Source
}

// New creates a new Algorithm R sampler with reservoir size k.
func New[T any](k int, rng urand.Source) *AlgorithmR[T] {
	if k <= 0 {
		return nil
	}
	return &AlgorithmR[T]{
		k:         k,
		n:         0,
		reservoir: make([]T, 0, k),
		rng:       rng,
	}
}

// Update adds an item to the reservoir.
func (r *AlgorithmR[T]) Update(item T) {
	r.n++
	if len(r.reservoir) < r.k {
		r.reservoir = append(r.reservoir, item)
	} else {
		// Pick random index j in [0, n)
		j := urand.Intn(r.rng, int(r.n))
		if j < r.k {
			r.reservoir[j] = item
		}
	}
}

// Draw returns the current reservoir.
func (r *AlgorithmR[T]) Draw() []T {
	return r.reservoir
}

// Reset clears the reservoir.
func (r *AlgorithmR[T]) Reset() {
	r.n = 0
	clear(r.reservoir)
	r.reservoir = r.reservoir[:0]
}
