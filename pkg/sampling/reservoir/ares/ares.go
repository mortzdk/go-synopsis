//
// ares.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package ares

import (
	"container/heap"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math"
)

type itemWithKey[T any] struct {
	item T
	key  float64
}

type aresHeap[T any] []itemWithKey[T]

func (h aresHeap[T]) Len() int           { return len(h) }
func (h aresHeap[T]) Less(i, j int) bool { return h[i].key < h[j].key }
func (h aresHeap[T]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *aresHeap[T]) Push(x any) {
	*h = append(*h, x.(itemWithKey[T]))
}

func (h *aresHeap[T]) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// ARes implementation for weighted reservoir sampling (Efraimidis and Spirakis).
// Maintains a sample of size k from a stream where elements have weights.
type ARes[T any] struct {
	k   int
	pq  *aresHeap[T]
	rng urand.Source
}

// New creates a new A-Res sampler with reservoir size k.
func New[T any](k int, rng urand.Source) *ARes[T] {
	if k <= 0 {
		return nil
	}
	pq := make(aresHeap[T], 0, k)
	heap.Init(&pq)
	return &ARes[T]{
		k:   k,
		pq:  &pq,
		rng: rng,
	}
}

// Update adds an item to the reservoir with a given weight.
func (a *ARes[T]) Update(item T, weight float64) {
	if weight <= 0 {
		return
	}
	u := a.rng.Float64()
	key := math.Pow(u, 1.0/weight)

	if a.pq.Len() < a.k {
		heap.Push(a.pq, itemWithKey[T]{item: item, key: key})
	} else if key > (*a.pq)[0].key {
		heap.Pop(a.pq)
		heap.Push(a.pq, itemWithKey[T]{item: item, key: key})
	}
}

// Sample returns the current reservoir.
func (a *ARes[T]) Sample() []T {
	samples := make([]T, 0, a.pq.Len())
	for _, it := range *a.pq {
		samples = append(samples, it.item)
	}
	return samples
}

// Reset clears the reservoir.
func (a *ARes[T]) Reset() {
	*a.pq = (*a.pq)[:0]
}
