//
// algl.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package algl

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math"
)

// AlgorithmL implementation of Li's Algorithm L for reservoir sampling.
// This algorithm uses fewer random numbers than Algorithm R.
type AlgorithmL[T any] struct {
	k         int
	n         uint64
	w         float64
	next      uint64
	reservoir []T
	rng       urand.Source
}

// New creates a new Algorithm L sampler with reservoir size k.
func New[T any](k int, rng urand.Source) *AlgorithmL[T] {
	if k <= 0 {
		return nil
	}
	return &AlgorithmL[T]{
		k:         k,
		n:         0,
		reservoir: make([]T, 0, k),
		rng:       rng,
	}
}

// initW draws the initial W once the reservoir has been filled, per Li
// (1994): W = exp(log(U) / k).
func (r *AlgorithmL[T]) initW() {
	r.w = math.Exp(math.Log(r.rng.Float64()) / float64(r.k))
	r.computeNext()
}

// updateW advances W multiplicatively after each replacement, per Li
// (1994): W := W * exp(log(U) / k). W must never be redrawn from scratch
// after the initial fill, since the algorithm's O(k(1 + log(n/k))) expected
// cost relies on W shrinking monotonically over the stream.
func (r *AlgorithmL[T]) updateW() {
	r.w *= math.Exp(math.Log(r.rng.Float64()) / float64(r.k))
	r.computeNext()
}

// computeNext draws the index of the next replacement: next = n + floor(log(U) / log(1-W)) + 1.
func (r *AlgorithmL[T]) computeNext() {
	r.next = r.n + uint64(math.Log(r.rng.Float64())/math.Log(1.0-r.w)) + 1
}

// Update adds an item to the reservoir.
func (r *AlgorithmL[T]) Update(item T) {
	r.n++
	if len(r.reservoir) < r.k {
		r.reservoir = append(r.reservoir, item)
		if len(r.reservoir) == r.k {
			// Initialize for Algorithm L jumps
			r.initW()
		}
	} else if r.n == r.next {
		// Replace a random element
		j := urand.Intn(r.rng, r.k)
		r.reservoir[j] = item
		// Advance W multiplicatively and draw the next jump
		r.updateW()
	}
}

// Draw returns the current reservoir.
func (r *AlgorithmL[T]) Draw() []T {
	return r.reservoir
}

// Reset clears the reservoir.
func (r *AlgorithmL[T]) Reset() {
	r.n = 0
	clear(r.reservoir)
	r.reservoir = r.reservoir[:0]
}
