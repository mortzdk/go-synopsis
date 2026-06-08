//
// fm.go
//
// Flajolet-Martin (FM) cardinality estimator with Stochastic Averaging (PCSA).
// Grounded in: "Probabilistic Counting Algorithms for Data Base Applications" (Flajolet & Martin, 1985)
//
// Distributed under terms of the MIT license.
//

package fm

import (
	"errors"
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/cardinality"
)

// Sketch implements the cardinality.Estimator interface using the Flajolet-Martin (FM) algorithm and the bitvector package.
type Sketch struct {
	p  uint8                  // Precision (number of bits used for bitmap index)
	m  uint32                 // Number of bitmaps (2^p)
	bv *wordvector.Wordvector // 2D matrix of bitmaps mapped onto a 1D bitvector of size m * 64
}

var _ cardinality.Estimator = (*Sketch)(nil)

// New creates a new FM-Sketch estimator.
// p must be in the range [4, 16] (corresponding to 16 to 65536 bitmaps).
func New(p uint8) (*Sketch, error) {
	if p < 4 || p > 16 {
		return nil, errors.New("precision p must be between 4 and 16 inclusive")
	}

	m := uint32(1) << p
	return &Sketch{
		p:  p,
		m:  m,
		bv: wordvector.New(uint64(m) * 64),
	}, nil
}

// Add adds a uint64 element to the estimator.
func (s *Sketch) Add(item uint64) {
	h := cardinality.HashUint64(item)

	// Use top p bits for bitmap index selection
	idx := h >> (64 - s.p)

	// Remaining bits are checked for trailing zeros
	rest := h | (1 << (64 - s.p)) // Ensure we terminate search within the remaining bits
	tz := bits.TrailingZeros64(rest)

	if tz < 64 {
		offset := uint64(idx)*64 + uint64(tz)
		_, _ = s.bv.SetUint64(offset, 1, 1)
	}
}

// AddBytes adds a byte slice element to the estimator.
func (s *Sketch) AddBytes(item []byte) {
	s.Add(cardinality.HashBytes(item))
}

// Estimate returns the estimated cardinality of unique elements.
func (s *Sketch) Estimate() uint64 {
	var sumR float64
	var activeBitmaps int

	for i := uint32(0); i < s.m; i++ {
		// Read the 64-bit bitmap chunk
		bm, err := s.bv.Uint64(uint64(i)*64, 64)
		if err == nil {
			r := bits.TrailingZeros64(^bm)
			sumR += float64(r)
			if bm > 0 {
				activeBitmaps++
			}
		}
	}

	if activeBitmaps == 0 {
		return 0
	}

	// Average lowest zero bit position
	avgR := sumR / float64(s.m)

	// Estimate = m * 2^avgR / phi, where phi = 0.77351
	rawEstimate := float64(s.m) * math.Pow(2.0, avgR) / 0.77351
	return uint64(math.Round(rawEstimate))
}

// Reset clears the estimator bitmaps.
func (s *Sketch) Reset() {
	s.bv = wordvector.New(uint64(s.m) * 64)
}

// Space returns the memory footprint of the estimator in bytes.
func (s *Sketch) Space() uint64 {
	return uint64(unsafe.Sizeof(*s)) + s.bv.Space()
}
