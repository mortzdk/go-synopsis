//
// venkatraman.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package venkatraman

import (
	"math/bits"
	"sort"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// Venkatraman implementation of Venkatraman's method for sampling.
//
// NOTE: no specific paper by this name could be located (see papers/REFERENCES.md). The
// technique itself - sort items by descending probability, then linear-scan the CDF - is a
// well-known generic optimization (minimizes expected search length) with no single
// canonical source; this attribution is unverified.
type Venkatraman struct {
	n     int
	perm  []uint64
	probs []uint64
	rng   urand.Source
}

type probItem struct {
	id     uint64
	prob   float64
	weight uint64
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
			id:     uint64(i),
			prob:   float64(w) / float64(sum),
			weight: w,
		}
	}

	// Sort by probability descending
	sort.Slice(items, func(i, j int) bool {
		return items[i].prob > items[j].prob
	})

	perm := make([]uint64, n)
	probs := make([]uint64, n)
	var currentSum uint64
	for i, item := range items {
		perm[i] = item.id
		currentSum += item.weight
		if i == n-1 {
			probs[i] = ^uint64(0)
		} else {
			// Exact fixed-point rescale, see naive.go for why this must not
			// go through a float64 (currentSum/sum)*2^64 computation.
			hi, lo := bits.Mul64(currentSum, ^uint64(0))
			probs[i], _ = bits.Div64(hi, lo, sum)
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
