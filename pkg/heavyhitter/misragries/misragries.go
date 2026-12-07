//
// misragries.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Grounded in: "Finding Repeated Elements" (Misra & Gries, 1982)
//
// Distributed under terms of the MIT license.
//

package misragries

import (
	"errors"
	"unsafe"
)

// MisraGries implements the heavyhitter.HeavyHitter interface using the Misra-Gries (Frequent) algorithm.
type MisraGries struct {
	k        int
	counters map[string]int64
	l1       uint64
}

// New creates a new MisraGries tracker with capacity k.
// Tracks up to k-1 items simultaneously.
func New(k int) (*MisraGries, error) {
	if k <= 1 {
		return nil, errors.New("k must be greater than 1")
	}
	return &MisraGries{
		k:        k,
		counters: make(map[string]int64, k),
	}, nil
}

// Update registers the arrival of an item with a given frequency count.
func (m *MisraGries) Update(item string, count int64) {
	if count <= 0 {
		return
	}
	m.l1 += uint64(count)

	// Case 1: Item is already tracked
	if _, exists := m.counters[item]; exists {
		m.counters[item] += count
		return
	}

	// Case 2: Free capacity remains in tracker (capacity is k - 1)
	if len(m.counters) < m.k-1 {
		m.counters[item] = count
		return
	}

	// Case 3: Tracker is full. Decrement all counters.
	// In Misra-Gries, when count is > 1 we decrement by count, but to prevent
	// immediate sweeping of all elements we do standard subtraction of 'count' from all elements.
	// If a counter falls below 0, it is deleted.
	for k, val := range m.counters {
		newVal := val - count
		if newVal <= 0 {
			delete(m.counters, k)
		} else {
			m.counters[k] = newVal
		}
	}
}

// Query returns the current Top-K heavy hitters candidate list.
func (m *MisraGries) Query() []string {
	candidates := make([]string, 0, len(m.counters))

	for item := range m.counters {
		candidates = append(candidates, item)
	}

	return candidates
}

// L1 returns the L1 norm of the data.
func (m *MisraGries) L1() uint64 {
	return m.l1
}

// Reset clears all counters in the tracker.
func (m *MisraGries) Reset() {
	clear(m.counters)
	m.l1 = 0
}

// Space returns the memory footprint of the Misra-Gries tracker in bytes.
func (m *MisraGries) Space() uint64 {
	space := uint64(unsafe.Sizeof(*m))

	// Map overhead estimation
	space += uint64(len(m.counters)) * 48 // Approx overhead per map entry

	return space
}
