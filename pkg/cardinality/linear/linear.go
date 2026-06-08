//
// linear.go
//
// Linear Counting cardinality estimator.
// Grounded in: "A Linear-Time Scheme for Version Reconstruction" / "A Linear-Time Scheme for Estimating High Cardinalities" (Whang et al., 1990)
//
// Distributed under terms of the MIT license.
//

package linear

import (
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/cardinality"
)

// Sketch implements the cardinality.Estimator interface using the Linear Counting algorithm and the bitvector package.
type Sketch struct {
	m    uint64                 // Number of bits in the filter
	bv   *wordvector.Wordvector // Bitvector implementation
	ones uint64                 // Count of set bits
}

var _ cardinality.Estimator = (*Sketch)(nil)

// New creates a new Linear Counting estimator with the given bit-vector size.
// For example, m = 65536 bits (8 KB) can estimate up to ~10^5 distinct items.
func New(m uint64) *Sketch {
	if m == 0 {
		m = 65536
	}
	return &Sketch{
		m:  m,
		bv: wordvector.New(m),
	}
}

// Add adds a uint64 element to the estimator.
func (s *Sketch) Add(item uint64) {
	h := cardinality.HashUint64(item)
	s.addHash(h)
}

// AddBytes adds a byte slice element to the estimator.
func (s *Sketch) AddBytes(item []byte) {
	h := cardinality.HashUint64(cardinality.HashBytes(item))
	s.addHash(h)
}

func (s *Sketch) addHash(h uint64) {
	idx := h % s.m
	val, err := s.bv.Uint64(idx, 1)
	if err == nil && val == 0 {
		_, _ = s.bv.SetUint64(idx, 1, 1)
		s.ones++
	}
}

// Estimate returns the estimated cardinality.
func (s *Sketch) Estimate() uint64 {
	zeros := s.m - s.ones
	if zeros == 0 {
		// Saturated; return a reasonable theoretical bound or m
		return s.m
	}
	v := float64(zeros) / float64(s.m)
	return uint64(math.Round(-float64(s.m) * math.Log(v)))
}

// Reset clears the estimator's bitvector.
func (s *Sketch) Reset() {
	s.bv = wordvector.New(s.m)
	s.ones = 0
}

// Space returns the memory footprint of the estimator in bytes.
func (s *Sketch) Space() uint64 {
	return uint64(unsafe.Sizeof(*s)) + s.bv.Space()
}
