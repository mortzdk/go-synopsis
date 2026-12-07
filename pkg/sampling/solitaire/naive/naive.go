//
// naive.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package naive

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math/bits"
	"unsafe"
)

// Naive implementation of a simple linear scan sampling method.
type Naive struct {
	n     int
	probs []uint64
	rng   urand.Source
}

// New creates a new Naive sampler.
func New(weights []uint64, rng urand.Source) *Naive {
	n := len(weights)
	if n == 0 {
		return nil
	}

	var sum uint64
	for _, w := range weights {
		sum += w
	}
	if sum == 0 {
		return nil
	}

	probs := make([]uint64, n)
	var currentSum uint64
	for i, w := range weights {
		currentSum += w
		if i == n-1 {
			probs[i] = ^uint64(0)
		} else {
			// Exact fixed-point rescale of currentSum/sum into [0, 2^64): a
			// float64-based (currentSum/sum)*2^64 can round to exactly 2^64
			// whenever the fraction rounds up to 1.0 before the final index
			// (e.g. one dominant weight followed by many tiny ones), which
			// silently corrupts the CDF via an out-of-range float->uint64
			// conversion. hi < sum always holds here since currentSum < sum,
			// satisfying bits.Div64's precondition.
			hi, lo := bits.Mul64(currentSum, ^uint64(0))
			probs[i], _ = bits.Div64(hi, lo, sum)
		}
	}

	return &Naive{
		n:     n,
		probs: probs,
		rng:   rng,
	}
}

// Draw returns a sample from the distribution.
func (n *Naive) Draw() uint64 {
	rU := n.rng.Uint64()
	for i := 0; i < n.n; i++ {
		if rU <= n.probs[i] {
			return uint64(i)
		}
	}
	return uint64(n.n - 1)
}

// Space returns the memory usage in bytes of the data structure.
func (n *Naive) Space() uint64 {
	return uint64(unsafe.Sizeof(*n)) + uint64(cap(n.probs))*8
}
