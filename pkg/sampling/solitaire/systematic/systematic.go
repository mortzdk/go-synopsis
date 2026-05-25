//
// systematic.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package systematic

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// Systematic implementation of the systematic sampling method from Bringmann and Larsen (2013).
type Systematic struct {
	n       int
	weights []uint64
	a       []uint64
	sum     float64
	totalA  int
	rng     urand.Source
}

// New creates a new Systematic sampler.
func New(weights []uint64, rng urand.Source) *Systematic {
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

	nOverSum := float64(n) / float64(sum)

	// Calculate size of array A
	totalA := 0
	for _, w := range weights {
		totalA += int(float64(w)*nOverSum) + 1
	}

	a := make([]uint64, totalA)
	offset := 0
	for i, w := range weights {
		amount := int(float64(w)*nOverSum) + 1
		for j := 0; j < amount; j++ {
			a[offset+j] = uint64(i)
		}
		offset += amount
	}

	return &Systematic{
		n:       n,
		weights: weights,
		a:       a,
		sum:     float64(sum),
		totalA:  totalA,
		rng:     rng,
	}
}

// Draw returns a sample from the distribution.
func (s *Systematic) Draw() uint64 {
	nOverSum := float64(s.n) / s.sum
	totalAF := float64(s.totalA)
	for {
		rU1 := s.rng.Float64() * totalAF
		k := int(rU1)
		res := s.a[k]

		if k == 0 || s.a[k-1] != res {
			// First occurrence of this value in A
			val := float64(s.weights[res]) * nOverSum
			frac := val - float64(int(val))
			if rU1 < float64(k)+1.0-frac {
				continue
			}
		}

		return res
	}
}

// Space returns the memory usage in bytes of the data structure.
func (s *Systematic) Space() uint64 {
	return uint64(cap(s.a)) * 8
}
