//
// poisson.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package poisson

import (
	"math"
	"sync"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/walkers"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// certaintyThreshold marks weights close enough to 1 that they are treated
// as certainty items (always included) rather than passed through the odds
// transform below, where w/(1-w) would otherwise blow up and risk
// overflowing the uint64 scaling.
const certaintyThreshold = 1.0 - 1e-9

// Poisson implementation of independent Bernoulli trials subset sampling.
// If the expected count lambda is small, it avoids scanning all elements in O(N)
// by drawing S ~ Poisson(lambda) and performing S exact draws via Walker's Alias method.
//
// Conditioning the independent-Bernoulli joint distribution on a fixed total
// count S=s gives, for any two equal-size inclusion sets A, A':
//
//	P(A | S=s) / P(A' | S=s) = prod_{i in A} w_i/(1-w_i)  /  prod_{i in A'} w_i/(1-w_i)
//
// i.e. the conditional distribution over same-size subsets is exactly
// proportional to each item's odds w_i/(1-w_i), not to its raw weight w_i.
// Items with w_i == 1 are certainties (odds diverge) and are always
// included rather than drawn.
// Concurrency: Draw may now be called concurrently with itself on one
// instance as far as this structure's own state is concerned - it no longer
// reuses an unsynchronized scratch field (see bvPool below). That alone does
// not make concurrent Draw calls safe overall, though: Draw also calls
// p.w.Draw() and p.rng, and rng is the urand.Source supplied to New, which
// is itself not safe for concurrent use (see pkg/urand.Source's doc
// comment). Give each goroutine its own Poisson (constructed with its own
// urand.Source) rather than share one instance across goroutines, unless the
// Source passed to New is externally synchronized.
type Poisson struct {
	n            int
	weights      []float64
	weightsU     []uint64 // odds-based weights for non-certain items (0 for certain/zero-weight items)
	certain      []uint64 // indices with weight >= certaintyThreshold: always included
	nonCertainN  int      // number of items eligible for the alias draw (n - len(certain))
	lambda       float64  // expected total sample size, sum of all weights
	randLambda   float64  // expected sample size among non-certain items only
	expNegLambda float64  // math.Exp(-randLambda), precomputed for the Knuth (randLambda < 30.0) branch
	sqrtLambda   float64  // math.Sqrt(randLambda), precomputed for the Gaussian approximation branch
	smallLambda  bool     // randLambda < 30.0, decided once at construction
	w            *walkers.Walkers
	rng          urand.Source
	bvPool       sync.Pool // Pools []uint64 uniqueness-bitvector scratch for Draw(), cleared on every use, so no drain-to-empty invariant is needed
}

// New creates a new Poisson skipping sampler.
func New(weights []float64, rng urand.Source) *Poisson {
	n := len(weights)
	if n == 0 {
		return nil
	}

	var lambda, randLambda float64
	weightsU := make([]uint64, n)
	certain := make([]uint64, 0)
	for i, w := range weights {
		if w < 0.0 {
			w = 0.0
		}
		if w > 1.0 {
			w = 1.0
		}
		lambda += w

		if w >= certaintyThreshold {
			certain = append(certain, uint64(i))
			continue
		}

		randLambda += w
		odds := w / (1.0 - w)
		weightsU[i] = uint64(odds * 1e9) // Scale odds to uint64 for Alias method
	}

	w := walkers.New(weightsU, rng)

	smallLambda := randLambda < 30.0
	var expNegLambda float64
	if smallLambda {
		expNegLambda = math.Exp(-randLambda)
	}
	sqrtLambda := math.Sqrt(randLambda)

	p := &Poisson{
		n:            n,
		weights:      weights,
		weightsU:     weightsU,
		certain:      certain,
		nonCertainN:  n - len(certain),
		lambda:       lambda,
		randLambda:   randLambda,
		expNegLambda: expNegLambda,
		sqrtLambda:   sqrtLambda,
		smallLambda:  smallLambda,
		w:            w,
		rng:          rng,
	}

	words := (n + 63) / 64
	p.bvPool.New = func() any {
		bv := make([]uint64, words)
		return &bv
	}

	return p
}

// Draw returns a sample of indices from the distribution.
func (p *Poisson) Draw() []uint64 {
	// Draw the random count S among non-certain items from the Poisson
	// distribution; certainty items (weight >= certaintyThreshold) are
	// always included below, outside this random draw.
	sVal := p.drawPoisson(p.randLambda)
	if sVal < 0 {
		sVal = 0
	}

	if p.w == nil || sVal >= p.nonCertainN {
		// Fallback to standard linear Bernoulli trials if count is too large,
		// or if every non-certain weight underflowed to 0 when scaled to
		// uint64 for the alias method (walkers.New returns nil in that
		// case) - this path uses the original float64 weights directly, so
		// it has no such precision loss, handles arbitrarily small positive
		// weights, and already includes certainty items correctly since
		// rng.Float64() < 1.0 is always true.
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

	// Sample exactly sVal unique non-certain elements without replacement
	sampled := make([]uint64, 0, sVal+len(p.certain))
	bvPtr := p.bvPool.Get().(*[]uint64)
	defer p.bvPool.Put(bvPtr)
	bv := *bvPtr
	clear(bv)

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

	sampled = append(sampled, p.certain...)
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
//
// bvPool holds pooled, GC-reclaimable scratch state shared across concurrent
// Draw() calls via sync.Pool rather than a field with a fixed, always-resident
// size, so there is nothing deterministic to add here for it.
func (p *Poisson) Space() uint64 {
	total := uint64(unsafe.Sizeof(*p)) + uint64(len(p.weights))*8 + uint64(len(p.weightsU))*8 + uint64(cap(p.certain))*8
	if p.w != nil {
		total += p.w.Space()
	}
	return total
}
