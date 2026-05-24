//
// reservoir.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package reservoir provides algorithms for sampling from a data stream.
package reservoir

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math"
)

// Sampler is an interface for reservoir sampling.
type Sampler[T any] interface {
	// Update adds an item to the reservoir.
	Update(item T)
	// Sample returns the current reservoir.
	Sample() []T
	// Reset clears the reservoir.
	Reset()
}

// AlgorithmR implementation of Waterman's Algorithm R for reservoir sampling.
type AlgorithmR[T any] struct {
	k         int
	n         uint64
	reservoir []T
	rng       urand.Source
}

// NewAlgorithmR creates a new Algorithm R sampler with reservoir size k.
func NewAlgorithmR[T any](k int, rng urand.Source) *AlgorithmR[T] {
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

// Sample returns the current reservoir.
func (r *AlgorithmR[T]) Sample() []T {
	return r.reservoir
}

// Reset clears the reservoir.
func (r *AlgorithmR[T]) Reset() {
	r.n = 0
	r.reservoir = r.reservoir[:0]
}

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

// NewAlgorithmL creates a new Algorithm L sampler with reservoir size k.
func NewAlgorithmL[T any](k int, rng urand.Source) *AlgorithmL[T] {
	if k <= 0 {
		return nil
	}
	res := &AlgorithmL[T]{
		k:         k,
		n:         0,
		reservoir: make([]T, 0, k),
		rng:       rng,
	}
	res.initW()
	return res
}

func (r *AlgorithmL[T]) initW() {
	// W = exp(log(U) / k)
	r.w = math.Exp(math.Log(r.rng.Float64()) / float64(r.k))
	// next = floor(log(U) / log(1-W))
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
		// Update W and next
		r.initW()
	}
}

// Sample returns the current reservoir.
func (r *AlgorithmL[T]) Sample() []T {
	return r.reservoir
}

// Reset clears the reservoir.
func (r *AlgorithmL[T]) Reset() {
	r.n = 0
	r.reservoir = r.reservoir[:0]
}
