//
// varopt.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package varopt

import (
	"container/heap"
	"math"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type itemWithWeight[T any] struct {
	item   T
	weight float64
}

type varoptHeap[T any] []itemWithWeight[T]

func (h varoptHeap[T]) Len() int           { return len(h) }
func (h varoptHeap[T]) Less(i, j int) bool { return h[i].weight < h[j].weight }
func (h varoptHeap[T]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *varoptHeap[T]) Push(x any) {
	*h = append(*h, x.(itemWithWeight[T]))
}

func (h *varoptHeap[T]) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// Varopt implementation of Cohen's Variance-Optimal (VarOpt) sampling.
// Maintains a reservoir of size k with minimum variance for subset sum estimation.
type Varopt[T any] struct {
	k   int
	L   *varoptHeap[T] // Heavy items (min-heap)
	T   []itemWithWeight[T] // Light items
	WT  float64        // Sum of weights of light items
	rng urand.Source
}

// New creates a new VarOpt sampler with reservoir size k.
func New[T any](k int, rng urand.Source) *Varopt[T] {
	if k <= 0 {
		return nil
	}
	L := make(varoptHeap[T], 0, k)
	heap.Init(&L)
	return &Varopt[T]{
		k:   k,
		L:   &L,
		T:   make([]itemWithWeight[T], 0, k),
		WT:  0.0,
		rng: rng,
	}
}

// Update adds an item to the reservoir with a given weight.
func (v *Varopt[T]) Update(item T, weight float64) {
	if weight <= 0 || math.IsNaN(weight) {
		return
	}

	// Step 1: Add new item to the heavy set L
	heap.Push(v.L, itemWithWeight[T]{item: item, weight: weight})

	// Step 2: Keep transferring items from L to T as long as $|L| + |T| > k$
	for v.L.Len()+len(v.T) > v.k {
		// Calculate threshold W
		dL := v.L.Len()
		d := v.k - dL // target slots for T

		var W float64
		if d <= 0 {
			W = math.MaxFloat64
		} else {
			W = v.WT / float64(d)
		}

		// Look at the minimum weight in L
		if v.L.Len() == 0 {
			break
		}
		minWeight := (*v.L)[0].weight
		if minWeight <= W {
			// Transfer min item from L to T
			popped := heap.Pop(v.L).(itemWithWeight[T])
			v.T = append(v.T, popped)
			v.WT += popped.weight
		} else {
			break
		}
	}

	// Step 3: If total size is still > k, we must discard exactly one item from T
	if v.L.Len()+len(v.T) > v.k {
		d := v.k - v.L.Len()
		WPrime := v.WT / float64(d)

		// Probabilistically select one item from T to discard
		r := v.rng.Float64()
		discardIdx := -1
		for i, it := range v.T {
			pDiscard := 1.0 - (it.weight / WPrime)
			if r < pDiscard {
				discardIdx = i
				break
			}
			r -= pDiscard
		}

		// Fallback for safety in case of float precision issues
		if discardIdx == -1 {
			discardIdx = len(v.T) - 1
		}

		// Subtract discarded item's weight from WT
		v.WT -= v.T[discardIdx].weight

		// Remove from T
		v.T = append(v.T[:discardIdx], v.T[discardIdx+1:]...)

		// Scale remaining elements in T to WPrime
		for i := range v.T {
			v.T[i].weight = WPrime
		}
		v.WT = float64(len(v.T)) * WPrime
	}
}

// Draw returns the current reservoir.
func (v *Varopt[T]) Draw() []T {
	samples := make([]T, 0, v.L.Len()+len(v.T))
	for _, it := range *v.L {
		samples = append(samples, it.item)
	}
	for _, it := range v.T {
		samples = append(samples, it.item)
	}
	return samples
}

// Reset clears the reservoir.
func (v *Varopt[T]) Reset() {
	*v.L = (*v.L)[:0]
	v.T = v.T[:0]
	v.WT = 0.0
}
