//
// sbf.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// A Spectral Bloom Filter implementation for frequency estimation.
//
// Distributed under terms of the MIT license.
//

package sbf

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Filter represents a Spectral Bloom Filter (SBF) for frequency estimation.
// It maintains a flat array of counters and k independent hash functions.
type Filter struct {
	m        int64       // Size of counter array
	k        int64       // Number of hash functions
	counters []int64     // Flat array of counters
	hash     uhash.Uhash // The universal hash engine
	hSize    int         // Hash seed size per function
	hashData []byte      // Pre-serialized hash data for k functions
}

// New creates a new Spectral Bloom Filter instance.
func New(h uhash.Uhash, m int64, k int64) (*Filter, error) {
	if m <= 0 {
		return nil, errors.New("m must be greater than 0")
	}
	if k <= 0 {
		return nil, errors.New("k must be greater than 0")
	}
	if h == nil {
		return nil, errors.New("hash function cannot be nil")
	}

	// Config hash function to map into the range of the flat array.
	h.SetBins(m)
	h.SetM(uhash.Uint64ToM(m))

	data := h.Gen()
	o := len(data)

	f := &Filter{
		m:        m,
		k:        k,
		counters: make([]int64, m),
		hash:     h,
		hSize:    o,
		hashData: make([]byte, int(k)*o),
	}

	for i := int64(0); i < k; i++ {
		copy(f.hashData[int(i)*o:int(i+1)*o], h.Gen())
	}

	return f, nil
}

// Update increments the counter at the hashed index for each of the k hash functions.
func (f *Filter) Update(item int64, count int64) {
	var (
		i   int64
		idx int64
	)

	hData := f.hashData
	hSize := int64(f.hSize)
	m := f.m
	hash := f.hash
	counters := f.counters

	// Fast power-of-two check and fallback to modulo
	isP2 := (m & (m - 1)) == 0

	for i = 0; i < f.k; i++ {
		hashVal := hash.Hash(hData[i*hSize:(i+1)*hSize], item)
		if isP2 {
			idx = hashVal & (m - 1)
		} else {
			idx = hashVal % m
		}
		counters[idx] += count
	}
}

// Point performs a point query and returns the min-ensemble estimation.
func (f *Filter) Point(item int64) int64 {
	var (
		i        int64
		idx      int64
		estimate int64 = math.MaxInt64
	)

	hData := f.hashData
	hSize := int64(f.hSize)
	m := f.m
	hash := f.hash
	counters := f.counters

	// Fast power-of-two check and fallback to modulo
	isP2 := (m & (m - 1)) == 0

	for i = 0; i < f.k; i++ {
		hashVal := hash.Hash(hData[i*hSize:(i+1)*hSize], item)
		if isP2 {
			idx = hashVal & (m - 1)
		} else {
			idx = hashVal % m
		}
		val := counters[idx]
		if val < estimate {
			estimate = val
		}
	}

	return estimate
}

// RangeSum performs a naive range sum query on the filter.
func (f *Filter) RangeSum(l int64, r int64) int64 {
	var (
		sum int64
		i   int64
	)

	for i = l; i <= r; i++ {
		sum += f.Point(i)
	}

	return sum
}

// Reset resets the filter to its original state.
func (f *Filter) Reset() {
	for i := range f.counters {
		f.counters[i] = 0
	}
	f.hash.Reset()
}

// Space returns the memory footprint of the Spectral Bloom Filter in bytes.
func (f *Filter) Space() uint64 {
	space := uint64(unsafe.Sizeof(*f))
	space += uint64(cap(f.counters)) * 8
	space += uint64(cap(f.hashData))
	if f.hash != nil {
		space += f.hash.Space()
	}
	return space
}
