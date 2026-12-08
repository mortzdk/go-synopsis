//
// binary.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package binary

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math/bits"
	"unsafe"
)

// Binary implementation of a balanced binary tree search method for sampling.
type Binary struct {
	n    int
	tree []uint64
	rng  urand.Source
}

// New creates a new Binary sampler.
func New(weights []uint64, rng urand.Source) *Binary {
	n := len(weights)
	if n == 0 {
		return nil
	}

	size := 1
	if n > 1 {
		size = 1 << bits.Len64(uint64(n-1))
	}

	tree := make([]uint64, 2*size)
	var sum uint64
	for i := 0; i < n; i++ {
		tree[size+i] = weights[i]
		sum += weights[i]
	}
	if sum == 0 {
		return nil
	}

	for i := size - 1; i > 0; i-- {
		tree[i] = tree[2*i] + tree[2*i+1]
	}

	return &Binary{
		n:    n,
		tree: tree,
		rng:  rng,
	}
}

// Draw returns a sample from the distribution.
func (b *Binary) Draw() uint64 {
	total := b.tree[1]
	if total == 0 {
		return 0
	}
	r, _ := bits.Mul64(b.rng.Uint64(), total)
	idx := 1
	size := len(b.tree) / 2

	for idx < size {
		left := b.tree[2*idx]
		// Branchless select: bits.Sub64 yields an exact unsigned borrow flag
		// (borrow==1 iff r < left) with no overflow risk, which borrow-1
		// turns into a full-width mask: all-ones when r >= left (go right
		// and subtract left), all-zeros when r < left (go left, no
		// subtract). This replaces the data-dependent branch, which
		// mispredicts roughly 50% of the time at each tree level, with
		// pure arithmetic.
		_, borrow := bits.Sub64(r, left, 0)
		notMask := borrow - 1
		r -= left & notMask
		idx = 2*idx + int(notMask&1)
	}

	res := uint64(idx - size)
	if res >= uint64(b.n) {
		return uint64(b.n - 1)
	}
	return res
}

// Space returns the memory usage in bytes of the data structure.
func (b *Binary) Space() uint64 {
	return uint64(unsafe.Sizeof(*b)) + uint64(cap(b.tree))*8
}
