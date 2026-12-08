//
// adaptive.go
//
// Adaptive Counting cardinality estimator.
// Grounded in: "Fast and Accurate Traffic Matrix Measurement Using Adaptive Cardinality Counting" (Cai, Pan, Kwok & Hwang, 2005)
//
// Distributed under terms of the MIT license.
//

package adaptive

import (
	"errors"
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/cardinality"
)

// Sketch implements the cardinality.Estimator interface using the Adaptive Counting algorithm.
type Sketch struct {
	p         uint8   // Precision (number of bits used for register index)
	m         uint32  // Number of registers (2^p)
	registers []uint8 // Registers tracking max leading zeros
	alpha     float64 // Durand-Flajolet LogLog constant
	beta0     float64 // Switching threshold (typically ~0.051)
}

var _ cardinality.Estimator = (*Sketch)(nil)

// New creates a new Adaptive Counting estimator.
// p must be in the range [4, 16] (corresponding to 16 to 65536 registers).
func New(p uint8) (*Sketch, error) {
	if p < 4 || p > 16 {
		return nil, errors.New("precision p must be between 4 and 16 inclusive")
	}

	m := uint32(1) << p
	// Durand-Flajolet constant alpha_m
	alpha := 0.39701
	// Cai et al. switching threshold beta0
	beta0 := 0.0512

	return &Sketch{
		p:         p,
		m:         m,
		registers: make([]uint8, m),
		alpha:     alpha,
		beta0:     beta0,
	}, nil
}

// Add adds a uint64 element to the estimator.
func (s *Sketch) Add(item uint64) {
	h := cardinality.HashUint64(item)

	// Use top p bits for register index selection
	idx := h >> (64 - s.p)

	// Rest of the bits are checked for leading zeros. w only has 64-s.p
	// bits of real entropy (the low s.p bits are structural zero padding
	// from the shift above), so the leading-zero count must be capped at
	// 64-s.p before adding 1 - otherwise an all-zero (64-s.p)-bit suffix
	// (made more likely by, e.g., item 0 before HashUint64 was hardened)
	// reports lz=65, silently inflating this register's contribution to
	// the arithmetic-mean estimate beyond what the real entropy supports.
	w := h << s.p
	lz := uint8(bits.LeadingZeros64(w))
	if maxRun := uint8(64) - s.p; lz > maxRun {
		lz = maxRun
	}
	lz++

	if lz > s.registers[idx] {
		s.registers[idx] = lz
	}
}

// AddBytes adds a byte slice element to the estimator.
func (s *Sketch) AddBytes(item []byte) {
	s.Add(cardinality.HashBytes(item))
}

// Estimate returns the estimated cardinality of unique elements.
func (s *Sketch) Estimate() uint64 {
	var sum float64
	var zeros uint32

	for _, val := range s.registers {
		sum += float64(val)
		if val == 0 {
			zeros++
		}
	}

	if zeros == s.m {
		return 0
	}

	// Calculate empty register ratio
	beta := float64(zeros) / float64(s.m)

	// Switch estimation method based on the empty register ratio threshold
	if beta > s.beta0 {
		// Linear Counting Estimation
		return uint64(math.Round(-float64(s.m) * math.Log(beta)))
	}

	// LogLog Estimation
	avg := sum / float64(s.m)
	rawEstimate := s.alpha * float64(s.m) * math.Exp2(avg)
	return uint64(math.Round(rawEstimate))
}

// Reset clears the estimator registers.
func (s *Sketch) Reset() {
	for i := range s.registers {
		s.registers[i] = 0
	}
}

// Space returns the memory footprint of the estimator in bytes.
func (s *Sketch) Space() uint64 {
	return uint64(unsafe.Sizeof(*s)) + uint64(len(s.registers))
}
