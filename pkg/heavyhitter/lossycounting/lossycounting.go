//
// lossycounting.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package lossycounting implements the Manku-Motwani Lossy Counting algorithm
// for approximate frequency counting and heavy hitters over data streams.
package lossycounting

import (
	"errors"
	"math"
	"sort"
	"unsafe"
)

// Entry represents a tracked item inside the Lossy Counting data structure.
type Entry struct {
	item     string
	count    int64
	maxError int64
}

// LossyCounting implements the heavyhitter.HeavyHitter interface.
type LossyCounting struct {
	epsilon   float64
	w         int64 // Bucket width: ceil(1 / epsilon)
	n         int64 // Total stream weight (L1 norm)
	entries   map[string]*Entry
	entryPool []*Entry // Pool of recycled evicted entries
}

// New creates a new LossyCounting Top-K tracker with the specified error tolerance epsilon.
func New(epsilon float64) (*LossyCounting, error) {
	if epsilon <= 0.0 || epsilon >= 1.0 {
		return nil, errors.New("epsilon must be strictly between 0 and 1")
	}
	invEpsilon := 1.0 / epsilon
	if invEpsilon >= float64(math.MaxInt64) {
		return nil, errors.New("epsilon too small: implies a bucket width that overflows int64")
	}
	w := int64(math.Ceil(invEpsilon))
	return &LossyCounting{
		epsilon: epsilon,
		w:       w,
		entries: make(map[string]*Entry),
	}, nil
}

// Update registers the arrival of an item with a given frequency count.
func (l *LossyCounting) Update(item string, count int64) {
	if count <= 0 {
		return
	}

	// Record bucket index BEFORE updating N
	prevBucketIdx := l.n / l.w

	// Advance total stream weight
	l.n += count

	// Calculate current bucket index AFTER update
	currBucketIdx := l.n / l.w

	// Case 1: Item is already tracked
	if entry, exists := l.entries[item]; exists {
		entry.count += count
	} else {
		// Case 2: New item.
		// Delta (maxError) is set to the bucket index of the element's start point.
		// That is, the number of buckets that have already completely passed before this item arrived.
		l.entries[item] = l.getEntry(item, count, prevBucketIdx)
	}

	// Trigger boundary sweep cleanup if we crossed one or more bucket boundaries
	if currBucketIdx > prevBucketIdx {
		l.sweep(currBucketIdx)
	}
}

// Query returns the current candidate list of heavy hitters, sorted in descending order of estimated frequency.
// Ties are broken lexicographically by item string to guarantee stable, deterministic output.
// Ties are broken lexicographically by item string to guarantee stable, deterministic output.
func (l *LossyCounting) Query() []string {
	candidates := make([]*Entry, 0, len(l.entries))
	for _, entry := range l.entries {
		candidates = append(candidates, entry)
	}

	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].count != candidates[j].count {
			return candidates[i].count > candidates[j].count
		}
		return candidates[i].item < candidates[j].item
	})

	result := make([]string, len(candidates))
	for i, entry := range candidates {
		result[i] = entry.item
	}
	return result
}

// Reset clears all tracked entries and resets the stream count.
func (l *LossyCounting) Reset() {
	for _, entry := range l.entries {
		l.putEntry(entry)
	}
	clear(l.entries)
	l.n = 0
}

// L1 returns the L1 norm of the data stream.
func (l *LossyCounting) L1() uint64 {
	return uint64(l.n)
}

// Space returns the memory footprint of the Lossy Counting tracker in bytes.
func (l *LossyCounting) Space() uint64 {
	space := uint64(unsafe.Sizeof(*l))

	// Approximate memory of entries map structure
	space += uint64(len(l.entries)) * (uint64(unsafe.Sizeof(Entry{})) + 32)
	for k := range l.entries {
		space += uint64(len(k))
	}

	// Entry pool overhead
	space += uint64(cap(l.entryPool)) * 8
	for _, entry := range l.entryPool {
		space += uint64(unsafe.Sizeof(*entry))
		space += uint64(len(entry.item))
	}

	return space
}

// Helper: sweeps the entire entries map and evicts nodes that don't satisfy the error bound constraint.
func (l *LossyCounting) sweep(currentBucket int64) {
	for k, entry := range l.entries {
		if entry.count+entry.maxError <= currentBucket {
			delete(l.entries, k)
			l.putEntry(entry)
		}
	}
}

func (l *LossyCounting) getEntry(item string, count int64, maxError int64) *Entry {
	if len(l.entryPool) > 0 {
		idx := len(l.entryPool) - 1
		entry := l.entryPool[idx]
		l.entryPool = l.entryPool[:idx]
		entry.item = item
		entry.count = count
		entry.maxError = maxError
		return entry
	}
	return &Entry{
		item:     item,
		count:    count,
		maxError: maxError,
	}
}

func (l *LossyCounting) putEntry(entry *Entry) {
	entry.item = "" // Clear reference to avoid keeping string bytes alive
	l.entryPool = append(l.entryPool, entry)
}
