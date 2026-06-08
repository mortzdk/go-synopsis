//
// efraimidis.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package efraimidis

import (
	"math"
	"slices"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type itemKey struct {
	index uint64
	key   float64
}

// Efraimidis implementation of weighted subset sampling of exactly k items without replacement
// using Exponential Keys (Efraimidis & Spirakis 2006).
type Efraimidis struct {
	k       int
	weights []float64
	rng     urand.Source
}

// New creates a new Efraimidis sampler.
func New(k int, weights []float64, rng urand.Source) *Efraimidis {
	n := len(weights)
	if k <= 0 || n == 0 || k > n {
		return nil
	}
	return &Efraimidis{
		k:       k,
		weights: weights,
		rng:     rng,
	}
}

// Draw returns a sample of exactly k unique indices.
func (e *Efraimidis) Draw() []uint64 {
	n := len(e.weights)
	keys := make([]itemKey, n)

	for i, w := range e.weights {
		if w <= 0.0 {
			keys[i] = itemKey{index: uint64(i), key: -math.MaxFloat64}
			continue
		}
		// u ~ U(0, 1) -> log(u) is negative.
		u := e.rng.Float64()
		for u == 0.0 { // Ensure log(u) is defined
			u = e.rng.Float64()
		}
		keys[i] = itemKey{
			index: uint64(i),
			key:   math.Log(u) / w,
		}
	}

	// Sort the keys in descending order (largest keys first, closest to 0)
	slices.SortFunc(keys, func(a, b itemKey) int {
		if a.key > b.key {
			return -1
		}
		if a.key < b.key {
			return 1
		}
		return 0
	})

	sampled := make([]uint64, e.k)
	for i := 0; i < e.k; i++ {
		sampled[i] = keys[i].index
	}

	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (e *Efraimidis) Space() uint64 {
	return uint64(unsafe.Sizeof(*e)) + uint64(len(e.weights))*8
}
