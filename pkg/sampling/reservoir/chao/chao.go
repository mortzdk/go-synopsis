//
// chao.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package chao

import (
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// Chao implementation of streaming weighted subset sampling of exactly k items
// with Inclusion Probability Proportional to Size (IPPS) guarantees (Chao 1982).
// Grounded in the paper's Lemma 1 one-step transition for the "feasible"
// case (no item's target inclusion probability has reached 1): a new item
// is accepted with probability k*w/S (S = running weight sum, including the
// new item), and on acceptance a uniformly random reservoir slot is
// replaced - see pkg/sampling/reservoir/achao for a sibling implementation
// that once omitted the k factor.
type Chao struct {
	k       int
	weights []float64
	rng     urand.Source
}

// New creates a new Chao sampler.
func New(k int, weights []float64, rng urand.Source) *Chao {
	n := len(weights)
	if k <= 0 || n == 0 || k > n {
		return nil
	}
	return &Chao{
		k:       k,
		weights: weights,
		rng:     rng,
	}
}

// Draw returns a sample of exactly k unique indices.
func (c *Chao) Draw() []uint64 {
	n := len(c.weights)
	res := make([]uint64, c.k)

	// Initialize the reservoir with the first k elements
	for i := 0; i < c.k; i++ {
		res[i] = uint64(i)
	}

	var sum float64
	for i := 0; i < c.k; i++ {
		sum += c.weights[i]
	}

	// Dynamic streaming update
	for i := c.k; i < n; i++ {
		w := c.weights[i]
		sum += w
		if sum <= 0.0 {
			continue
		}

		// Probability of element i entering the reservoir
		p := (float64(c.k) * w) / sum
		if p > 1.0 {
			p = 1.0
		}

		if c.rng.Float64() < p {
			// Replace a uniformly selected element in the reservoir
			replaceIdx := int(c.rng.Uint64() % uint64(c.k))
			res[replaceIdx] = uint64(i)
		}
	}

	// Shuffle the final selection to ensure uniformity in return order
	for i := c.k - 1; i > 0; i-- {
		hi, _ := bits.Mul64(c.rng.Uint64(), uint64(i+1))
		j := int(hi)
		res[i], res[j] = res[j], res[i]
	}

	return res
}

// Space returns the memory usage in bytes of the data structure.
func (c *Chao) Space() uint64 {
	return uint64(unsafe.Sizeof(*c)) + uint64(len(c.weights))*8
}
