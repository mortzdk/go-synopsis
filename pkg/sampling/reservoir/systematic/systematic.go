//
// systematic.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package systematic

import (
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type activeUnit struct {
	index  uint64
	weight float64
}

// Systematic Stratified subset sampler of exactly k items without replacement
// with certainty unit extraction to prevent duplicates.
type Systematic struct {
	k       int
	weights []float64
	rng     urand.Source
}

// New creates a new Systematic subset sampler.
func New(k int, weights []float64, rng urand.Source) *Systematic {
	n := len(weights)
	if k <= 0 || n == 0 || k > n {
		return nil
	}
	return &Systematic{
		k:       k,
		weights: weights,
		rng:     rng,
	}
}

// Draw returns a sample of exactly k unique indices.
func (s *Systematic) Draw() []uint64 {
	sampled := make([]uint64, 0, s.k)

	// Build active list of items to work on
	n := len(s.weights)
	active := make([]activeUnit, n)
	var sum float64
	for i, w := range s.weights {
		active[i] = activeUnit{index: uint64(i), weight: w}
		sum += w
	}

	kRemaining := s.k

	// Certainty units extraction loop
	for kRemaining > 0 && len(active) > 0 && sum > 0.0 {
		threshold := sum / float64(kRemaining)
		// Pre-size with capacity len(active): worst case either slice holds
		// everything, so this avoids repeated grow-reallocation via append.
		certaintyUnits := make([]activeUnit, 0, len(active))
		nextActive := make([]activeUnit, 0, len(active))

		for _, u := range active {
			if u.weight >= threshold {
				certaintyUnits = append(certaintyUnits, u)
			} else {
				nextActive = append(nextActive, u)
			}
		}

		if len(certaintyUnits) == 0 {
			// No certainty units found, proceed with systematic selection on active units
			step := sum / float64(kRemaining)
			r := s.rng.Float64() * step

			var accum float64
			target := r
			for _, u := range active {
				accum += u.weight
				for target <= accum && kRemaining > 0 {
					sampled = append(sampled, u.index)
					target += step
					kRemaining--
				}
			}
			break
		}

		// Certainty units are selected automatically
		for _, u := range certaintyUnits {
			sampled = append(sampled, u.index)
			sum -= u.weight
			kRemaining--
		}

		active = nextActive
	}

	if kRemaining > 0 && len(active) > 0 && sum <= 0.0 {
		// If all weights are 0, just take the first kRemaining elements to satisfy the k limit
		for i := 0; i < kRemaining && i < len(active); i++ {
			sampled = append(sampled, active[i].index)
		}
	}

	// Shuffle the final selection to ensure uniformity in return order
	for i := len(sampled) - 1; i > 0; i-- {
		hi, _ := bits.Mul64(s.rng.Uint64(), uint64(i+1))
		j := int(hi)
		sampled[i], sampled[j] = sampled[j], sampled[i]
	}

	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (s *Systematic) Space() uint64 {
	return uint64(unsafe.Sizeof(*s)) + uint64(len(s.weights))*8
}
