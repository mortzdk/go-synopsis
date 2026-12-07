//
// venkatraman.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package venkatraman

import (
	"sort"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// Venkatraman implementation of Venkatraman's method for sampling.
type Venkatraman struct {
	n     int
	perm  []uint64
	probs []uint64
	rng   urand.Source
}

type probItem struct {
	id   uint64
	prob float64
}

// New creates a new Venkatraman sampler.
func New(weights []uint64, rng urand.Source) *Venkatraman {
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

	items := make([]probItem, n)
	for i, w := range weights {
		items[i] = probItem{
			id:   uint64(i),
			prob: float64(w) / float64(sum),
		}
	}

	// Sort by probability descending
	sort.Slice(items, func(i, j int) bool {
		return items[i].prob > items[j].prob
	})

	perm := make([]uint64, n)
	probs := make([]uint64, n)
	cumulative := 0.0
	for i, item := range items {
		perm[i] = item.id
		cumulative += item.prob
		if i == n-1 {
			probs[i] = ^uint64(0)
		} else {
			probs[i] = uint64(cumulative * 18446744073709551616.0)
		}
	}

	return &Venkatraman{
		n:     n,
		perm:  perm,
		probs: probs,
		rng:   rng,
	}
}

// Draw returns a sample from the distribution.
func (v *Venkatraman) Draw() uint64 {
	rU := v.rng.Uint64()
	for i := 0; i < v.n; i++ {
		if rU <= v.probs[i] {
			return v.perm[i]
		}
	}
	return v.perm[v.n-1]
}

// Space returns the memory usage in bytes of the data structure.
func (v *Venkatraman) Space() uint64 {
	return uint64(cap(v.perm))*8 + uint64(cap(v.probs))*8 + uint64(unsafe.Sizeof(*v))
}
