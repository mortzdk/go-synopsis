//
// binary.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package binary

import (
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// Binary implementation for independent subset sampling using a binary tree.
type Binary struct {
	n      int
	tree   []float64
	leaves int
	rng    urand.Source
}

// New creates a new Binary sampler.
func New(weights []float64, rng urand.Source) *Binary {
	n := len(weights)
	if n == 0 {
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

	return &Binary{
		n:      n,
		tree:   tree,
		leaves: size,
		rng:    rng,
	}
}

// Draw returns a sample of indices from the distribution.
func (b *Binary) Draw() []uint64 {
	// The realized output size is a Poisson-binomial random variable centered
	// on the mean (tree[1]), so pre-allocating only the rounded mean causes a
	// hidden second heap allocation (growslice) on roughly half of all calls.
	// Add a statistical safety margin of k standard deviations (variance of a
	// Bernoulli sum is <= mean, so sqrt(mean) upper-bounds the true stddev)
	// plus a small constant, capped at n, to make overflow astronomically rare.
	mean := b.tree[1]
	bufCap := int(mean + 6*math.Sqrt(mean) + 8)
	if bufCap > b.n {
		bufCap = b.n
	}
	sampled := make([]uint64, 0, bufCap)
	b.recursiveSample(1, 1.0, &sampled)
	return sampled
}

func (b *Binary) recursiveSample(idx int, parentProb float64, sampled *[]uint64) {
	if idx >= b.leaves {
		index := idx - b.leaves
		if index < b.n {
			prob := b.tree[idx]
			if prob == 0.0 {
				return
			}
			if prob == 1.0 || b.rng.Float64() < prob/parentProb {
				*sampled = append(*sampled, uint64(index))
			}
		}
		return
	}

	prob := b.tree[idx]
	if prob == 0.0 {
		return
	}
	if prob > 1.0 {
		prob = 1.0
	}

	if b.rng.Float64() < prob/parentProb {
		b.recursiveSample(2*idx, prob, sampled)
		b.recursiveSample(2*idx+1, prob, sampled)
	}
}

// Space returns the memory usage in bytes of the data structure.
func (b *Binary) Space() uint64 {
	return uint64(unsafe.Sizeof(*b)) + uint64(len(b.tree))*8
}
