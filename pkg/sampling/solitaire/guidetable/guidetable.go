//
// guidetable.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package guidetable

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math/bits"
	"unsafe"
)

// GuideTable implementation of the Guide Table (Search Table) method by Chen and Asau.
//
// Grounded in: "On Generating Random Variates from an Empirical Distribution" (Chen & Asau,
// 1974). An index table maps a bucketed quantile to a starting CDF index, then a short
// linear scan finds the exact match, matching the paper's core idea.
type GuideTable struct {
	n     int
	m     int
	cdf   []uint64
	guide []uint32
	rng   urand.Source
}

// New creates a new GuideTable sampler.
func New(weights []uint64, rng urand.Source) *GuideTable {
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

	// cdfF is an approximate (float64) CDF used only to seed the guide
	// table's starting search index below; small rounding error there just
	// means the subsequent linear scan in Draw() starts a step or two off,
	// which it self-corrects. The exact, fixed-point cdf used for the
	// actual draw-time comparison is built separately below via integer
	// arithmetic - see naive.go for why it must not be derived from cdfF.
	cdfF := make([]float64, n)
	cdf := make([]uint64, n)
	var currentSum uint64
	for i, w := range weights {
		currentSum += w
		cdfF[i] = float64(currentSum) / float64(sum)
		if i == n-1 {
			cdf[i] = ^uint64(0)
		} else {
			hi, lo := bits.Mul64(currentSum, ^uint64(0))
			cdf[i], _ = bits.Div64(hi, lo, sum)
		}
	}
	cdfF[n-1] = 1.0

	m := n
	guide := make([]uint32, m)
	idx := 0
	for j := 0; j < m; j++ {
		target := float64(j) / float64(m)
		for idx < n-1 && cdfF[idx] < target {
			idx++
		}
		guide[j] = uint32(idx)
	}

	return &GuideTable{
		n:     n,
		m:     m,
		cdf:   cdf,
		guide: guide,
		rng:   rng,
	}
}

// Draw returns a sample from the distribution.
func (g *GuideTable) Draw() uint64 {
	U_bits := g.rng.Uint64()
	hi, _ := bits.Mul64(U_bits, uint64(g.m))
	j := int(hi)
	// lo is the fractional part U * m - j
	// But we need the original U_bits for comparison with fixed-point CDF
	idx := int(g.guide[j])
	for idx < g.n-1 && U_bits >= g.cdf[idx] {
		idx++
	}
	return uint64(idx)
}

// Space returns the memory usage in bytes of the data structure.
func (g *GuideTable) Space() uint64 {
	return uint64(unsafe.Sizeof(*g)) + uint64(cap(g.cdf))*8 + uint64(cap(g.guide))*4
}
