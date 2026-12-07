//
// varopt.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package varopt

import (
	"math"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type itemWithWeight[T any] struct {
	item   T
	weight float64
}

type varoptHeap[T any] []itemWithWeight[T]

func heapPush[T any](h *varoptHeap[T], x itemWithWeight[T]) {
	*h = append(*h, x)
	up(h, len(*h)-1)
}

func heapPop[T any](h *varoptHeap[T]) itemWithWeight[T] {
	n := len(*h) - 1
	(*h)[0], (*h)[n] = (*h)[n], (*h)[0]
	down(h, 0, n)
	x := (*h)[n]
	var zero itemWithWeight[T]
	(*h)[n] = zero
	*h = (*h)[:n]
	return x
}

func up[T any](h *varoptHeap[T], j int) {
	for {
		i := (j - 1) / 2
		if i == j || !((*h)[j].weight < (*h)[i].weight) {
			break
		}
		(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
		j = i
	}
}

func down[T any](h *varoptHeap[T], i0, n int) {
	i := i0
	for {
		j1 := 2*i + 1
		if j1 >= n || j1 < 0 {
			break
		}
		j := j1
		if j2 := j1 + 1; j2 < n && (*h)[j2].weight < (*h)[j].weight {
			j = j2
		}
		if !((*h)[j].weight < (*h)[i].weight) {
			break
		}
		(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
		i = j
	}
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
	heapPush(v.L, itemWithWeight[T]{item: item, weight: weight})

	// Step 2: Keep transferring items from L to T as long as $|L| + |T| > k$
	for len(*v.L)+len(v.T) > v.k {
		// Calculate threshold W
		dL := len(*v.L)
		d := v.k - dL // target slots for T

		var W float64
		if d <= 0 {
			W = math.MaxFloat64
		} else {
			W = v.WT / float64(d)
		}

		// Look at the minimum weight in L
		if len(*v.L) == 0 {
			break
		}
		minWeight := (*v.L)[0].weight
		if minWeight <= W {
			// Transfer min item from L to T
			popped := heapPop(v.L)
			v.T = append(v.T, popped)
			v.WT += popped.weight
		} else {
			break
		}
	}

	// Step 3: If total size is still > k, we must discard exactly one item from T
	if len(*v.L)+len(v.T) > v.k {
		d := v.k - len(*v.L)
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
	samples := make([]T, 0, len(*v.L)+len(v.T))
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
	clear(*v.L)
	*v.L = (*v.L)[:0]
	clear(v.T)
	v.T = v.T[:0]
	v.WT = 0.0
}
