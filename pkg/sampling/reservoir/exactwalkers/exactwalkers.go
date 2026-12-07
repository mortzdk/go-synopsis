//
// exactwalkers.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package exactwalkers

import (
	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/walkers"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"unsafe"
)

// ExactWalkers implementation for sampling exactly k items without replacement
// using Walker's Alias method and rejection sampling.
type ExactWalkers struct {
	k                  int
	n                  int
	weights            []uint64
	initialTotalWeight uint64
	w                  *walkers.Walkers
	rng                urand.Source
	bv                 []uint64
}

// New creates a new ExactWalkers sampler.
func New(k int, weights []uint64, rng urand.Source) *ExactWalkers {
	if k <= 0 || len(weights) == 0 || k > len(weights) {
		return nil
	}
	w := walkers.New(weights, rng)
	if w == nil {
		return nil
	}
	// Copy weights and calculate sum
	wCopy := make([]uint64, len(weights))
	copy(wCopy, weights)

	var initialTotalWeight uint64
	for _, val := range weights {
		initialTotalWeight += val
	}

	words := (len(weights) + 63) / 64

	return &ExactWalkers{
		k:                  k,
		n:                  len(weights),
		weights:            wCopy,
		initialTotalWeight: initialTotalWeight,
		w:                  w,
		rng:                rng,
		bv:                 make([]uint64, words),
	}
}

// Draw returns a sample of exactly k unique indices.
func (e *ExactWalkers) Draw() []uint64 {
	sampled := make([]uint64, 0, e.k)
	clear(e.bv)
	bv := e.bv

	totalWeight := e.initialTotalWeight

	q := 0
	maxAttempts := 4 * e.k
	attempts := 0

	// 1. Hot Path: Fast Alias method drawing with rejection sampling
	for q < e.k && totalWeight > 0 && attempts < maxAttempts {
		attempts++

		d := e.w.Draw()
		word := d >> 6
		idx := d & 63
		pattern := uint64(1) << idx

		if (bv[word] & pattern) == 0 {
			bv[word] |= pattern
			sampled = append(sampled, d)
			q++
			totalWeight -= e.weights[d]
		}
	}

	// 2. Fallback Tier 1: Cumulative sum linear scan (runs if attempts exceeded but weight remains)
	if q < e.k && totalWeight > 0 {
		for q < e.k && totalWeight > 0 {
			val := e.rng.Float64() * float64(totalWeight)
			r := uint64(val)
			if r >= totalWeight {
				r = totalWeight - 1
			}

			var runningSum uint64
			found := false
			for i := 0; i < e.n; i++ {
				word := i >> 6
				idx := i & 63
				pattern := uint64(1) << uint(idx)
				if (bv[word] & pattern) == 0 {
					w := e.weights[i]
					if r < runningSum+w {
						bv[word] |= pattern
						sampled = append(sampled, uint64(i))
						q++
						totalWeight -= w
						found = true
						break
					}
					runningSum += w
				}
			}
			if !found {
				// Precision guard fallback
				for i := 0; i < e.n; i++ {
					word := i >> 6
					idx := i & 63
					pattern := uint64(1) << uint(idx)
					if (bv[word] & pattern) == 0 {
						bv[word] |= pattern
						sampled = append(sampled, uint64(i))
						q++
						totalWeight -= e.weights[i]
						break
					}
				}
			}
		}
	}

	// 3. Fallback Tier 2: Uniform fill (runs if we exhausted all positive weights)
	if q < e.k {
		for i := 0; i < e.n; i++ {
			word := i >> 6
			idx := i & 63
			if (bv[word] & (uint64(1) << uint(idx))) == 0 {
				if q >= e.k {
					break
				}
				sampled = append(sampled, uint64(i))
				q++
			}
		}
	}

	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (e *ExactWalkers) Space() uint64 {
	return uint64(unsafe.Sizeof(*e)) + uint64(len(e.weights))*8 + uint64(len(e.bv))*8 + e.w.Space()
}
