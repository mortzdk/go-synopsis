//
// aexpj.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package aexpj

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math"
)

type itemWithKey[T any] struct {
	item T
	key  float64
}

type aexpjHeap[T any] []itemWithKey[T]

func heapPush[T any](h *aexpjHeap[T], x itemWithKey[T]) {
	*h = append(*h, x)
	up(h, len(*h)-1)
}


func up[T any](h *aexpjHeap[T], j int) {
	for {
		i := (j - 1) / 2
		if i == j || !((*h)[j].key < (*h)[i].key) {
			break
		}
		(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
		j = i
	}
}

func down[T any](h *aexpjHeap[T], i0, n int) {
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

// AExpJ implements Algorithm A-ExpJ (Efraimidis and Spirakis) for weighted reservoir sampling.
// Uses exponential jumps to skip processing elements, reducing random number generation.
type AExpJ[T any] struct {
	k   int
	pq  *aexpjHeap[T]
	rng urand.Source
	Xw  float64
}

// New creates a new A-ExpJ sampler with reservoir size k.
func New[T any](k int, rng urand.Source) *AExpJ[T] {
	if k <= 0 {
		return nil
	}
	pq := make(aexpjHeap[T], 0, k)
	return &AExpJ[T]{
		k:   k,
		pq:  &pq,
		rng: rng,
		Xw:  0,
	}
}

// Update adds an item to the reservoir with a given weight.
func (a *AExpJ[T]) Update(item T, weight float64) {
	if weight <= 0 {
		return
	}

	if len(*a.pq) < a.k {
		u := a.rng.Float64()
		// math.Exp(math.Log(u)/weight) is algebraically identical to
		// math.Pow(u, 1.0/weight) but has an amd64 assembly fast path,
		// unlike math.Pow for a general (x, y) pair. u==0 degenerates
		// identically: Exp(-Inf) = 0 = Pow(0, 1/weight).
		key := math.Exp(math.Log(u) / weight)
		heapPush(a.pq, itemWithKey[T]{item: item, key: key})
		if len(*a.pq) == a.k {
			// Initialize Xw
			tw := (*a.pq)[0].key
			a.Xw = math.Log(a.rng.Float64()) / math.Log(tw)
		}
		return
	}

	a.Xw -= weight
	if a.Xw <= 0 {
		// This item qualifies for the reservoir
		tw := (*a.pq)[0].key
		r2Limit := math.Exp(weight * math.Log(tw))
		r2 := r2Limit + (1.0-r2Limit)*a.rng.Float64()
		key := math.Exp(math.Log(r2) / weight)

		(*a.pq)[0] = itemWithKey[T]{item: item, key: key}
		down(a.pq, 0, len(*a.pq))

		// Calculate next jump
		twNew := (*a.pq)[0].key
		a.Xw = math.Log(a.rng.Float64()) / math.Log(twNew)
	}
}

// Draw returns the current reservoir.
func (a *AExpJ[T]) Draw() []T {
	samples := make([]T, 0, len(*a.pq))
	for _, it := range *a.pq {
		samples = append(samples, it.item)
	}
	return samples
}

// Reset clears the reservoir.
func (a *AExpJ[T]) Reset() {
	clear(*a.pq)
	*a.pq = (*a.pq)[:0]
	a.Xw = 0
}
