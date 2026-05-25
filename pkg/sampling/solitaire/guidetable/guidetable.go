//
// guidetable.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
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
type GuideTable struct {
	n     int
	m     int
	cdf   []uint64
	guide []int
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

	cdfF := make([]float64, n)
	var currentSum uint64
	for i, w := range weights {
		currentSum += w
		cdfF[i] = float64(currentSum) / float64(sum)
	}
	cdfF[n-1] = 1.0

	m := n
	guide := make([]int, m)
	idx := 0
	for j := 0; j < m; j++ {
		target := float64(j) / float64(m)
		for idx < n-1 && cdfF[idx] < target {
			idx++
		}
		guide[j] = idx
	}

	cdf := make([]uint64, n)
	for i := 0; i < n-1; i++ {
		cdf[i] = uint64(cdfF[i] * 18446744073709551616.0)
	}
	cdf[n-1] = ^uint64(0)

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
	idx := g.guide[j]
	for idx < g.n-1 && U_bits >= g.cdf[idx] {
		idx++
	}
	return uint64(idx)
}

// Space returns the memory usage in bytes of the data structure.
func (g *GuideTable) Space() uint64 {
	return uint64(unsafe.Sizeof(*g)) + uint64(cap(g.cdf))*8 + uint64(cap(g.guide))*8
}
