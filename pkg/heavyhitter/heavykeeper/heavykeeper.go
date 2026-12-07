//
// heavykeeper.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Grounded in: "HeavyKeeper: An Accurate Algorithm for Finding Top-k Elephant
// Flows" (Gong, Yang, Jin, Wang, Li, Chen, Tang, Liu, Cui, Uhlig, Yu, USENIX
// ATC 2018).
//
// Distributed under terms of the MIT license.
//

// Package heavykeeper implements the HeavyKeeper Top-K heavy hitter tracker:
// a d x w matrix of (fingerprint, count) buckets with exponential-decay
// eviction, combined with a min-heap over the current Top-K candidates (the
// same min-heap technique pkg/heavyhitter/sketchtopk already uses). This is
// a Cash-Register-model tracker (non-negative updates only), matching
// SpaceSaving, MisraGries, LossyCounting, and SketchTopK in this repo - it
// has no mechanism to reverse a decay-driven eviction, so it cannot support
// deletions.
package heavykeeper

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// bucket holds one (fingerprint, count) cell of the d x w matrix.
type bucket struct {
	fingerprint uint64
	count       int32
}

// Node represents a tracked item in the Top-K min-heap.
type Node struct {
	item  string
	count int64
	index int // index in the heap slice, for O(1) sift tracking
}

// HeavyKeeper implements the heavyhitter.String interface using the
// HeavyKeeper algorithm.
type HeavyKeeper struct {
	k        int
	width    int64
	depth    int64
	decay    float64
	src      urand.Source
	hash     uhash.Uhash // bucket-index mapping hash, one independent row per depth (mirrors pkg/frequency/countmin's per-row Gen() pattern)
	finger   uhash.Uhash // fingerprint hash, configured like pkg/heavyhitter/sparserecovery's finger hash (large Mersenne-prime bin range, low collision probability)
	hashData []byte
	hSize    int
	fData    []byte
	buckets  []bucket // depth*width matrix, row-major
	itemMap  map[string]*Node
	heap     []*Node
	nodePool []Node
	nodeIdx  int
	l1       uint64
}

// New creates a new HeavyKeeper Top-K tracker.
//
// k is the number of candidates tracked in the Top-K min-heap. width and
// depth size the underlying d x w bucket matrix (the paper gives no
// closed-form epsilon/delta sizing formula for these, the same situation
// this repo already documents for WavingSketch's experimentally-fixed Heavy
// Part size - they are caller-provided capacity parameters). decay is the
// exponential-decay base b > 1 from the paper's eviction rule
// (P(decay) = b^(-count)); the paper's own experiments use b=1.08.
func New(h uhash.Uhash, finger uhash.Uhash, src urand.Source, k int, width int64, depth int64, decay float64) (*HeavyKeeper, error) {
	if h == nil {
		return nil, errors.New("hash engine cannot be nil")
	}
	if finger == nil {
		return nil, errors.New("fingerprint hash engine cannot be nil")
	}
	if src == nil {
		return nil, errors.New("random source cannot be nil")
	}
	if k <= 0 {
		return nil, errors.New("k must be positive")
	}
	if width <= 0 {
		return nil, errors.New("width must be positive")
	}
	if depth <= 0 {
		return nil, errors.New("depth must be positive")
	}
	if decay <= 1.0 {
		return nil, errors.New("decay must be greater than 1")
	}

	h.SetBins(width)
	h.SetM(uhash.Uint64ToM(width))
	data := h.Gen()
	o := len(data)
	hashData := make([]byte, int(depth)*o)
	for i := int64(0); i < depth; i++ {
		copy(hashData[int(i)*o:int(i+1)*o], h.Gen())
	}

	// Configure the fingerprint hash to a very large prime bin range for
	// ultra-low collision probability, matching sparserecovery's convention.
	finger.SetBins(2305843009213693951) // Mersenne prime 2^61-1
	finger.SetM(61)
	fData := finger.Gen()

	return &HeavyKeeper{
		k:        k,
		width:    width,
		depth:    depth,
		decay:    decay,
		src:      src,
		hash:     h,
		finger:   finger,
		hashData: hashData,
		hSize:    o,
		fData:    fData,
		buckets:  make([]bucket, int(depth)*int(width)),
		itemMap:  make(map[string]*Node, k),
		heap:     make([]*Node, 0, k),
		nodePool: make([]Node, k),
	}, nil
}

// hashString computes the 64-bit FNV-1a hash of a string without
// allocations, mirroring pkg/heavyhitter/sketchtopk's helper of the same
// name.
func hashString(s string) int64 {
	var hash uint64 = 14695981039346656037
	for i := 0; i < len(s); i++ {
		hash ^= uint64(s[i])
		hash *= 1099511628211
	}
	return int64(hash)
}

// Update registers the arrival of an item with a given frequency count.
//
// Only non-negative counts are accepted: HeavyKeeper's decay-based eviction
// has no inverse operation, so (like SpaceSaving/MisraGries/LossyCounting)
// it cannot support deletions.
//
// The paper's eviction rule is inherently a per-arrival (unit-increment)
// probabilistic process: whether a given decay step fires depends on the
// bucket's count *at that moment*, so a batched count > 1 is processed as
// that many individual unit arrivals, each independently subject to the
// decay check - this is O(depth*count) rather than O(depth), but every
// caller in this repo's own tests and benchmarks passes count=1 per Update
// call, so in practice this is the same O(depth) cost as every other
// tracker here.
func (hk *HeavyKeeper) Update(item string, count int64) {
	if count <= 0 {
		return
	}
	hk.l1 += uint64(count)

	key := hashString(item)
	fp := uint64(hk.finger.Hash(hk.fData, key))

	for u := int64(0); u < count; u++ {
		hStart := 0
		bStart := int64(0)
		for d := int64(0); d < hk.depth; d++ {
			wi := hk.hash.Hash(hk.hashData[hStart:hStart+hk.hSize], key)
			b := &hk.buckets[bStart+wi]

			switch {
			case b.count == 0:
				b.fingerprint = fp
				b.count = 1
			case b.fingerprint == fp:
				b.count++
			default:
				if hk.src.Float64() < math.Pow(hk.decay, float64(-b.count)) {
					b.count--
					if b.count == 0 {
						b.fingerprint = fp
						b.count = 1
					}
				}
			}

			hStart += hk.hSize
			bStart += hk.width
		}
	}

	est := hk.estimate(key, fp)
	hk.touch(item, est)
}

// estimate returns the current count estimate for an item, given its
// pre-computed key and fingerprint: the maximum count among the buckets it
// hashes to whose fingerprint matches (a bucket whose fingerprint doesn't
// match belongs to a different item that is currently winning that cell).
func (hk *HeavyKeeper) estimate(key int64, fp uint64) int64 {
	var maxCount int64
	hStart := 0
	bStart := int64(0)
	for d := int64(0); d < hk.depth; d++ {
		wi := hk.hash.Hash(hk.hashData[hStart:hStart+hk.hSize], key)
		b := &hk.buckets[bStart+wi]
		if b.fingerprint == fp && int64(b.count) > maxCount {
			maxCount = int64(b.count)
		}
		hStart += hk.hSize
		bStart += hk.width
	}
	return maxCount
}

// touch updates the Top-K min-heap with a (possibly new) estimate for item,
// mirroring pkg/heavyhitter/sketchtopk's heap-maintenance structure exactly.
func (hk *HeavyKeeper) touch(item string, est int64) {
	if n, exists := hk.itemMap[item]; exists {
		n.count = est
		hk.siftDown(n.index)
		hk.siftUp(n.index)
		return
	}

	if len(hk.heap) < hk.k {
		n := &hk.nodePool[hk.nodeIdx]
		hk.nodeIdx++
		n.item = item
		n.count = est
		n.index = len(hk.heap)
		hk.heap = append(hk.heap, n)
		hk.itemMap[item] = n
		hk.siftUp(n.index)
		return
	}

	if est > hk.heap[0].count {
		root := hk.heap[0]
		delete(hk.itemMap, root.item)

		root.item = item
		root.count = est
		hk.itemMap[item] = root

		hk.siftDown(0)
	}
}

// Query returns the current Top-K heavy hitters candidate list.
func (hk *HeavyKeeper) Query() []string {
	candidates := make([]string, 0, len(hk.heap))
	for _, n := range hk.heap {
		candidates = append(candidates, n.item)
	}
	return candidates
}

// L1 returns the L1 norm of the data.
func (hk *HeavyKeeper) L1() uint64 {
	return hk.l1
}

// Reset clears all tracked items and the bucket matrix.
func (hk *HeavyKeeper) Reset() {
	clear(hk.itemMap)
	hk.heap = hk.heap[:0]
	hk.nodeIdx = 0
	hk.l1 = 0
	for i := range hk.nodePool {
		hk.nodePool[i] = Node{}
	}
	for i := range hk.buckets {
		hk.buckets[i] = bucket{}
	}
}

// Space returns the memory footprint of the HeavyKeeper tracker in bytes.
func (hk *HeavyKeeper) Space() uint64 {
	space := uint64(unsafe.Sizeof(*hk))
	space += uint64(len(hk.buckets)) * uint64(unsafe.Sizeof(bucket{}))
	space += uint64(len(hk.hashData)) + uint64(len(hk.fData))
	space += uint64(len(hk.itemMap)) * (uint64(unsafe.Sizeof(Node{})) + 32)
	space += uint64(cap(hk.heap)) * 8
	for _, n := range hk.heap {
		space += uint64(len(n.item))
	}
	return space
}

// Helper: swap two elements in the heap and update their indices.
func (hk *HeavyKeeper) swap(i, j int) {
	hk.heap[i], hk.heap[j] = hk.heap[j], hk.heap[i]
	hk.heap[i].index = i
	hk.heap[j].index = j
}

// Helper: sift up element at index to restore min-heap property.
func (hk *HeavyKeeper) siftUp(idx int) {
	for idx > 0 {
		parent := (idx - 1) / 2
		if hk.heap[idx].count >= hk.heap[parent].count {
			break
		}
		hk.swap(idx, parent)
		idx = parent
	}
}

// Helper: sift down element at index to restore min-heap property.
func (hk *HeavyKeeper) siftDown(idx int) {
	n := len(hk.heap)
	for {
		left := 2*idx + 1
		right := 2*idx + 2
		smallest := idx

		if left < n && hk.heap[left].count < hk.heap[smallest].count {
			smallest = left
		}
		if right < n && hk.heap[right].count < hk.heap[smallest].count {
			smallest = right
		}
		if smallest == idx {
			break
		}
		hk.swap(idx, smallest)
		idx = smallest
	}
}
