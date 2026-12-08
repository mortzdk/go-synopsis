//
// hyperbitbit.go
//
// HyperBitBit64 cardinality estimator.
// Grounded in: "Bit-Array-Based Alternatives to HyperLogLog" (Janson, Lumbroso & Sedgewick, AofA 2024), Algorithm 2 (HyperBitBit64)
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

// m is the fixed sketch width in bits, matching Algorithm 2's M = 64 so each
// sketch fits in a single machine word.
const m = 64

// fullThreshold is the "nearly full" trigger from Algorithm 2: increment T
// once sketch0 has more than 0.97*M one-bits (floor(0.97*64) = 62).
const fullThreshold = 62

// tIncrement is the amount T grows by on each threshold crossing (Algorithm
// 2 picks 4 so that the secondary sketch, tracking T+4, is never more than
// ~80% zeros at the crossing point and a third sketch is never needed).
const tIncrement = 4

// Sketch implements the cardinality.Estimator interface using the
// HyperBitBit64 algorithm.
type Sketch struct {
	sketch0 uint64 // Tracks items whose run of trailing 1-bits exceeds T
	sketch1 uint64 // Tracks items whose run of trailing 1-bits exceeds T+4
	t       uint8  // Current threshold, an estimate of lg(N/M)
}

var _ cardinality.Estimator = (*Sketch)(nil)

// New creates a new HyperBitBit64 estimator.
func New() *Sketch {
	return &Sketch{
		sketch0: 0,
		sketch1: 0,
		t:       1,
	}
}

// Add adds a uint64 element to the estimator.
func (s *Sketch) Add(item uint64) {
	h := cardinality.HashUint64(item)

	// Low 6 bits select the index within the 64-bit sketches; the
	// remaining 58 bits are used independently to compute the run length,
	// matching Algorithm 2's hash1/hash2 split.
	k := h & 63
	r := bits.TrailingZeros64(^(h >> 6))

	// The paper's own Algorithm 2 code listing uses a strict "r(x) > T"
	// comparison, but its prose (Section on Algorithm 1/HyperBitT) defines
	// selection as "at least T trailing 1s" with selection probability
	// exactly 2^-T -- i.e. r(x) >= T. The strict form is an off-by-one typo
	// in the listing: it halves the true selection probability relative to
	// what the closed-form estimate 2^T*M*ln(1/beta) assumes, producing a
	// systematic ~40-50% underestimate (confirmed empirically). Using >=
	// here matches the paper's proven probability model.
	if r >= int(s.t) {
		s.sketch0 |= uint64(1) << k
	}
	if r >= int(s.t)+tIncrement {
		s.sketch1 |= uint64(1) << k
	}

	if bits.OnesCount64(s.sketch0) > fullThreshold {
		s.sketch0 = s.sketch1
		s.sketch1 = 0
		s.t += tIncrement
	}
}

// AddBytes adds a byte slice element to the estimator.
func (s *Sketch) AddBytes(item []byte) {
	s.Add(cardinality.HashBytes(item))
}

// Estimate returns the estimated cardinality of unique elements.
func (s *Sketch) Estimate() uint64 {
	ones := bits.OnesCount64(s.sketch0)
	if ones == 0 {
		return 0
	}
	if ones >= m {
		// Unreachable in practice: fullThreshold (0.97*m) always triggers a
		// reset of sketch0 well before it can fill completely.
		ones = m - 1
	}

	// Algorithm 2's closed-form estimate: 2^T * M * ln(1/beta), where beta
	// is the fraction of still-zero bits in sketch0. T (s.t) is a small
	// non-negative integer - it starts at 1 and only ever grows by
	// tIncrement when a run length r (bounded by the 58-bit hash space used
	// to compute it) satisfies r >= T, so T never approaches 64. 2^T is
	// therefore exactly representable via an integer left shift, avoiding
	// the general (and slower) math.Pow for an always-integer exponent.
	beta := 1.0 - float64(ones)/float64(m)
	rawEstimate := float64(uint64(1)<<s.t) * float64(m) * math.Log(1.0/beta)
	return uint64(math.Round(rawEstimate))
}

// Reset clears the estimator registers.
func (s *Sketch) Reset() {
	s.sketch0 = 0
	s.sketch1 = 0
	s.t = 1
}

// Space returns the memory footprint of the estimator in bytes.
func (s *Sketch) Space() uint64 {
	return uint64(unsafe.Sizeof(*s))
}
