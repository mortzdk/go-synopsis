//
// exact.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package exact

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math/bits"
	"unsafe"
)

// Exact implementation for sampling exactly k items without replacement
// using a binary tree of sums.
type Exact struct {
	k       int
	n       int
	tree    []float64
	scratch []float64
	leaves  int
	rng     urand.Source
}

// New creates a new Exact sampler.
func New(k int, weights []float64, rng urand.Source) *Exact {
	n := len(weights)
	if k <= 0 || n == 0 || k > n {
		return nil
	}

	size := 1
	if n > 1 {
		size = 1 << bits.Len64(uint64(n-1))
	}

	tree := make([]float64, 2*size)
	for i := 0; i < n; i++ {
		tree[size+i] = weights[i]
	}

	for i := size - 1; i > 0; i-- {
		tree[i] = tree[2*i] + tree[2*i+1]
	}

	return &Exact{
		k:       k,
		n:       n,
		tree:    tree,
		scratch: make([]float64, len(tree)),
		leaves:  size,
		rng:     rng,
	}
}

// Draw returns a sample of exactly k unique indices.
func (e *Exact) Draw() []uint64 {
	sampled := make([]uint64, 0, e.k)
	copy(e.scratch, e.tree) // Copy tree to scratch to modify it during drawing

	for i := 0; i < e.k; i++ {
		total := e.scratch[1]
		if total <= 0 {
			break
		}

		r := e.rng.Float64() * total
		idx := 1

		for idx < e.leaves {
			left := e.scratch[2*idx]
			if r < left {
				idx = 2 * idx
			} else {
				r -= left
				idx = 2*idx + 1
			}
		}

		res := uint64(idx - e.leaves)
		sampled = append(sampled, res)

		// Remove the sampled item by setting its weight to 0 and updating the tree
		e.scratch[idx] = 0
		for idx > 1 {
			idx /= 2
			e.scratch[idx] = e.scratch[2*idx] + e.scratch[2*idx+1]
		}
	}
	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (e *Exact) Space() uint64 {
	return uint64(unsafe.Sizeof(*e)) + uint64(len(e.tree))*8 + uint64(len(e.scratch))*8
}
