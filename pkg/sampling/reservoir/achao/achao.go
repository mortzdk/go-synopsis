//
// achao.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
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
	if len(a.reservoir) < a.k {
		a.reservoir = append(a.reservoir, item)
		a.wsum += weight
	} else {
		a.wsum += weight
		prob := weight / a.wsum
		if a.rng.Float64() <= prob {
			idx := urand.Intn(a.rng, a.k)
			a.reservoir[idx] = item
		}
	}
}

// Sample returns the current reservoir.
func (a *AChao[T]) Sample() []T {
	return a.reservoir
}

// Reset clears the reservoir.
func (a *AChao[T]) Reset() {
	a.wsum = 0
	a.reservoir = a.reservoir[:0]
}
