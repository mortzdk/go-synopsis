//
// additive.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package additive

import (
	"math"
	"math/bits"

	"github.com/mortzdk/go-synopsis/pkg/urand"

	"unsafe"
)

// Additive implementation of the additive epsilon approximation method for sampling.
//
// Grounded in: "Generating Discrete Random Variables in a Computer" (Marsaglia, 1963), the
// basic "condensed table-lookup" method: a flat table of size ceil(1/epsilon), each entry
// assigned proportionally to its item's weight.
type Additive struct {
	n   int
	a   []uint64
	rng urand.Source
}

// New creates a new Additive sampler with the given epsilon.
func New(weights []uint64, epsilon float64, rng urand.Source) *Additive {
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

	sumF := float64(sum)

	totalA := int(math.Ceil(1.0 / epsilon))
	a := make([]uint64, totalA)

	// Fill table such that element i appears (w_i/sum)*totalA times.
	// We use a cumulative approach to avoid gaps.
	var currTotal float64
	currIdx := 0
	for i, w := range weights {
		prob := float64(w) / sumF
		currTotal += prob * float64(totalA)
		targetCount := int(math.Round(currTotal))
		for currIdx < targetCount && currIdx < totalA {
			a[currIdx] = uint64(i)
			currIdx++
		}
	}

	// Ensure full table
	for currIdx < totalA {
		a[currIdx] = uint64(n - 1)
		currIdx++
	}

	return &Additive{
		n:   n,
		a:   a,
		rng: rng,
	}
}

// Draw returns a sample from the distribution.
func (ad *Additive) Draw() uint64 {
	n := len(ad.a)
	if n == 0 {
		return 0
	}
	hi, _ := bits.Mul64(ad.rng.Uint64(), uint64(n))
	return ad.a[hi]
}

// Space returns the memory usage in bytes of the data structure.
func (ad *Additive) Space() uint64 {
	return uint64(unsafe.Sizeof(*ad)) + uint64(cap(ad.a))*8 // Approximate
}
