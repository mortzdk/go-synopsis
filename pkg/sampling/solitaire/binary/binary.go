//
// binary.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package binary

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"unsafe"
)

// Binary implementation of a balanced binary tree search method for sampling.
type Binary struct {
	n       int
	weights []uint64
	tree    []float64
	rng     urand.Source
}

// New creates a new Binary sampler.
func New(weights []uint64, rng urand.Source) *Binary {
	n := len(weights)
	if n == 0 {
		return nil
	}

	size := 1
	for size < n {
		size <<= 1
	}

	tree := make([]float64, 2*size)
	for i := 0; i < n; i++ {
		tree[size+i] = float64(weights[i])
	}

	for i := size - 1; i > 0; i-- {
		tree[i] = tree[2*i] + tree[2*i+1]
	}

	return &Binary{
		n:       n,
		weights: weights,
		tree:    tree,
		rng:     rng,
	}
}

// Draw returns a sample from the distribution.
func (b *Binary) Draw() uint64 {
	r := b.rng.Float64() * b.tree[1]
	idx := 1
	size := len(b.tree) / 2

	for idx < size {
		left := b.tree[2*idx]
		if r < left {
			idx = 2 * idx
		} else {
			r -= left
			idx = 2*idx + 1
		}
	}

	res := uint64(idx - size)
	if res >= uint64(b.n) {
		return uint64(b.n - 1)
	}
	return res
}

// Space returns the memory usage in bytes of the data structure.
func (b *Binary) Space() uint64 {
	return uint64(unsafe.Sizeof(*b)) + uint64(len(b.tree))*8
}
