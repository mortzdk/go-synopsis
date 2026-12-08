//
// sss.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package sss

import (
	"math"
	"math/bits"
	"sort"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/sampling/subset"
	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/linear"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

var powLookup = []uint64{
	1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024, 2048, 4096, 8192, 16384,
	32768, 65536, 131072, 262144, 524288, 1048576, 2097152, 4194304, 8388608,
	16777216, 33554432, 67108864, 134217728, 268435456, 536870912, 1073741824,
	2147483648, 4294967296, 8589934592, 17179869184, 34359738368, 68719476736,
	137438953472, 274877906944, 549755813888, 1099511627776, 2199023255552,
	4398046511104, 8796093022208, 17592186044416, 35184372088832, 70368744177664,
	140737488355328, 281474976710656, 562949953421312, 1125899906842624,
	2251799813685248, 4503599627370496, 9007199254740992, 18014398509481984,
	36028797018963968, 72057594037927936, 144115188075855872, 288230376151711744,
	576460752303423488, 1152921504606846976, 2305843009213693952,
	4611686018427387904,
}

// SSS implements Sorted Subset Sampling.
//
// Grounded in: "Efficient Sampling Methods for Discrete Distributions" (Bringmann &
// Panagiotou, Algorithmica 2017 / ICALP 2012), whose SortedSubsetSampling problem this
// implements: items with sorted inclusion probabilities p_i are bucketed by power-of-two
// magnitude for efficient independent sampling.
type SSS struct {
	n             int
	ratios        []float64 // Sorted weights divided by P[inner]
	ratiosU       []uint64  // Fixed-point (scaled by 2^64) encoding of ratios for Uint64-based thinning
	reverseMap    []int     // Maps sorted index back to original index
	rng           urand.Source
	Q             []float64
	P             []float64
	denoms        []float64 // math.Log(1.0 - P[i])
	bucketSampler subset.Sampler
	sum           float64
}

type pair struct {
	w   float64
	idx int
}

// New creates a new SSS sampler.
func New(weights []float64, rng urand.Source) *SSS {
	n := len(weights)
	if n == 0 {
		return nil
	}

	// Sort input weights in descending order to fulfill SSS invariant
	pairs := make([]pair, n)
	for i, w := range weights {
		pairs[i] = pair{w: w, idx: i}
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].w > pairs[j].w
	})

	sortedWeights := make([]float64, n)
	reverseMap := make([]int, n)
	for i, p := range pairs {
		sortedWeights[i] = p.w
		reverseMap[i] = p.idx
	}

	L := bits.Len(uint(n))
	Q := make([]float64, L)
	P := make([]float64, L)

	for i := 0; i < L; i++ {
		j := powLookup[i]
		po2 := powLookup[i+1]
		idx := int(j - 1)

		bucketSize := int(po2 - j)
		if bucketSize+idx > n {
			bucketSize = n - idx
		}

		if idx < n {
			Q[i] = 1.0 - math.Pow(1.0-sortedWeights[idx], float64(bucketSize))
			P[i] = sortedWeights[idx]
		}
	}

	denoms := make([]float64, L)
	for i := 0; i < L; i++ {
		if P[i] < 1.0 {
			denoms[i] = math.Log(1.0 - P[i])
		}
	}

	ratios := make([]float64, n)
	for val := 0; val < n; val++ {
		inner := bits.Len(uint(val+1)) - 1
		if inner < 0 {
			inner = 0
		}
		if P[inner] > 0 {
			ratios[val] = sortedWeights[val] / P[inner]
		} else {
			ratios[val] = 0
		}
	}

	sum := 0.0
	for _, w := range weights {
		sum += w
	}

	// Precompute the acceptance-ratio thinning test as a fixed-point uint64
	// comparison (scaled by 2^64), mirroring the established pattern in
	// linear.weightsUint and walkers.cutoff, to avoid a Float64 comparison
	// on this hot path.
	ratiosU := make([]uint64, n)
	for i, r := range ratios {
		if r >= 1.0 {
			// Clamp explicitly: a naive cast of a ratio that rounds to exactly
			// 1.0 can produce the wrong boundary value.
			ratiosU[i] = math.MaxUint64
		} else if r <= 0.0 {
			ratiosU[i] = 0
		} else {
			ratiosU[i] = uint64(r * 18446744073709551615.0)
		}
	}

	return &SSS{
		n:             n,
		ratios:        ratios,
		ratiosU:       ratiosU,
		reverseMap:    reverseMap,
		rng:           rng,
		Q:             Q,
		P:             P,
		denoms:        denoms,
		bucketSampler: linear.New(Q, rng),
		sum:           sum,
	}
}

// Draw returns a sample from the distribution.
func (s *SSS) Draw() []uint64 {
	A := s.bucketSampler.Draw()
	expectedSize := int(s.sum + 0.5)
	if expectedSize < len(A) {
		expectedSize = len(A)
	}
	if expectedSize > s.n {
		expectedSize = s.n
	}
	sampled := make([]uint64, 0, expectedSize)

	for _, idx := range A {
		po2 := powLookup[idx]
		nextPower := powLookup[idx+1] - 1
		if nextPower > uint64(s.n) {
			nextPower = uint64(s.n)
		}

		p2k := s.P[idx]
		j := po2 - 1
		first := true

		denom := s.denoms[idx]
		for {
			v := 0.0
			if p2k < 1.0 {
				randVal := s.rng.Float64()
				if first {
					first = false
					randVal = 1.0 - randVal*s.Q[idx]
				}

				num := math.Log(randVal)
				if math.IsNaN(num) || math.IsInf(num, 0) {
					num = 0.0
				}

				if denom != 0 {
					v = math.Floor(num / denom)
				}
				j += uint64(v)
			}

			if j >= nextPower {
				break
			}

			sampled = append(sampled, j)
			j++
		}
	}

	i := 0
	for j := 0; j < len(sampled); j++ {
		val := sampled[j]
		if s.rng.Uint64() <= s.ratiosU[val] {
			sampled[i] = uint64(s.reverseMap[val])
			i++
		}
	}
	return sampled[:i]
}

// Space returns the memory usage in bytes of the data structure.
func (s *SSS) Space() uint64 {
	samplerSpace := uint64(0)
	if s.bucketSampler != nil {
		samplerSpace = s.bucketSampler.Space()
	}
	return uint64(unsafe.Sizeof(*s)) +
		uint64(len(s.ratios))*8 +
		uint64(len(s.ratiosU))*8 +
		uint64(len(s.reverseMap))*8 +
		uint64(len(s.Q))*8 +
		uint64(len(s.P))*8 +
		uint64(len(s.denoms))*8 +
		samplerSpace
}
