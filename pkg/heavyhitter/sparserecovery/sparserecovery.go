//
// sparserecovery.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package sparserecovery implements a turn-stile heavy hitter tracker
// using a k-sparse recovery sketch (IBLT) with hypergraph peeling.
//
// Grounded in: "Invertible Bloom Lookup Tables" (Goodrich & Mitzenmacher, 2011/2015), generalizing
// the paper's count/keySum/hashkeySum singleton cell and hypergraph-peeling ListEntries to weighted,
// turnstile-model updates.
package sparserecovery

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Bucket represents a 1-sparse recovery cell.
type Bucket struct {
	S0 int64 // Sum of values (sum c)
	S1 int64 // Sum of weighted indices (sum i * c)
	S2 int64 // Fingerprint sum (sum h(i) * c)
}

// SparseRecovery tracks heavy hitters using a k-sparse recovery sketch (IBLT) with peeling.
// It implements the heavyhitter.Integer interface.
//
// Concurrency: Query may now be called concurrently with itself on one
// instance - it no longer reuses an unsynchronized scratch field (see
// tablesCopyPool below). Update is NOT safe for concurrent calls, with
// itself or with a concurrent Query: it writes directly into tables with no
// synchronization. Making Update itself concurrency-safe is deferred future
// work (see tasks/lessons.md), not done in this release.
type SparseRecovery struct {
	k              int         // Target sparsity capacity
	d              int         // Number of tables (d = 3)
	b              int         // Buckets per table (b = 2 * k)
	tables         [][]Bucket  // Table matrix [d][b]
	tablesCopyPool sync.Pool   // Pools [d][b] scratchpads for peeling in Query(), overwritten by copy() on every Get, so no drain-to-empty invariant is needed
	hash           uhash.Uhash // Bucket mapping hash function
	hSize          int         // Mapping hash seed data size
	hashData       []byte      // Pre-generated mapping seeds for the d tables
	finger         uhash.Uhash // Fingerprint hash function
	fSize          int         // Fingerprint seed size
	fData          []byte      // Pre-generated fingerprint seed
	n              int64       // Sum of all stream update counts (L1 stream weight)
}

// New creates a new k-Sparse Recovery turn-stile heavy hitter tracker.
func New(h uhash.Uhash, finger uhash.Uhash, k int) (*SparseRecovery, error) {
	if h == nil {
		return nil, errors.New("hash engine cannot be nil")
	}
	if finger == nil {
		return nil, errors.New("fingerprint hash engine cannot be nil")
	}
	if k <= 0 {
		return nil, errors.New("k must be greater than 0")
	}

	d := 3
	b := 2 * k
	if b < 4 {
		b = 4
	}

	// Configure mapping hash
	h.SetBins(int64(b))
	h.SetM(uhash.Uint64ToM(int64(b)))

	// Configure fingerprint hash to a very large prime bin range for ultra-low collision probability
	finger.SetBins(2305843009213693951) // Mersenne prime 2^61-1
	finger.SetM(61)

	// Pre-generate seed data for mapping (d tables)
	dataMap := h.Gen()
	oMap := len(dataMap)
	hashData := make([]byte, d*oMap)
	for i := 0; i < d; i++ {
		copy(hashData[i*oMap:(i+1)*oMap], h.Gen())
	}

	// Pre-generate seed data for fingerprinting
	dataFinger := finger.Gen()
	oFinger := len(dataFinger)
	fData := make([]byte, oFinger)
	copy(fData, finger.Gen())

	tables := make([][]Bucket, d)
	for i := 0; i < d; i++ {
		tables[i] = make([]Bucket, b)
	}

	sr := &SparseRecovery{
		k:        k,
		d:        d,
		b:        b,
		tables:   tables,
		hash:     h,
		hSize:    oMap,
		hashData: hashData,
		finger:   finger,
		fSize:    oFinger,
		fData:    fData,
	}
	sr.tablesCopyPool.New = func() any {
		tc := make([][]Bucket, d)
		for i := 0; i < d; i++ {
			tc[i] = make([]Bucket, b)
		}
		return &tc
	}

	return sr, nil
}

// Update registers the arrival of an item with a given frequency count.
// Supports both positive and negative updates (turn-stile additions and deletions).
func (sr *SparseRecovery) Update(item int64, count int64) {
	if count == 0 {
		return
	}

	sr.n += count

	h := sr.hash
	o := int64(sr.hSize)
	hData := sr.hashData

	finger := sr.finger
	fData := sr.fData

	// Compute fingerprint for the item
	fp := finger.Hash(fData, item)

	hStart := int64(0)
	for r := 0; r < sr.d; r++ {
		rowHData := hData[hStart : hStart+o]
		bucket := h.Hash(rowHData, item)

		sr.tables[r][bucket].S0 += count
		sr.tables[r][bucket].S1 += item * count
		sr.tables[r][bucket].S2 += fp * count
		hStart += o
	}
}

// Query decodes the sketch using the hypergraph peeling algorithm and returns
// the candidate list of recovered non-zero items.
func (sr *SparseRecovery) Query() []int64 {
	// 1. Copy tables to scratchpad to perform peeling
	tablesCopyPtr := sr.tablesCopyPool.Get().(*[][]Bucket)
	defer sr.tablesCopyPool.Put(tablesCopyPtr)
	tablesCopy := *tablesCopyPtr
	for r := 0; r < sr.d; r++ {
		copy(tablesCopy[r], sr.tables[r])
	}

	// Keep track of recovered items. Pre-sized to sr.b: the typical case
	// recovers at most one item per bucket in a single table row, bounding
	// the common case without guaranteeing an exact fit (peeling can in
	// principle discover fewer or, transiently, revisit buckets).
	recoveredMap := make(map[int64]bool, sr.b)

	finger := sr.finger
	fData := sr.fData

	type CellRef struct {
		r int
		b int
	}

	// Helper to check if a bucket is pure (1-sparse)
	isPure := func(bucket Bucket) (int64, int64, bool) {
		if bucket.S0 == 0 {
			return 0, 0, false
		}
		// S1 must be divisible by S0
		if bucket.S1%bucket.S0 != 0 {
			return 0, 0, false
		}
		candidateItem := bucket.S1 / bucket.S0
		// Index must be non-negative
		if candidateItem < 0 {
			return 0, 0, false
		}
		// Verify fingerprint matches
		fp := finger.Hash(fData, candidateItem)
		if bucket.S2 == fp*bucket.S0 {
			return candidateItem, bucket.S0, true
		}
		return 0, 0, false
	}

	// Initialize the queue of potentially pure buckets. Pre-sized to the
	// full d x b cell count - the structure's own known dimensions bound
	// the typical peeling workload. A single cell can in principle be
	// re-enqueued more than once in pathological cases, so this capacity
	// hint doesn't guarantee zero reallocation always, but it eliminates
	// the from-zero growth path that otherwise dominates the common case.
	queue := make([]CellRef, 0, sr.d*sr.b)
	for r := 0; r < sr.d; r++ {
		for b := 0; b < sr.b; b++ {
			if _, _, pure := isPure(tablesCopy[r][b]); pure {
				queue = append(queue, CellRef{r: r, b: b})
			}
		}
	}

	h := sr.hash
	o := int64(sr.hSize)
	hData := sr.hashData

	// Get bucket indices across all d tables for a given item
	getItemBuckets := func(item int64, buckets []int) {
		hStart := int64(0)
		for r := 0; r < sr.d; r++ {
			rowHData := hData[hStart : hStart+o]
			buckets[r] = int(h.Hash(rowHData, item))
			hStart += o
		}
	}

	// Peeling loop
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]

		// Re-verify purity in case it was already peeled
		item, val, pure := isPure(tablesCopy[cell.r][cell.b])
		if !pure {
			continue
		}

		if recoveredMap[item] {
			continue
		}
		recoveredMap[item] = true

		// Peel this item out of all tables
		var bucketsBuf [3]int
		buckets := bucketsBuf[:sr.d]
		getItemBuckets(item, buckets)
		fp := finger.Hash(fData, item)

		for r := 0; r < sr.d; r++ {
			targetB := buckets[r]
			tablesCopy[r][targetB].S0 -= val
			tablesCopy[r][targetB].S1 -= item * val
			tablesCopy[r][targetB].S2 -= fp * val

			// If the bucket became pure after peeling, push to queue
			if _, _, nowPure := isPure(tablesCopy[r][targetB]); nowPure {
				queue = append(queue, CellRef{r: r, b: targetB})
			}
		}
	}

	// Collect candidates
	candidates := make([]int64, 0, len(recoveredMap))
	for item := range recoveredMap {
		candidates = append(candidates, item)
	}

	return candidates
}

// Reset clears all tracking state and resets the hash engines.
func (sr *SparseRecovery) Reset() {
	for r := 0; r < sr.d; r++ {
		for b := 0; b < sr.b; b++ {
			sr.tables[r][b] = Bucket{}
		}
	}
	sr.n = 0
	sr.hash.Reset()
	sr.finger.Reset()
}

// L1 returns the absolute sum of stream update weights.
func (sr *SparseRecovery) L1() uint64 {
	absN := sr.n
	if absN < 0 {
		return uint64(-absN)
	}
	return uint64(absN)
}

// Space returns the exact memory footprint of the tracker in bytes.
func (sr *SparseRecovery) Space() uint64 {
	space := uint64(unsafe.Sizeof(*sr))

	// Tables matrix overhead
	space += uint64(cap(sr.tables)) * 24
	for r := 0; r < sr.d; r++ {
		space += uint64(cap(sr.tables[r])) * uint64(unsafe.Sizeof(Bucket{}))
	}

	// tablesCopyPool holds pooled, GC-reclaimable scratch state shared across
	// concurrent Query() calls via sync.Pool rather than a field with a fixed,
	// always-resident size, so there is nothing deterministic to add here for it.

	// Mapping hash data overhead
	space += uint64(cap(sr.hashData))

	// Fingerprint seed data overhead
	space += uint64(cap(sr.fData))

	// Internal spaces of the hash engines
	space += sr.hash.Space()
	space += sr.finger.Space()

	return space
}

// Compile check to enforce heavyhitter.Integer compliance
var _ heavyhitter.Integer = (*SparseRecovery)(nil)
