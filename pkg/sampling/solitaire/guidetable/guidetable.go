//
// guidetable.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package guidetable

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"unsafe"
)

// GuideTable implementation of the Guide Table (Search Table) method by Chen and Asau.
type GuideTable struct {
	n     int
	m     int
	cdf   []float64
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

	cdf := make([]float64, n)
	var currentSum uint64
	for i, w := range weights {
		currentSum += w
		cdf[i] = float64(currentSum) / float64(sum)
	}
	cdf[n-1] = 1.0 // Guard against float precision issues

	// Guide table size m is set to n for optimal performance/space trade-off
	m := n
	guide := make([]int, m)
	idx := 0
	for j := 0; j < m; j++ {
		target := float64(j) / float64(m)
		for idx < n-1 && cdf[idx] < target {
			idx++
		}
		guide[j] = idx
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
	U := g.rng.Float64()
	j := int(U * float64(g.m))
	if j >= g.m {
		j = g.m - 1
	}
	idx := g.guide[j]
	for idx < g.n-1 && U >= g.cdf[idx] {
		idx++
	}
	return uint64(idx)
}

// Space returns the memory usage in bytes of the data structure.
func (g *GuideTable) Space() uint64 {
	return uint64(unsafe.Sizeof(*g)) + uint64(len(g.cdf))*8 + uint64(len(g.guide))*8
}
