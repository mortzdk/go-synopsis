//
// hyperbitbit.go
//
// HyperBitBit cardinality estimator.
// Grounded in: "Cardinals of the Stream" (Robert Sedgewick, 2013)
//
// Distributed under terms of the MIT license.
//

package hyperbitbit

import (
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/cardinality"
)

// Sketch implements the cardinality.Estimator interface using the HyperBitBit algorithm.
type Sketch struct {
	sketch  uint64 // Primary 64-bit sketch
	sketch2 uint64 // Secondary 64-bit sketch
	lgN     uint8  // Threshold level
}

var _ cardinality.Estimator = (*Sketch)(nil)

// New creates a new HyperBitBit estimator.
func New() *Sketch {
	return &Sketch{
		sketch:  0,
		sketch2: 0,
		lgN:     0,
	}
}

// Add adds a uint64 element to the estimator.
func (s *Sketch) Add(item uint64) {
	h := cardinality.HashUint64(item)
	idx := h & 63 // Map to index 0..63 using lowest 6 bits

	// Use leading zeros of the most significant bits (independent of lowest 6 bits)
	lz := bits.LeadingZeros64(h)

	if lz > int(s.lgN) {
		s.sketch |= uint64(1) << idx
	}
	if lz > int(s.lgN)+1 {
		s.sketch2 |= uint64(1) << idx
	}

	// When density gets high (> 31/64), slide the threshold window
	ones := bits.OnesCount64(s.sketch)
	if ones > 31 {
		s.sketch = s.sketch2
		s.sketch2 = 0
		s.lgN++
	}
}

// AddBytes adds a byte slice element to the estimator.
func (s *Sketch) AddBytes(item []byte) {
	s.Add(cardinality.HashBytes(item))
}

// Estimate returns the estimated cardinality of unique elements.
func (s *Sketch) Estimate() uint64 {
	ones := bits.OnesCount64(s.sketch)
	if ones == 0 {
		return 0
	}

	// For low cardinality (lgN == 0), use standard Linear Counting
	if s.lgN == 0 {
		beta := float64(64-ones) / 64.0
		if ones < 64 {
			return uint64(math.Round(-64.0 * math.Log(beta)))
		}
		return 64
	}

	// Official HyperBitBit estimate formula: 2^(lgN + 5.4 + ones/32.0)
	rawEstimate := math.Pow(2.0, float64(s.lgN)+5.4+float64(ones)/32.0)
	return uint64(math.Round(rawEstimate))
}

// Reset clears the estimator registers.
func (s *Sketch) Reset() {
	s.sketch = 0
	s.sketch2 = 0
	s.lgN = 0
}

// Space returns the memory footprint of the estimator in bytes.
func (s *Sketch) Space() uint64 {
	return uint64(unsafe.Sizeof(*s))
}
