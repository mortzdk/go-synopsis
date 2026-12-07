//
// sketchtopk.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package sketchtopk provides approximate probabilistic Top-K heavy hitter trackers
// using Count-Min or Count-Median sketches combined with a Min-Heap.
//
// Grounded in: "Estimating Frequencies and Finding Heavy Hitters" (Hovmand & Nygaard, 2016), for the Count-Median L1-at-Count-Min-space scaling (Theorem 10) generalized here to Count-Sketch.
package sketchtopk

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/frequency"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// HeapNode represents a tracked element in the min-heap.
type HeapNode struct {
	item     string
	count    int64
	maxError int64
	index    int // Index in the heap slice for O(1) tracking and heap operations
}

// SketchHeap implements the heavyhitter.HeavyHitter interface.
type SketchHeap struct {
	k           int
	sketch      frequency.Sketch
	itemMap     map[string]*HeapNode
	heap        []*HeapNode
	n           int64 // Sum of all stream update counts
	epsilon     float64
	nodePool    []HeapNode
	nodePoolIdx int
}

// New creates a generic SketchHeap Top-K tracker with a pre-initialized Sketch.
func New(k int, sk frequency.Sketch) (*SketchHeap, error) {
	if k <= 0 {
		return nil, errors.New("k must be positive")
	}
	if sk == nil {
		return nil, errors.New("sketch must not be nil")
	}
	return &SketchHeap{
		k:        k,
		sketch:   sk,
		itemMap:  make(map[string]*HeapNode, k),
		heap:     make([]*HeapNode, 0, k),
		epsilon:  sk.Epsilon(),
		nodePool: make([]HeapNode, k),
	}, nil
}

// NewCountMinHeap creates a new Count-Min Sketch + Heap Top-K heavy hitter tracker.
func NewCountMinHeap(k int, h uhash.Uhash, base float64, epsilon float64, delta float64) (*SketchHeap, error) {
	cms := countmin.New()
	if err := cms.Init(h, base, epsilon, delta); err != nil {
		return nil, err
	}
	return New(k, cms)
}

// NewCountSketchHeap creates a new Count-Sketch + Heap Top-K heavy hitter tracker.
// Count-Sketch natively gives an L2-norm guarantee at width O(1/epsilon^2); epsilon
// is internally scaled to sqrt(epsilon) so the resulting width matches Count-Min's
// O(1/epsilon) sizing, yielding an L1-norm guarantee at equivalent space. This is the
// same L2-to-L1 conversion technique Theorem 10 (Hovmand & Nygaard, 2016) proves for
// Count-Median - that theorem is specific to Count-Median and the thesis does not
// cover Count-Sketch directly, but the underlying technique (also noted there via
// Gilbert & Indyk) applies the same way here.
func NewCountSketchHeap(k int, h uhash.Uhash, factor float64, epsilon float64, delta float64) (*SketchHeap, error) {
	cms := countsketch.New()
	if err := cms.Init(h, factor, math.Sqrt(epsilon), delta); err != nil {
		return nil, err
	}
	return New(k, cms)
}

// NewCountMedianHeap creates a new Count-Median Sketch + Heap Top-K heavy hitter tracker.
// Since Count-Median inherits from Count-Min, its width is natively O(1/ε), so it does
// not need parameter scaling to achieve L1-norm guarantees at equivalent space.
func NewCountMedianHeap(k int, h uhash.Uhash, base float64, epsilon float64, delta float64) (*SketchHeap, error) {
	cms := countmedian.New()
	if err := cms.Init(h, base, epsilon, delta); err != nil {
		return nil, err
	}
	return New(k, cms)
}

// Update registers the arrival of an item with a given frequency count.
func (s *SketchHeap) Update(item string, count int64) {
	if count <= 0 {
		return
	}

	s.n += count
	key := hashString(item)

	// Update the underlying approximate sketch
	s.sketch.Update(key, count)

	// Obtain the point estimation from the sketch
	est := s.sketch.Point(key)

	// Case 1: Item is already monitored in the heap
	if node, exists := s.itemMap[item]; exists {
		node.count = est
		node.maxError = int64(s.epsilon * float64(s.n))
		s.siftDown(node.index)
		s.siftUp(node.index)
		return
	}

	// Case 2: Heap has free capacity
	if len(s.heap) < s.k {
		node := &s.nodePool[s.nodePoolIdx]
		s.nodePoolIdx++
		node.item = item
		node.count = est
		node.maxError = int64(s.epsilon * float64(s.n))
		node.index = len(s.heap)
		s.heap = append(s.heap, node)
		s.itemMap[item] = node
		s.siftUp(node.index)
		return
	}

	// Case 3: Heap is full. Compare estimation with the minimum element in heap (root).
	if est > s.heap[0].count {
		root := s.heap[0]
		delete(s.itemMap, root.item)

		root.item = item
		root.count = est
		root.maxError = int64(s.epsilon * float64(s.n))
		s.itemMap[item] = root

		s.siftDown(0)
	}
}

// Query returns the current Top-K heavy hitters candidate list.
func (s *SketchHeap) Query() []string {
	candidates := make([]string, 0, len(s.heap))

	for _, node := range s.heap {
		candidates = append(candidates, node.item)
	}

	return candidates
}

// L1 returns the L1 norm of the data.
func (s *SketchHeap) L1() uint64 {
	return uint64(s.n)
}

// Reset clears all tracked items and resets the sketch.
func (s *SketchHeap) Reset() {
	clear(s.itemMap)
	s.heap = s.heap[:0]
	s.n = 0
	s.nodePoolIdx = 0
	for i := range s.nodePool {
		s.nodePool[i] = HeapNode{}
	}
	s.sketch.Reset()
}

// Space returns the memory footprint of the SketchHeap tracker in bytes.
func (s *SketchHeap) Space() uint64 {
	space := uint64(unsafe.Sizeof(*s))

	// Map overhead
	space += uint64(len(s.itemMap)) * 48 // Approx overhead per map entry

	// Heap slice overhead
	space += uint64(cap(s.heap)) * 8
	for _, node := range s.heap {
		space += uint64(unsafe.Sizeof(*node))
		space += uint64(len(node.item))
	}

	// Space of the underlying sketch
	if s.sketch != nil {
		space += s.sketch.Space()
	}

	return space
}

// Helper: swap two elements in the heap and update their indices.
func (s *SketchHeap) swap(i, j int) {
	s.heap[i], s.heap[j] = s.heap[j], s.heap[i]
	s.heap[i].index = i
	s.heap[j].index = j
}

// Helper: sift up element at index to restore min-heap property.
func (s *SketchHeap) siftUp(idx int) {
	for idx > 0 {
		parent := (idx - 1) / 2
		if s.heap[idx].count >= s.heap[parent].count {
			break
		}
		s.swap(idx, parent)
		idx = parent
	}
}

// Helper: sift down element at index to restore min-heap property.
func (s *SketchHeap) siftDown(idx int) {
	n := len(s.heap)
	for {
		left := 2*idx + 1
		right := 2*idx + 2
		smallest := idx

		if left < n && s.heap[left].count < s.heap[smallest].count {
			smallest = left
		}
		if right < n && s.heap[right].count < s.heap[smallest].count {
			smallest = right
		}
		if smallest == idx {
			break
		}
		s.swap(idx, smallest)
		idx = smallest
	}
}

// hashString computes the 64-bit FNV-1a hash of a string without allocations.
func hashString(s string) int64 {
	var hash uint64 = 14695981039346656037
	for i := 0; i < len(s); i++ {
		hash ^= uint64(s[i])
		hash *= 1099511628211
	}
	return int64(hash)
}
