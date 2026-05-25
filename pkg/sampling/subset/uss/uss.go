//
// uss.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package uss

import (
	"unsafe"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// USS implementation for Uniform Subset Sampling.
// A simplified high-performance Go port of the C implementation.
type USS struct {
	n       int
	weights []float64
	rng     urand.Source
}

// New creates a new USS sampler.
func New(weights []float64, rng urand.Source) *USS {
	if len(weights) == 0 {
		return nil
	}
	return &USS{
		n:       len(weights),
		weights: weights,
		rng:     rng,
	}
}

// Draw returns a sample from the distribution.
func (u *USS) Draw() []uint64 {
	sampled := make([]uint64, 0)
	
	for i := 0; i < u.n; i++ {
		p := u.weights[i]
		if p <= 0.0 {
			continue
		}
		if p >= 1.0 {
			sampled = append(sampled, uint64(i))
			continue
		}
		
		if u.rng.Float64() <= p {
			sampled = append(sampled, uint64(i))
		}
	}
	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (u *USS) Space() uint64 {
	return uint64(unsafe.Sizeof(*u)) + uint64(len(u.weights))*8
}
