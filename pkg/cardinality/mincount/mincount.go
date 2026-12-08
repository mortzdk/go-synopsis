//
// mincount.go
//
// MinCount cardinality estimator.
// Grounded in: "Order statistics and estimating cardinalities of massive data sets" (Giroire, 2005)
//
// Distributed under terms of the MIT license.
//

package mincount

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/cardinality"
)

// Sketch implements the cardinality.Estimator interface using Giroire's MinCount algorithm.
type Sketch struct {
	k     int                 // Order statistic target (size of the heap tracking smallest hashes)
	heap  []float64           // Max-heap of the k smallest normalized hash values
	heapH []uint64            // Raw hash backing each heap slot, same index as heap, kept in lockstep by every swap
	seen  map[uint64]struct{} // Mirrors the raw hashes currently in the heap, for O(1) duplicate detection
	count int                 // Current count of elements in the heap
}

var _ cardinality.Estimator = (*Sketch)(nil)

// New creates a new MinCount estimator tracking the k smallest hashes.
// k must be greater than or equal to 2 (larger k means higher accuracy but more space).
func New(k int) (*Sketch, error) {
	if k < 2 {
		return nil, errors.New("k must be greater than or equal to 2")
	}

	return &Sketch{
		k:     k,
		heap:  make([]float64, k),
		heapH: make([]uint64, k),
		seen:  make(map[uint64]struct{}, k),
	}, nil
}

// Add adds a uint64 element to the estimator.
func (s *Sketch) Add(item uint64) {
	h := cardinality.HashUint64(item)

	// Normalize to a float64 in (0, 1]
	val := float64(h) / 18446744073709551615.0
	if val == 0 {
		val = 1e-15
	}

	s.addFloat(h, val)
}

// AddBytes adds a byte slice element to the estimator.
func (s *Sketch) AddBytes(item []byte) {
	s.Add(cardinality.HashBytes(item))
}

func (s *Sketch) addFloat(h uint64, u float64) {
	if s.count >= s.k && u >= s.heap[0] {
		return
	}

	// Duplicate detection is O(1) average: s.seen mirrors exactly the raw
	// hashes currently held in the heap (bounded at k entries, so this
	// never grows beyond the sketch's own O(k) space budget), updated in
	// lockstep with every heap insert/evict/swap below.
	if _, dup := s.seen[h]; dup {
		return
	}

	if s.count < s.k {
		// Insert into heap
		s.heap[s.count] = u
		s.heapH[s.count] = h
		s.seen[h] = struct{}{}
		s.count++
		s.upHeap(s.count - 1)
	} else {
		// Replace max element
		delete(s.seen, s.heapH[0])
		s.heap[0] = u
		s.heapH[0] = h
		s.seen[h] = struct{}{}
		s.downHeap(0)
	}
}

func (s *Sketch) upHeap(idx int) {
	for idx > 0 {
		parent := (idx - 1) / 2
		if s.heap[idx] > s.heap[parent] {
			s.heap[idx], s.heap[parent] = s.heap[parent], s.heap[idx]
			s.heapH[idx], s.heapH[parent] = s.heapH[parent], s.heapH[idx]
			idx = parent
		} else {
			break
		}
	}
}

func (s *Sketch) downHeap(idx int) {
	for {
		left := 2*idx + 1
		right := 2*idx + 2
		largest := idx

		if left < s.count && s.heap[left] > s.heap[largest] {
			largest = left
		}
		if right < s.count && s.heap[right] > s.heap[largest] {
			largest = right
		}

		if largest != idx {
			s.heap[idx], s.heap[largest] = s.heap[largest], s.heap[idx]
			s.heapH[idx], s.heapH[largest] = s.heapH[largest], s.heapH[idx]
			idx = largest
		} else {
			break
		}
	}
}

// Estimate returns the estimated cardinality.
func (s *Sketch) Estimate() uint64 {
	if s.count < s.k {
		// If we haven't filled the heap, the exact unique count is just the heap size
		return uint64(s.count)
	}

	// For k smallest hashes, standard estimate is (k-1) / u_{(k)}
	uK := s.heap[0]
	return uint64(math.Round(float64(s.k-1) / uK))
}

// Reset clears the estimator.
func (s *Sketch) Reset() {
	s.count = 0
	clear(s.seen)
}

// Space returns the memory footprint of the estimator in bytes.
func (s *Sketch) Space() uint64 {
	// seen holds at most k entries (uint64 key + empty-struct value); approximate
	// its backing-array cost at 8 bytes/entry, matching heapH's own uint64 cost.
	return uint64(unsafe.Sizeof(*s)) + uint64(len(s.heap))*8 + uint64(len(s.heapH))*8 + uint64(s.k)*8
}
