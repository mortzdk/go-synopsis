//
// poisson.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package poisson

import (
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/walkers"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// Poisson implementation of independent Bernoulli trials subset sampling.
// If the expected count lambda is small, it avoids scanning all elements in O(N)
// by drawing S ~ Poisson(lambda) and performing S exact draws via Walker's Alias method.
type Poisson struct {
	n            int
	weights      []float64
	weightsU     []uint64
	lambda       float64
	expNegLambda float64 // math.Exp(-lambda), precomputed for the Knuth (lambda < 30.0) branch
	sqrtLambda   float64 // math.Sqrt(lambda), precomputed for the Gaussian approximation branch
	smallLambda  bool    // lambda < 30.0, decided once at construction
	w            *walkers.Walkers
	rng          urand.Source
	bv           []uint64 // Reusable bitvector scratchpad
}

// New creates a new Poisson skipping sampler.
func New(weights []float64, rng urand.Source) *Poisson {
	n := len(weights)
	if n == 0 {
		return nil
	}

	var lambda float64
	weightsU := make([]uint64, n)
	for i, w := range weights {
		if w < 0.0 {
			w = 0.0
		}
		if w > 1.0 {
			w = 1.0
		}
		lambda += w
		weightsU[i] = uint64(w * 1e9) // Scale float to uint64 for Alias method
	}

	w := walkers.New(weightsU, rng)

	smallLambda := lambda < 30.0
	var expNegLambda float64
	if smallLambda {
		expNegLambda = math.Exp(-lambda)
	}
	sqrtLambda := math.Sqrt(lambda)

	return &Poisson{
		n:            n,
		weights:      weights,
		weightsU:     weightsU,
		lambda:       lambda,
		expNegLambda: expNegLambda,
		sqrtLambda:   sqrtLambda,
		smallLambda:  smallLambda,
		w:            w,
		rng:          rng,
	}
}

// Draw returns a sample of indices from the distribution.
func (p *Poisson) Draw() []uint64 {
	// Draw the total count S from the Poisson distribution
	sVal := p.drawPoisson(p.lambda)
	if sVal <= 0 {
		return []uint64{}
	}
	if p.w == nil || sVal >= p.n {
		// Fallback to standard linear Bernoulli trials if count is too large,
		// or if every weight underflowed to 0 when scaled to uint64 for the
		// alias method (walkers.New returns nil in that case) - this path
		// uses the original float64 weights directly, so it has no such
		// precision loss and handles arbitrarily small positive weights.
		expectedSize := int(p.lambda + 0.5)
		if expectedSize > p.n {
			expectedSize = p.n
		}
		sampled := make([]uint64, 0, expectedSize)
		for i := 0; i < p.n; i++ {
			if p.rng.Float64() < p.weights[i] {
				sampled = append(sampled, uint64(i))
			}
		}
		return sampled
	}

	// Sample exactly sVal unique elements without replacement
	sampled := make([]uint64, 0, sVal)
	words := (p.n + 63) / 64
	if len(p.bv) < words {
		p.bv = make([]uint64, words)
	} else {
		clear(p.bv)
	}
	bv := p.bv

	q := 0
	// To prevent infinite loops in degenerate distributions, add a safeguard
	attempts := 0
	maxAttempts := sVal * 10

	for q < sVal && attempts < maxAttempts {
		attempts++
		d := p.w.Draw()
		word := d / 64
		idx := d % 64
		pattern := uint64(1) << idx

		if (bv[word] & pattern) == 0 {
			bv[word] |= pattern
			sampled = append(sampled, d)
			q++
		}
	}

	return sampled
}

func (p *Poisson) drawPoisson(lambda float64) int {
	if p.smallLambda {
		// Knuth's method for small lambda
		L := p.expNegLambda
		k := 0
		prod := 1.0
		for prod > L {
			k++
			prod *= p.rng.Float64()
		}
		return k - 1
	}

	// Gaussian approximation for large lambda using Box-Muller
	u1 := p.rng.Float64()
	u2 := p.rng.Float64()
	for u1 == 0.0 {
		u1 = p.rng.Float64()
	}

	z := math.Sqrt(-2.0*math.Log(u1)) * math.Cos(2.0*math.Pi*u2)
	val := lambda + p.sqrtLambda*z
	res := int(math.Round(val))
	if res < 0 {
		return 0
	}
	return res
}

// Space returns the memory usage in bytes of the data structure.
func (p *Poisson) Space() uint64 {
	total := uint64(unsafe.Sizeof(*p)) + uint64(len(p.weights))*8 + uint64(len(p.weightsU))*8 + uint64(cap(p.bv))*8
	if p.w != nil {
		total += p.w.Space()
	}
	return total
}
