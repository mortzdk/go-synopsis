//
// wavingsketch.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// A WavingSketch implementation for frequency estimation.
//
// Distributed under terms of the MIT license.
//

package wavingsketch

import (
	"errors"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// cell is one slot in a bucket's Heavy Part: a tracked candidate item and
// its accumulated frequency. Two plain int64 fields keep this at 16 bytes
// (no trailing padding); the per-slot "flag" from the paper - whether a
// cell was inserted while the Heavy Part still had room ("confirmed", true)
// or arrived later by replacing the smallest-frequency cell (false) - is
// tracked separately in Sketch.confirmed so it doesn't force Item/Freq onto
// a padded 24-byte boundary.
type cell struct {
	Item int64
	Freq int64
}

// Sketch represents a WavingSketch for frequency estimation.
//
// Grounded in: "WavingSketch: An Unbiased and Generic Sketch for Finding
// Top-k Items in Data Streams" (Li, Li, Xu, Jiang, Yang, Cui, Dai & Zhang,
// KDD 2020), Algorithm 1 (Appendix A). The sketch is a single array of l
// buckets; each bucket has a Heavy Part of up to d cells (a small set of
// tracked candidate items) plus one persistent Waving Counter, shared by
// every item that has ever hashed to that bucket and is not currently
// tracked in its Heavy Part. The Waving Counter is never reset: it
// accumulates the signed contribution of untracked items, and - crucially -
// a confirmed item's full mass is folded back into it at the moment that
// item is evicted from the Heavy Part. This persistence (not a per-
// replacement reset) is what gives the sketch its unbiased point-query
// guarantee even for items no longer tracked in any Heavy Part.
type Sketch struct {
	l         int64       // number of buckets
	d         int64       // cells per bucket's Heavy Part
	cells     []cell      // flat array of l*d cells; bucket i owns cells[i*d:(i+1)*d]
	confirmed []bool      // flat array of l*d flags, parallel to cells; confirmed[i*d+j] is cells[i*d+j].Confirmed
	used      []int64     // number of cells[i*d:(i+1)*d] currently occupied, per bucket
	counters  []int64     // the persistent Waving Counter, per bucket
	hash      uhash.Uhash // the universal hash engine
	hashData  []byte      // pre-serialized seed data: [0:hSize) for Hash, [hSize:2*hSize) for Sign
	hSize     int64       // size of one half of hashData
}

// New creates a new WavingSketch with l buckets and d cells per bucket's
// Heavy Part.
func New(h uhash.Uhash, l int64, d int64) (*Sketch, error) {
	if l <= 0 {
		return nil, errors.New("l (number of buckets) must be greater than 0")
	}
	if d <= 0 {
		return nil, errors.New("d (Heavy Part size) must be greater than 0")
	}
	if h == nil {
		return nil, errors.New("hash function cannot be nil")
	}

	m := uhash.Uint64ToM(l)

	// Config hash function for l bins
	h.SetBins(l)
	h.SetM(m)

	data := h.Gen()
	o := int64(len(data))

	s := &Sketch{
		l:         l,
		d:         d,
		cells:     make([]cell, l*d),
		confirmed: make([]bool, l*d),
		used:      make([]int64, l),
		counters:  make([]int64, l),
		hash:      h,
		hSize:     o,
		hashData:  make([]byte, o*2),
	}

	copy(s.hashData[:o], data)
	copy(s.hashData[o:], h.Gen())

	return s, nil
}

// Update registers the arrival of an item with a given (possibly negative,
// turnstile) frequency delta, per Algorithm 1.
func (s *Sketch) Update(item int64, count int64) {
	if count == 0 {
		return
	}

	hData := s.hashData
	hSize := s.hSize
	hash := s.hash
	d := s.d

	idx := hash.Hash(hData[:hSize], item)
	sign := int64(hash.Sign(hData[hSize:], item))

	base := idx * d
	cells := s.cells[base : base+d]
	conf := s.confirmed[base : base+d]
	n := s.used[idx]

	// Case 1 (lines 2-5): item already tracked in the Heavy Part.
	for i := int64(0); i < n; i++ {
		if cells[i].Item == item {
			cells[i].Freq += count
			if !conf[i] {
				s.counters[idx] += sign * count
			}
			return
		}
	}

	// Case 2 (lines 6-7): not tracked, but the Heavy Part still has room.
	if n < d {
		cells[n] = cell{Item: item, Freq: count}
		conf[n] = true
		s.used[idx] = n + 1
		return
	}

	// Case 3 (lines 8-16): not tracked, Heavy Part full.
	fhatOld := s.counters[idx] * sign // line 1, using the counter before this event
	s.counters[idx] += sign * count   // line 9, always fold this arrival in

	minIdx := int64(0)
	for i := int64(1); i < d; i++ {
		if cells[i].Freq < cells[minIdx].Freq {
			minIdx = i
		}
	}
	minFreq := cells[minIdx].Freq

	if fhatOld >= minFreq { // line 12
		if conf[minIdx] {
			// lines 13-14: fold the evicted item's own mass back in, signed
			// by its own sign, not this arrival's.
			evictedSign := int64(hash.Sign(hData[hSize:], cells[minIdx].Item))
			s.counters[idx] += minFreq * evictedSign
		}
		// line 15
		cells[minIdx] = cell{Item: item, Freq: fhatOld + count}
		conf[minIdx] = false
	}
}

// Point performs a point query and returns an estimate of item's frequency:
// its tracked value if it is in its bucket's Heavy Part, otherwise the
// bucket's Waving Counter projected through item's sign.
func (s *Sketch) Point(item int64) int64 {
	hData := s.hashData
	hSize := s.hSize
	hash := s.hash
	d := s.d

	idx := hash.Hash(hData[:hSize], item)

	base := idx * d
	cells := s.cells[base : base+d]
	n := s.used[idx]

	for i := int64(0); i < n; i++ {
		if cells[i].Item == item {
			return cells[i].Freq
		}
	}

	sign := int64(hash.Sign(hData[hSize:], item))
	return s.counters[idx] * sign
}

// RangeSum performs a naive range sum query on the sketch.
func (s *Sketch) RangeSum(l int64, r int64) int64 {
	var (
		sum int64
		i   int64
	)

	for i = l; i <= r; i++ {
		sum += s.Point(i)
	}

	return sum
}

// Reset resets the sketch to its original state.
func (s *Sketch) Reset() {
	for i := range s.cells {
		s.cells[i] = cell{}
	}
	for i := range s.confirmed {
		s.confirmed[i] = false
	}
	for i := range s.used {
		s.used[i] = 0
	}
	for i := range s.counters {
		s.counters[i] = 0
	}
	s.hash.Reset()
}

// Space returns the memory footprint of the WavingSketch in bytes.
func (s *Sketch) Space() uint64 {
	space := uint64(unsafe.Sizeof(*s))
	space += uint64(cap(s.cells)) * uint64(unsafe.Sizeof(cell{}))
	space += uint64(cap(s.confirmed)) // bool is 1 byte
	space += uint64(cap(s.used)) * 8
	space += uint64(cap(s.counters)) * 8
	space += uint64(cap(s.hashData))
	if s.hash != nil {
		space += s.hash.Space()
	}
	return space
}
