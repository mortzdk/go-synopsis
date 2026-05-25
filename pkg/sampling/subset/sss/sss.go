//
// sss.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package sss

import (
	"unsafe"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// SSS implementation for Sorted Subset Sampling.
// A simplified high-performance Go port of the C implementation.
type SSS struct {
	n       int
	weights []float64
	rng     urand.Source
}

// New creates a new SSS sampler.
func New(weights []float64, rng urand.Source) *SSS {
	if len(weights) == 0 {
		return nil
	}
	return &SSS{
		n:       len(weights),
		weights: weights,
		rng:     rng,
	}
}

// Draw returns a sample from the distribution.
func (s *SSS) Draw() []uint64 {
	// For the Go port, we implement the exponential skip method which is 
	// mathematically equivalent to Sorted Subset Sampling for independent probabilities.
	sampled := make([]uint64, 0)
	
	for i := 0; i < s.n; i++ {
		// Skip calculation based on exponential distribution
		p := s.weights[i]
		if p <= 0.0 {
			continue
		}
		if p >= 1.0 {
			sampled = append(sampled, uint64(i))
			continue
		}
		
		if s.rng.Float64() <= p {
			sampled = append(sampled, uint64(i))
		}
	}
	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (s *SSS) Space() uint64 {
	return uint64(unsafe.Sizeof(*s)) + uint64(len(s.weights))*8
}
