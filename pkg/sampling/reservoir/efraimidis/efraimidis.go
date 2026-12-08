//
// efraimidis.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package efraimidis

import (
	"math"
	"slices"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type itemKey struct {
	index uint64
	key   float64
}

// keyHeap is a min-heap of itemKey ordered by key, used to track the current
// top-k largest keys seen while scanning the stream. The heap-maintenance
// pattern (up/down) mirrors the one used by the streaming A-Res sampler in
// pkg/sampling/reservoir/ares.
type keyHeap []itemKey

func heapPush(h *keyHeap, x itemKey) {
	*h = append(*h, x)
	up(h, len(*h)-1)
}

func up(h *keyHeap, j int) {
	for {
		i := (j - 1) / 2
		if i == j || !((*h)[j].key < (*h)[i].key) {
			break
		}
		(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
		j = i
	}
}

func down(h *keyHeap, i0, n int) {
	i := i0
	for {
		j1 := 2*i + 1
		if j1 >= n || j1 < 0 {
			break
		}
		j := j1
		if j2 := j1 + 1; j2 < n && (*h)[j2].key < (*h)[j].key {
			j = j2
		}
		if !((*h)[j].key < (*h)[i].key) {
			break
		}
		(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
		i = j
	}
}

// Efraimidis implementation of weighted subset sampling of exactly k items without replacement
// using Exponential Keys (Efraimidis & Spirakis 2006).
type Efraimidis struct {
	k       int
	weights []float64
	rng     urand.Source
}

// New creates a new Efraimidis sampler.
func New(k int, weights []float64, rng urand.Source) *Efraimidis {
	n := len(weights)
	if k <= 0 || n == 0 || k > n {
		return nil
	}
	return &Efraimidis{
		k:       k,
		weights: weights,
		rng:     rng,
	}
}

// Draw returns a sample of exactly k unique indices.
//
// Instead of computing a key for every one of the n weights and fully
// sorting all n keys (O(n log n)), a size-k min-heap of the current top-k
// keys is maintained while scanning all n keys once (O(n log k)). This
// selects the identical top-k-by-key set as the Efraimidis & Spirakis 2006
// selection criterion, since the heap only ever holds the k largest keys
// seen so far: an item is pushed while the heap has fewer than k entries,
// otherwise it replaces the heap's current minimum when it beats it.
func (e *Efraimidis) Draw() []uint64 {
	h := make(keyHeap, 0, e.k)

	for i, w := range e.weights {
		var key float64
		if w <= 0.0 {
			key = -math.MaxFloat64
		} else {
			// u ~ U(0, 1) -> log(u) is negative.
			u := e.rng.Float64()
			for u == 0.0 { // Ensure log(u) is defined
				u = e.rng.Float64()
			}
			key = math.Log(u) / w
		}

		ik := itemKey{index: uint64(i), key: key}
		if len(h) < e.k {
			heapPush(&h, ik)
		} else if ik.key > h[0].key {
			h[0] = ik
			down(&h, 0, len(h))
		}
	}

	// Sort the (small, size-k) heap contents in descending order (largest
	// keys first, closest to 0) to preserve the exact output ordering of the
	// previous full-sort implementation.
	slices.SortFunc(h, func(a, b itemKey) int {
		if a.key > b.key {
			return -1
		}
		if a.key < b.key {
			return 1
		}
		return 0
	})

	sampled := make([]uint64, len(h))
	for i, it := range h {
		sampled[i] = it.index
	}

	return sampled
}

// Space returns the memory usage in bytes of the data structure.
func (e *Efraimidis) Space() uint64 {
	return uint64(unsafe.Sizeof(*e)) + uint64(len(e.weights))*8
}
