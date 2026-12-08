//
// uss.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package uss

import (
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/sss"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

var powLookup = []float64{
	1.00000000000000000000e+00, 5.00000000000000000000e-01,
	2.50000000000000000000e-01, 1.25000000000000000000e-01,
	6.25000000000000000000e-02, 3.12500000000000000000e-02,
	1.56250000000000000000e-02, 7.81250000000000000000e-03,
	3.90625000000000000000e-03, 1.95312500000000000000e-03,
	9.76562500000000000000e-04, 4.88281250000000000000e-04,
	2.44140625000000000000e-04, 1.22070312500000000000e-04,
	6.10351562500000000005e-05, 3.05175781250000000003e-05,
	1.52587890625000000001e-05, 7.62939453125000000007e-06,
	3.81469726562500000003e-06, 1.90734863281250000002e-06,
	9.53674316406250000009e-07, 4.76837158203125000004e-07,
	2.38418579101562500002e-07, 1.19209289550781250001e-07,
	5.96046447753906250005e-08, 2.98023223876953125003e-08,
	1.49011611938476562501e-08, 7.45058059692382812507e-09,
	3.72529029846191406253e-09, 1.86264514923095703127e-09,
	9.31322574615478515633e-10, 4.65661287307739257816e-10,
	2.32830643653869628908e-10, 1.16415321826934814454e-10,
	5.82076609134674072270e-11, 2.91038304567337036135e-11,
	1.45519152283668518067e-11, 7.27595761418342590337e-12,
	3.63797880709171295168e-12, 1.81898940354585647584e-12,
	9.09494701772928237921e-13, 4.54747350886464118960e-13,
	2.27373675443232059480e-13, 1.13686837721616029740e-13,
	5.68434188608080148700e-14, 2.84217094304040074350e-14,
	1.42108547152020037175e-14, 7.10542735760100185875e-15,
	3.55271367880050092938e-15, 1.77635683940025046469e-15,
	8.88178419700125232345e-16, 4.44089209850062616172e-16,
	2.22044604925031308086e-16, 1.11022302462515654043e-16,
	5.55111512312578270215e-17, 2.77555756156289135108e-17,
	1.38777878078144567554e-17, 6.93889390390722837770e-18,
	3.46944695195361418885e-18, 1.73472347597680709442e-18,
	8.67361737988403547210e-19, 4.33680868994201773605e-19,
	2.16840434497100886803e-19, 1.08420217248550443401e-19,
}


// USS implements Unsorted Subset Sampling.
//
// Grounded in: "Efficient Sampling Methods for Discrete Distributions" (Bringmann &
// Panagiotou, Algorithmica 2017 / ICALP 2012), whose UnsortedSubsetSampling problem this
// implements: inclusion probabilities p_i are given in arbitrary (not necessarily sorted)
// order; reduces to SortedSubsetSampling via an approximate bucket sort by power-of-two
// magnitude.
type USS struct {
	n          int
	ratios     []float64
	ratiosU    []uint64 // Fixed-point (scaled by 2^64) encoding of ratios for Uint64-based thinning
	rng        urand.Source
	index      []int
	sssSampler *sss.SSS
}

func bucketIndex(pi float64, L int) int {
	bitsVal := math.Float64bits(pi)
	exp := int((bitsVal >> 52) & 0x7FF)
	exp -= 1022

	if exp == 1 {
		exp = 0
	}

	exp = -exp

	if exp > L {
		exp = L
	}

	return exp
}

// New creates a new USS sampler.
func New(weights []float64, rng urand.Source) *USS {
	n := len(weights)
	if n == 0 {
		return nil
	}

	L := bits.Len(uint(n - 1))
	if L > 63 {
		L = 63
	}

	Bcnt := make([]int, L+1)
	for i := 0; i < n; i++ {
		idx := bucketIndex(weights[i], L)
		Bcnt[idx]++
	}

	prefixSum := make([]int, L+1)
	prefixSum[0] = 0
	for i := 1; i <= L; i++ {
		prefixSum[i] = prefixSum[i-1] + Bcnt[i-1]
	}

	// Reset Bcnt to use as offset tracker
	for i := range Bcnt {
		Bcnt[i] = 0
	}

	index := make([]int, n)
	pHat := make([]float64, n)

	for i := 0; i < n; i++ {
		idx := bucketIndex(weights[i], L)
		offset := prefixSum[idx] + Bcnt[idx]

		pHat[offset] = powLookup[idx]
		index[offset] = i
		Bcnt[idx]++
	}

	ratios := make([]float64, n)
	for i := 0; i < n; i++ {
		if pHat[i] > 0 {
			ratios[i] = weights[index[i]] / pHat[i]
		}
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

	sssRep := sss.New(pHat, rng)

	return &USS{
		n:          n,
		ratios:     ratios,
		ratiosU:    ratiosU,
		rng:        rng,
		index:      index,
		sssSampler: sssRep,
	}
}

// Draw returns a sample from the distribution.
func (u *USS) Draw() []uint64 {
	pHatSampled := u.sssSampler.Draw()
	sampled := make([]uint64, 0, len(pHatSampled))

	for _, idx := range pHatSampled {
		if u.rng.Uint64() <= u.ratiosU[idx] {
			sampled = append(sampled, uint64(u.index[idx]))
		}
	}

	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (u *USS) Space() uint64 {
	return uint64(unsafe.Sizeof(*u)) + uint64(len(u.ratios))*8 + uint64(len(u.ratiosU))*8 + uint64(len(u.index))*8 + u.sssSampler.Space()
}
