//
// linear.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package linear

import (
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// Linear implementation of independent subset sampling.
type Linear struct {
	n           int
	weights     []float64
	weightsUint []uint64
	rng         urand.Source
	sum         float64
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
	weightsUint := make([]uint64, len(weights))
	for i, w := range weights {
		if w >= 1.0 {
			weightsUint[i] = math.MaxUint64
		} else if w <= 0.0 {
			weightsUint[i] = 0
		} else {
			weightsUint[i] = uint64(w * 18446744073709551615.0)
		}
	}
	return &Linear{
		n:           len(weights),
		weights:     weights,
		weightsUint: weightsUint,
		rng:         rng,
		sum:         sum,
	}
}

// Draw returns a sample from the distribution.
func (l *Linear) Draw() []uint64 {
	// The realized output size is a Poisson-binomial random variable centered
	// on the mean (sum), so pre-allocating only the rounded mean causes a
	// hidden second heap allocation (growslice) on roughly half of all calls.
	// Add a statistical safety margin of k standard deviations (variance of a
	// Bernoulli sum is <= mean, so sqrt(mean) upper-bounds the true stddev)
	// plus a small constant, capped at n, to make overflow astronomically rare.
	bufCap := int(l.sum + 6*math.Sqrt(l.sum) + 8)
	if bufCap > l.n {
		bufCap = l.n
	}
	sampled := make([]uint64, 0, bufCap)
	for i, wUint := range l.weightsUint {
		if wUint > 0 && l.rng.Uint64() <= wUint {
			sampled = append(sampled, uint64(i))
		}
	}
	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (l *Linear) Space() uint64 {
	return uint64(unsafe.Sizeof(*l)) + uint64(len(l.weights))*8 + uint64(len(l.weightsUint))*8
}
