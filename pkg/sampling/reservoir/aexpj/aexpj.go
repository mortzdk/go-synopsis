//
// aexpj.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package aexpj

import (
	"container/heap"
	"math"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type itemWithKey[T any] struct {
	item T
	key  float64
}

type aexpjHeap[T any] []itemWithKey[T]

func (h aexpjHeap[T]) Len() int           { return len(h) }
func (h aexpjHeap[T]) Less(i, j int) bool { return h[i].key < h[j].key }
func (h aexpjHeap[T]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *aexpjHeap[T]) Push(x any) {
	*h = append(*h, x.(itemWithKey[T]))
}

func (h *aexpjHeap[T]) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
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
	heap.Init(&pq)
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

	if a.pq.Len() < a.k {
		u := a.rng.Float64()
		key := math.Pow(u, 1.0/weight)
		heap.Push(a.pq, itemWithKey[T]{item: item, key: key})
		if a.pq.Len() == a.k {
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
		r2Limit := math.Pow(tw, weight)
		r2 := r2Limit + (1.0-r2Limit)*a.rng.Float64()
		key := math.Pow(r2, 1.0/weight)

		heap.Pop(a.pq)
		heap.Push(a.pq, itemWithKey[T]{item: item, key: key})

		// Calculate next jump
		twNew := (*a.pq)[0].key
		a.Xw = math.Log(a.rng.Float64()) / math.Log(twNew)
	}
}

// Draw returns the current reservoir.
func (a *AExpJ[T]) Draw() []T {
	samples := make([]T, 0, a.pq.Len())
	for _, it := range *a.pq {
		samples = append(samples, it.item)
	}
	return samples
}

// Reset clears the reservoir.
func (a *AExpJ[T]) Reset() {
	*a.pq = (*a.pq)[:0]
	a.Xw = 0
}
