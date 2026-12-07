//
// achao.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package achao

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// A-Chao implementation for weighted reservoir sampling.
// Maintains a sample of size k from a stream where elements have weights.
type AChao[T any] struct {
	k         int
	wsum      float64
	reservoir []T
	rng       urand.Source
}

// New creates a new A-Chao sampler with reservoir size k.
func New[T any](k int, rng urand.Source) *AChao[T] {
	if k <= 0 {
		return nil
	}
	return &AChao[T]{
		k:         k,
		wsum:      0,
		reservoir: make([]T, 0, k),
		rng:       rng,
	}
}

// Update adds an item to the reservoir with a given weight.
func (a *AChao[T]) Update(item T, weight float64) {
	if weight <= 0 {
		return
	}
	if len(a.reservoir) < a.k {
		a.reservoir = append(a.reservoir, item)
		a.wsum += weight
	} else {
		a.wsum += weight
		if a.rng.Float64()*a.wsum <= weight {
			idx := urand.Intn(a.rng, a.k)
			a.reservoir[idx] = item
		}
	}
}

// Draw returns the current reservoir.
func (a *AChao[T]) Draw() []T {
	return a.reservoir
}

// Reset clears the reservoir.
func (a *AChao[T]) Reset() {
	a.wsum = 0
	clear(a.reservoir)
	a.reservoir = a.reservoir[:0]
}
