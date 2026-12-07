//
// quantized.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package quantized

import (
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// Quantized is a high-performance, floating-point free (on draw path)
// implementation of Vose's Alias Method using fixed-point quantized weights.
//
// Grounded in: "A Linear Algorithm for Generating Random Numbers with a Given Distribution"
// (Vose, 1991), same construction as pkg/sampling/solitaire/vose, with weights quantized to
// fixed-point instead of float64.
type Quantized struct {
	n   uint64
	u   []uint32 // Quantized cutoff thresholds [0, 2^32-1]
	k   []uint32 // Alias indices
	rng urand.Source
}

// New creates a new Quantized fixed-point alias sampler.
func New(weights []uint64, rng urand.Source) *Quantized {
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

	u := make([]uint32, n)
	k := make([]uint32, n)

	sumF := float64(sum)
	// We map the total weight space to N * 2^32
	scale := (float64(n) * 4294967296.0) / sumF

	scaledWeights := make([]uint64, n)
	var scaledSum uint64
	for i, w := range weights {
		sw := math.Round(float64(w) * scale)
		scaledWeights[i] = uint64(sw)
		scaledSum += uint64(sw)
	}

	// Adjust rounding discrepancy to guarantee the sum matches exactly N * 2^32
	targetSum := uint64(n) * 4294967296
	if scaledSum != targetSum {
		diff := int64(targetSum) - int64(scaledSum)
		maxIdx := 0
		maxW := weights[0]
		for i, w := range weights {
			if w > maxW {
				maxW = w
				maxIdx = i
			}
		}
		if int64(scaledWeights[maxIdx])+diff >= 0 {
			scaledWeights[maxIdx] = uint64(int64(scaledWeights[maxIdx]) + diff)
		}
	}

	small := make([]int, 0, n)
	large := make([]int, 0, n)

	const bucketSize uint64 = 4294967296 // 2^32

	for i, w := range scaledWeights {
		if w < bucketSize {
			small = append(small, i)
		} else {
			large = append(large, i)
		}
	}

	for len(small) > 0 && len(large) > 0 {
		s := small[len(small)-1]
		small = small[:len(small)-1]

		l := large[len(large)-1]
		large = large[:len(large)-1]

		u[s] = uint32(scaledWeights[s])
		k[s] = uint32(l)

		scaledWeights[l] = (scaledWeights[l] + scaledWeights[s]) - bucketSize

		if scaledWeights[l] < bucketSize {
			small = append(small, l)
		} else {
			large = append(large, l)
		}
	}

	for len(small) > 0 {
		s := small[len(small)-1]
		small = small[:len(small)-1]
		u[s] = 4294967295 // 2^32 - 1
		k[s] = uint32(s)
	}

	for len(large) > 0 {
		l := large[len(large)-1]
		large = large[:len(large)-1]
		u[l] = 4294967295
		k[l] = uint32(l)
	}

	return &Quantized{
		n:   uint64(n),
		u:   u,
		k:   k,
		rng: rng,
	}
}

// Draw returns a sample from the discrete distribution in O(1) time using purely integer ops.
func (q *Quantized) Draw() uint64 {
	r := q.rng.Uint64()

	// High 64 bits of 128-bit product for bucket index selection:
	// idx = (r * N) >> 64
	idx, _ := bits.Mul64(r, q.n)
	// Lower 32 bits for threshold cutoff comparison
	x := uint32(r)

	if x < q.u[idx] {
		return idx
	}
	return uint64(q.k[idx])
}

// Reset clears the RNG state.
func (q *Quantized) Reset() {
	// RNG reset is handled at the source level.
}

// Space returns the memory footprint of the Quantized sampler in bytes.
func (q *Quantized) Space() uint64 {
	space := uint64(unsafe.Sizeof(*q))
	space += uint64(cap(q.u)) * 4
	space += uint64(cap(q.k)) * 4
	return space
}

// Compile check to enforce interface compliance
var _ solitaire.Sampler = (*Quantized)(nil)
