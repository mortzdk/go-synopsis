//
// rstree.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package rstree

import (
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type nodeType int

const (
	nodeTree nodeType = iota
	nodeArray
)

type node struct {
	nodeType    nodeType
	parent      *node
	index       int
	parentIndex int

	// Internal node fields
	childSum   float64
	right      *node
	left       *node
	rightIndex int
	leftIndex  int

	// Array node fields
	sum         float64
	sampledSum  float64
	pHat        float64
	size        int
	sampledSize int
	offset      int
	bucketIndex int
}

type pathTracker struct {
	nodes []*node
	size  int
}

func (p *pathTracker) track(n *node) {
	p.nodes[p.size] = n
	p.size++
}

// RSTree implements the RS-Tree offline weighted reservoir sampling algorithm.
//
// RSTree is NOT safe for concurrent Draw calls on one instance, and this is
// deferred future work rather than fixed in this release (see
// tasks/lessons.md and pkg/sampling/reservoir/exact's identical caveat,
// whose undo-log pattern this package's path/tree fields mirror). tree is
// the sampler's actual working state, destructively mutated and undone
// in-place within a single Draw call via path (tracking exactly which nodes
// were touched, so only those are restored); concurrent Draws racing on
// that mutate-then-undo sequence can leave tree permanently diverged from
// its invariants, not merely return a wrong sample. Pooling path/tree
// per-call would defeat this structure's whole point (an in-place destructive
// draw with undo instead of a full copy every call); a real fix needs either
// a per-instance mutex (cost on every Draw) or a redesign of the
// destructive-draw-then-undo strategy.
type RSTree struct {
	k          int
	n          int
	w          []float64
	reverseMap []int
	buckets    []*node
	path       pathTracker
	tree       []node
	rng        urand.Source
}

func bucketIndex(pi float64, L int) int {
	bitsVal := math.Float64bits(pi)
	exp := int((bitsVal >> 52) & 0x7FF)
	exp -= 1022

	if exp == 1 {
		exp = 0
	}

	exp = -exp

	if exp > L {
		exp = L
	}

	return exp
}

func ceilLog2(x int) int {
	if x <= 1 {
		return 0
	}
	return bits.Len(uint(x - 1))
}

// New creates a new RSTree sampler.
func New(k int, weights []float64, rng urand.Source) *RSTree {
	n := len(weights)
	if k <= 0 || n == 0 || k > n {
		return nil
	}

	L := int(float64(ceilLog2(n)) * 1.3)
	if L > 63 {
		L = 63
	}

	wShuffled := make([]float64, n)
	reverseMap := make([]int, n)

	// Clamp/normalize weights
	sum := 0.0
	for _, val := range weights {
		sum += val
	}
	normalizedWeights := make([]float64, n)
	if sum > 0 {
		for i, val := range weights {
			normalizedWeights[i] = val / sum
		}
	}

	bucketSizes := make([]int, L+1)
	bucketMax := make([]float64, L+1)

	for i := 0; i < n; i++ {
		idx := bucketIndex(normalizedWeights[i], L)
		bucketSizes[idx]++
		if bucketMax[idx] < normalizedWeights[i] {
			bucketMax[idx] = normalizedWeights[i]
		}
	}

	bucketPrefix := make([]int, L+1)
	bsum := 0
	for i := 0; i <= L; i++ {
		bucketPrefix[i] = bsum
		bsum += bucketSizes[i]
	}

	// Reset bucket sizes for mapping offset
	for i := range bucketSizes {
		bucketSizes[i] = 0
	}

	for i := 0; i < n; i++ {
		idx := bucketIndex(normalizedWeights[i], L)
		offset := bucketSizes[idx] + bucketPrefix[idx]
		wShuffled[offset] = normalizedWeights[i]
		reverseMap[offset] = i
		bucketSizes[idx]++
	}

	numActiveBuckets := 0
	for i := L; i >= 0; i-- {
		if bucketSizes[i] == 0 {
			continue
		}
		numActiveBuckets++
	}

	r := &RSTree{
		k:          k,
		n:          n,
		w:          wShuffled,
		reverseMap: reverseMap,
		buckets:    make([]*node, numActiveBuckets),
		rng:        rng,
	}

	r.path.nodes = make([]*node, ceilLog2(L)+2)

	treeSize := 2*numActiveBuckets - 1
	inlineTree := make([]node, treeSize)
	inlineIndex := treeSize - 1

	qA := &pathTracker{nodes: make([]*node, numActiveBuckets*2)}
	qB := &pathTracker{nodes: make([]*node, numActiveBuckets*2)}

	for i := L; i >= 0; i-- {
		if bucketSizes[i] == 0 {
			continue
		}

		numActiveBuckets--
		nodeItem := &node{
			nodeType:    nodeArray,
			size:        bucketSizes[i],
			pHat:        bucketMax[i],
			sum:         float64(bucketSizes[i]) * bucketMax[i],
			offset:      bucketPrefix[i],
			bucketIndex: numActiveBuckets,
			index:       math.MaxInt32,
		}
		r.buckets[numActiveBuckets] = nodeItem
		qA.nodes[qA.size] = nodeItem
		qA.size++
	}

	qAOffset := 0

	for {
		a := qA.nodes[qAOffset]
		qAOffset++

		if qA.size == qAOffset {
			qB.nodes[qB.size] = a
			qB.size++
		} else {
			if a.index == math.MaxInt32 {
				idx := inlineIndex
				inlineIndex--
				a.index = idx
				inlineTree[idx] = *a
				a = &inlineTree[idx]

				if a.nodeType == nodeArray {
					r.buckets[a.bucketIndex] = a
				}
			}

			b := qA.nodes[qAOffset]
			qAOffset++

			if b.index == math.MaxInt32 {
				idx := inlineIndex
				inlineIndex--
				b.index = idx
				inlineTree[idx] = *b
				b = &inlineTree[idx]

				if b.nodeType == nodeArray {
					r.buckets[b.bucketIndex] = b
				}
			}

			parentIdx := inlineIndex
			inlineIndex--
			parent := &inlineTree[parentIdx]
			parent.index = parentIdx

			parent.nodeType = nodeTree
			parent.right = a
			parent.left = b
			parent.rightIndex = a.index
			parent.leftIndex = b.index

			aWeight := a.sum
			if a.nodeType == nodeTree {
				aWeight = a.childSum
			}
			bWeight := b.sum
			if b.nodeType == nodeTree {
				bWeight = b.childSum
			}

			parent.childSum = aWeight + bWeight
			parent.parentIndex = math.MaxInt32

			a.parent = parent
			a.parentIndex = parentIdx
			b.parent = parent
			b.parentIndex = parentIdx

			qB.nodes[qB.size] = parent
			qB.size++
		}

		if qA.size == qAOffset {
			if qB.size == 1 {
				break
			}
			qA.size = 0
			qAOffset = 0
			tmp := qA
			qA = qB
			qB = tmp
		}
	}

	r.tree = inlineTree
	return r
}

// Draw returns a sample of exactly k unique indices.
func (r *RSTree) Draw() []uint64 {
	sampled := make([]uint64, r.k)
	nodes := r.tree
	sampledBuckets := 0

	r.path.size = 0

	maxAttempts := 4 * r.k
	if maxAttempts < 100 {
		maxAttempts = 100
	}
	attempts := 0

	root := &nodes[0]
	var i int
	var n *node
	for i = 0; i < r.k && root.childSum > 0 && attempts < maxAttempts; i++ {
	REDO:
		if attempts >= maxAttempts {
			break
		}
		attempts++
		n = root

		randVal := r.rng.Float64() * n.childSum
		sampleWeight := 0.0

		for {
			if n.nodeType == nodeTree {
				r.path.track(n)
				left := &nodes[n.leftIndex]
				right := &nodes[n.rightIndex]

				leftWeight := left.childSum
				if left.nodeType == nodeArray {
					leftWeight = left.sum
				}

				if randVal > leftWeight {
					randVal -= leftWeight
					n = right
				} else {
					n = left
				}
			} else {
				// nodeArray
				randvar := int(randVal / n.pHat)
				idx := n.offset + n.sampledSize + randvar

				if idx >= r.n {
					idx = r.n - 1
				}

				if r.rng.Float64() > r.w[idx]/n.pHat {
					// Cancel this sample.
					r.path.size = 0
					goto REDO
				}

				sampled[i] = uint64(r.reverseMap[idx])
				sampleWeight = n.pHat

				n.sampledSum += sampleWeight
				n.sum -= sampleWeight
				n.size--

				// Swap the sampled element to the front of the list
				sampledSize := n.sampledSize
				offset := n.offset

				// Swap weights
				r.w[idx], r.w[offset+sampledSize] = r.w[offset+sampledSize], r.w[idx]

				// Swap reverse map
				r.reverseMap[idx], r.reverseMap[offset+sampledSize] = r.reverseMap[offset+sampledSize], r.reverseMap[idx]

				n.sampledSize++

				if sampledBuckets-1 < n.bucketIndex {
					if sampledBuckets < n.bucketIndex {
						n2 := r.buckets[sampledBuckets]
						n2.bucketIndex = n.bucketIndex
						r.buckets[n2.bucketIndex] = n2
						n.bucketIndex = sampledBuckets
						r.buckets[sampledBuckets] = n
					}
					sampledBuckets++
				}
				break
			}
		}

		for j := 0; j < r.path.size; j++ {
			r.path.nodes[j].childSum -= sampleWeight
		}
		r.path.size = 0
	}

	if i < r.k {
		r.fillRemaining(sampled, i)
	}

	// Reset tree sums back to the original values
	for j := 0; j < sampledBuckets; j++ {
		arr := r.buckets[j]
		arr.size += arr.sampledSize
		arr.sampledSize = 0
		addWeight := arr.sampledSum
		arr.sum += addWeight
		arr.sampledSum = 0.0

		pindex := arr.parentIndex
		for pindex != math.MaxInt32 {
			parent := &nodes[pindex]
			parent.childSum += addWeight
			pindex = parent.parentIndex
		}
	}

	return sampled
}

// fillRemaining fills the remaining k slots with any unsampled elements uniformly.
func (r *RSTree) fillRemaining(sampled []uint64, startIdx int) {
	idx := startIdx
	for _, b := range r.buckets {
		for j := 0; j < b.size; j++ {
			if idx >= len(sampled) {
				return
			}
			pos := b.offset + b.sampledSize + j
			sampled[idx] = uint64(r.reverseMap[pos])
			idx++
		}
	}
}

// Space returns the memory usage in bytes of the data structure.
func (r *RSTree) Space() uint64 {
	return uint64(unsafe.Sizeof(*r)) +
		uint64(len(r.w))*8 +
		uint64(len(r.reverseMap))*8 +
		uint64(len(r.buckets))*8 +
		uint64(len(r.tree))*uint64(unsafe.Sizeof(node{}))
}
