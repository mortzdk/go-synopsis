//
// linear.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package linear

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"unsafe"
)

// Linear implementation of independent subset sampling.
type Linear struct {
	n       int
	weights []float64
	rng     urand.Source
	sum     float64
}

// New creates a new Linear sampler.
func New(weights []float64, rng urand.Source) *Linear {
	if len(weights) == 0 {
		return nil
	}
	sum := 0.0
	for _, w := range weights {
		sum += w
	}
	return &Linear{
		n:       len(weights),
		weights: weights,
		rng:     rng,
		sum:     sum,
	}
}

// Draw returns a sample from the distribution.
func (l *Linear) Draw() []uint64 {
	expectedSize := int(l.sum + 0.5)
	sampled := make([]uint64, 0, expectedSize)
	for i := 0; i < l.n; i++ {
		if l.rng.Float64() <= l.weights[i] {
			sampled = append(sampled, uint64(i))
		}
	}
	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (l *Linear) Space() uint64 {
	return uint64(unsafe.Sizeof(*l)) + uint64(len(l.weights))*8
}
