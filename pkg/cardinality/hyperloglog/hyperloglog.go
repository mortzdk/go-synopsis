//
// hyperloglog.go
//
// HyperLogLog cardinality estimator.
// Grounded in: "HyperLogLog: the analysis of a near-optimal cardinality estimation algorithm" (Flajolet et al., 2007)
//
// Distributed under terms of the MIT license.
//

package hyperloglog

import (
	"errors"
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/cardinality"
)

// Sketch implements the cardinality.Estimator interface using the HyperLogLog algorithm.
type Sketch struct {
	p         uint8   // Precision (number of bits used for register index)
	m         uint32  // Number of registers (2^p)
	registers []uint8 // Registers tracking max leading zeros
	alpha     float64 // Bias correction constant alpha_m
}

var _ cardinality.Estimator = (*Sketch)(nil)

// New creates a new HyperLogLog estimator with the given precision p.
// p must be in the range [4, 16] (corresponding to 16 to 65536 registers).
func New(p uint8) (*Sketch, error) {
	if p < 4 || p > 16 {
		return nil, errors.New("precision p must be between 4 and 16 inclusive")
	}

	m := uint32(1) << p
	var alpha float64
	switch m {
	case 16:
		alpha = 0.673
	case 32:
		alpha = 0.697
	case 64:
		alpha = 0.709
	default:
		alpha = 0.7213 / (1.0 + 1.079/float64(m))
	}

	return &Sketch{
		p:         p,
		m:         m,
		registers: make([]uint8, m),
		alpha:     alpha,
	}, nil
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
	// Use the first p bits for the register index
	idx := h >> (64 - s.p)

	// Rest of the bits are used to compute the run of leading zeros
	// Clear the index bits
	w := h << s.p
	// w only has 64-s.p bits of real entropy (the low s.p bits are
	// structural zero padding from the shift above, not hash output), so
	// bits.LeadingZeros64(w) must be capped at 64-s.p before adding 1 -
	// otherwise an all-zero (64-s.p)-bit suffix (rare, but routine) reads
	// as 64 leading zeros (the real run plus the padding), giving lz=65,
	// which later overflows uint64(1)<<lz to 0 and poisons Estimate's
	// harmonic sum to +Inf. Capped, lz's maximum is 64-s.p+1, the correct
	// sentinel for "every real entropy bit was zero".
	lz := uint8(bits.LeadingZeros64(w))
	if maxRun := uint8(64) - s.p; lz > maxRun {
		lz = maxRun
	}
	lz++

	if lz > s.registers[idx] {
		s.registers[idx] = lz
	}
}

// Estimate returns the estimated cardinality of unique elements.
func (s *Sketch) Estimate() uint64 {
	var sum float64
	var zeros uint32

	for _, val := range s.registers {
		sum += 1.0 / float64(uint64(1)<<val)
		if val == 0 {
			zeros++
		}
	}

	rawEstimate := s.alpha * float64(s.m) * float64(s.m) / sum

	// Small range correction (Linear Counting fallback)
	if rawEstimate <= 2.5*float64(s.m) {
		if zeros > 0 {
			return uint64(math.Round(float64(s.m) * math.Log(float64(s.m)/float64(zeros))))
		}
	}

	return uint64(math.Round(rawEstimate))
}

// Reset resets all registers to zero.
func (s *Sketch) Reset() {
	for i := range s.registers {
		s.registers[i] = 0
	}
}

// Space returns the memory footprint of the estimator in bytes.
func (s *Sketch) Space() uint64 {
	return uint64(unsafe.Sizeof(*s)) + uint64(len(s.registers))
}
