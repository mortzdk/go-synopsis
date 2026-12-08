//
// ares.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package ares

import (
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math"
)

type itemWithKey[T any] struct {
	item T
	key  float64
}

type aresHeap[T any] []itemWithKey[T]

func heapPush[T any](h *aresHeap[T], x itemWithKey[T]) {
	*h = append(*h, x)
	up(h, len(*h)-1)
}


func up[T any](h *aresHeap[T], j int) {
	for {
		i := (j - 1) / 2
		if i == j || !((*h)[j].key < (*h)[i].key) {
			break
		}
		(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
		j = i
	}
}

func down[T any](h *aresHeap[T], i0, n int) {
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
	// math.Pow has no amd64 assembly fast path for a general (x, y) pair;
	// math.Exp/math.Log do. u is in [0, 1), so this is the algebraically
	// identical formula computed via the faster code path (u==0 degenerates
	// identically: Exp(Log(0)/weight) = Exp(-Inf) = 0 = Pow(0, 1/weight)).
	key := math.Exp(math.Log(u) / weight)

	if len(*a.pq) < a.k {
		heapPush(a.pq, itemWithKey[T]{item: item, key: key})
	} else if key > (*a.pq)[0].key {
		(*a.pq)[0] = itemWithKey[T]{item: item, key: key}
		down(a.pq, 0, len(*a.pq))
	}
}

// Draw returns the current reservoir.
func (a *ARes[T]) Draw() []T {
	samples := make([]T, 0, len(*a.pq))
	for _, it := range *a.pq {
		samples = append(samples, it.item)
	}
	return samples
}

// Reset clears the reservoir.
func (a *ARes[T]) Reset() {
	clear(*a.pq)
	*a.pq = (*a.pq)[:0]
}
