//
// vitterz.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package vitterz

import (
	"math"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// AlgorithmZ implementation of Vitter's Algorithm Z for reservoir sampling
// (Vitter, 1985). This algorithm calculates skip distances to bypass
// elements, resulting in significant performance improvements over Algorithm
// R for large streams. Grounded in the paper's Section 8 optimized
// implementation: Algorithm X's skip-count recurrence is used while
// t <= 22*k, after which Algorithm Z's rejection-acceptance technique (the
// h(S)/cg(X) squeeze test, falling back to the exact f(S)/cg(X) test) takes
// over for the rest of the stream - see getSkip below.
type AlgorithmZ[T any] struct {
	k          int
	n          uint64
	reservoir  []T
	rng        urand.Source
	W          float64
	rowstoskip uint64
}

// New creates a new Algorithm Z sampler with reservoir size k.
func New[T any](k int, rng urand.Source) *AlgorithmZ[T] {
	if k <= 0 {
		return nil
	}
	return &AlgorithmZ[T]{
		k:         k,
		n:         0,
		reservoir: make([]T, 0, k),
		rng:       rng,
	}
}

// Update adds an item to the reservoir.
func (r *AlgorithmZ[T]) Update(item T) {
	r.n++
	if len(r.reservoir) < r.k {
		r.reservoir = append(r.reservoir, item)
		if len(r.reservoir) == r.k {
			// Initialize W and rowstoskip
			u := r.rng.Float64()
			for u == 0.0 { // Ensure log(u) is defined
				u = r.rng.Float64()
			}
			r.W = math.Exp(-math.Log(u) / float64(r.k))
			r.rowstoskip = r.getSkip()
		}
		return
	}

	if r.rowstoskip == 0 {
		j := urand.Intn(r.rng, r.k)
		r.reservoir[j] = item
		r.rowstoskip = r.getSkip()
	} else {
		r.rowstoskip--
	}
}

// Draw returns the current reservoir.
func (r *AlgorithmZ[T]) Draw() []T {
	return r.reservoir
}

// Reset clears the reservoir.
func (r *AlgorithmZ[T]) Reset() {
	r.n = 0
	clear(r.reservoir)
	r.reservoir = r.reservoir[:0]
	r.rowstoskip = 0
	r.W = 0
}

// getSkip calculates the number of elements to skip.
// Ported from PostgreSQL src/backend/utils/misc/sampling.c which implements
// Vitter's Algorithm Z / Algorithm X.
func (r *AlgorithmZ[T]) getSkip() uint64 {
	t := float64(r.n)
	k := float64(r.k)

	if t <= 22.0*k {
		// Algorithm X
		v := r.rng.Float64()
		s := 0.0
		t = t + 1.0
		quot := (t - k) / t
		for quot > v {
			s += 1.0
			t += 1.0
			quot *= (t - k) / t
		}
		return uint64(s)
	}

	// Algorithm Z
	W := r.W
	term := t - k + 1.0
	var S float64

	for {
		U := r.rng.Float64()
		X := t * (W - 1.0)
		S = math.Floor(X)

		// Test if U <= h(S)/cg(X)
		tmp := (t + 1.0) / term
		lhs := math.Exp(math.Log(((U * tmp * tmp) * (term + S)) / (t + X)) / k)
		rhs := (((t + X) / (term + S)) * term) / t
		if lhs <= rhs {
			r.W = rhs / lhs
			break
		}

		// Test if U <= f(S)/cg(X)
		y := (((U * (t + 1.0)) / term) * (t + S + 1.0)) / (t + X)
		var denom, numerLim float64
		if k < S {
			denom = t
			numerLim = term + S
		} else {
			denom = t - k + S
			numerLim = t + 1.0
		}
		for numer := t + S; numer >= numerLim; numer -= 1.0 {
			y *= numer / denom
			denom -= 1.0
		}
		u := r.rng.Float64()
		for u == 0.0 { // Ensure log(u) is defined
			u = r.rng.Float64()
		}
		r.W = math.Exp(-math.Log(u) / k)
		if math.Exp(math.Log(y) / k) <= (t + X) / t {
			break
		}
	}
	return uint64(S)
}
