//
// hyperloglogplusplus.go
//
// HyperLogLog++ cardinality estimator.
// Grounded in: "HyperLogLog in Practice: Algorithmic Engineering of a State
// of The Art Cardinality Estimation Algorithm" (Heule, Nunkesser, Hall, EDBT
// 2013), the practical successor to pkg/cardinality/hyperloglog's plain
// HyperLogLog (Flajolet et al. 2007).
//
// Two of the paper's three improvements are implemented here:
//
//  1. Empirical bias correction (Section 5.2): the raw harmonic-mean
//     estimate is corrected via 6-nearest-neighbor interpolation over the
//     paper's own published (rawEstimate, bias) data points (biasdata.go),
//     rather than pkg/cardinality/hyperloglog's simple "linear counting
//     below 2.5m" rule. Below an empirically-determined, precision-specific
//     threshold (thresholdData), LinearCounting is used instead, exactly as
//     in the paper's final "HllFinal" procedure.
//  2. Sparse representation (Section 5.3): at low cardinality, registers are
//     stored as a sorted, deduplicated list of (index, rho) pairs instead of
//     a dense m-length array, permanently converting to the dense array once
//     the list grows past a quarter of the dense size.
//
// The paper's third refinement - a higher sparse-mode precision p' with a
// varint+difference-encoded byte stream (Sections 5.3.1-5.3.2) - exists
// specifically to let two sketches built at different precisions be merged.
// cardinality.Estimator has no Merge method (confirmed: Add, AddBytes,
// Estimate, Reset, Space only), so there is nothing here that could use
// that extra precision; this sparse representation instead stores (index,
// rho) pairs at the same precision p the dense mode would use, which is
// the part of Section 5.3 that still applies without a merge operation.
// The 64-bit-hash improvement (Section 3) is also not a change here:
// pkg/cardinality/hyperloglog already hashes to the full 64-bit space via
// cardinality.HashUint64/HashBytes, so the 32-bit collision issue the paper
// describes does not apply to either implementation.
//
// Distributed under terms of the MIT license.
//

package hyperloglogplusplus

import (
	"errors"
	"math"
	"math/bits"
	"slices"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/cardinality"
)

// sparseFlushThreshold is how many pending (unsorted) entries accumulate in
// sparseTemp before being merged into the sorted, deduplicated sparseList.
const sparseFlushThreshold = 128

// Sketch implements the cardinality.Estimator interface using the
// HyperLogLog++ algorithm.
type Sketch struct {
	p     uint8   // Precision (number of bits used for register index)
	m     uint32  // Number of registers (2^p)
	alpha float64 // Bias correction constant alpha_m (same as classic HLL)

	isSparse   bool
	sparseList []uint32 // sorted, deduplicated (idx<<6 | rho) entries
	sparseTemp []uint32 // unsorted staging buffer, merged once it grows large

	registers []uint8 // dense registers, nil while isSparse
}

var _ cardinality.Estimator = (*Sketch)(nil)

// New creates a new HyperLogLog++ estimator with the given precision p.
// p must be in the range [4, 16] (corresponding to 16 to 65536 registers),
// matching pkg/cardinality/hyperloglog's supported range and this package's
// embedded bias-correction data (biasdata.go).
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
		p:        p,
		m:        m,
		alpha:    alpha,
		isSparse: true,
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
	idx := uint32(h >> (64 - s.p))
	w := h << s.p
	// w only has 64-s.p bits of real entropy (the low s.p bits are
	// structural zero padding from the shift above), so
	// bits.LeadingZeros64(w) must be capped at 64-s.p before adding 1 -
	// otherwise an all-zero (64-s.p)-bit suffix gives rho=65, which
	// corrupts two independent things downstream: in dense mode it
	// overflows uint64(1)<<rho to 0, poisoning Estimate's harmonic sum to
	// +Inf; in sparse mode, rho is packed into a fixed 6-bit field
	// (idx<<6)|rho, and 65 (0b1000001) has its 7th bit collide with idx's
	// own low bit, silently corrupting the stored index too. Capped,
	// rho's maximum is 64-s.p+1 (<=61 for the supported p range), which
	// fits the 6-bit field cleanly.
	rho := uint8(bits.LeadingZeros64(w))
	if maxRun := uint8(64) - s.p; rho > maxRun {
		rho = maxRun
	}
	rho++

	if s.isSparse {
		s.sparseTemp = append(s.sparseTemp, (idx<<6)|uint32(rho))
		if len(s.sparseTemp) >= sparseFlushThreshold {
			s.flushSparse()
		}
		return
	}

	if rho > s.registers[idx] {
		s.registers[idx] = rho
	}
}

// flushSparse merges sparseTemp into the sorted, deduplicated sparseList
// (keeping the maximum rho per index), then converts to the dense
// representation if the list has grown past a quarter of the dense array's
// size - the point at which the sparse list no longer saves memory relative
// to the simplicity of the dense array, and past which the paper's own
// error curves show bias correction (which requires the dense path) is
// needed anyway.
func (s *Sketch) flushSparse() {
	if len(s.sparseTemp) == 0 {
		return
	}

	// Entries are packed as (idx<<6)|rho with rho always in [0,63], so a
	// plain ascending sort of the raw uint32 values is bit-for-bit
	// equivalent to sorting by (idx, rho) lexicographically - the merge
	// below only cares about idx order and recomputes the max rho per idx
	// group regardless of rho sub-order. slices.Sort avoids sort.Slice's
	// reflection-based closure overhead.
	slices.Sort(s.sparseTemp)

	merged := make([]uint32, 0, len(s.sparseList)+len(s.sparseTemp))
	i, j := 0, 0
	for i < len(s.sparseList) || j < len(s.sparseTemp) {
		var cur uint32
		switch {
		case i >= len(s.sparseList):
			cur = s.sparseTemp[j]
			j++
		case j >= len(s.sparseTemp):
			cur = s.sparseList[i]
			i++
		case (s.sparseList[i] >> 6) <= (s.sparseTemp[j] >> 6):
			cur = s.sparseList[i]
			i++
		default:
			cur = s.sparseTemp[j]
			j++
		}

		idx := cur >> 6
		if len(merged) > 0 && merged[len(merged)-1]>>6 == idx {
			// Same index as the last kept entry: keep whichever rho is larger.
			if cur&0x3f > merged[len(merged)-1]&0x3f {
				merged[len(merged)-1] = cur
			}
			continue
		}
		merged = append(merged, cur)
	}

	s.sparseList = merged
	s.sparseTemp = s.sparseTemp[:0]

	if uint32(len(s.sparseList)) > s.m/4 {
		s.convertToDense()
	}
}

// convertToDense materializes the dense register array from the sparse
// list and permanently switches out of sparse mode - matching the paper's
// behavior, this conversion is one-way.
func (s *Sketch) convertToDense() {
	s.registers = make([]uint8, s.m)
	for _, entry := range s.sparseList {
		idx := entry >> 6
		rho := uint8(entry & 0x3f)
		if rho > s.registers[idx] {
			s.registers[idx] = rho
		}
	}
	s.isSparse = false
	s.sparseList = nil
	s.sparseTemp = nil
}

// linearCounting is the standard Flajolet et al. small-range estimator,
// shared by both the sparse path and the dense path's below-threshold case.
func linearCounting(m uint32, zeros uint32) float64 {
	if zeros == 0 {
		// No empty registers left: linear counting is undefined (the
		// logarithm would diverge). Every sparse-mode caller guarantees
		// zeros > 0 by converting to dense well before the list could
		// cover all m registers (see convertToDense's m/4 threshold);
		// this only guards the dense below-threshold case.
		return float64(m)
	}
	return float64(m) * math.Log(float64(m)/float64(zeros))
}

// estimateBias returns the empirically-interpolated bias for a given raw
// estimate at this sketch's precision, via 6-nearest-neighbor interpolation
// over the paper's published (rawEstimate, bias) data points - exactly the
// procedure described in Section 5.2 ("Empirical Bias Correction").
func estimateBias(rawEstimate float64, p uint8) float64 {
	estimates := rawEstimateData[p-4]
	biases := biasData[p-4]

	// Track the k smallest distances seen so far (and their indices) in a
	// fixed-size, stack-allocated, ascending-sorted window - a running
	// top-k via tiny insertion sort. This selects the same 6 nearest
	// neighbors as a full sort-then-take-6 would, with zero heap
	// allocation and no reflection-based sort.
	const k = 6
	var dist [k]float64
	var idx [k]int
	n := 0

	for i, e := range estimates {
		d := rawEstimate - e
		if d < 0 {
			d = -d
		}

		if n < k {
			j := n
			for j > 0 && dist[j-1] > d {
				dist[j] = dist[j-1]
				idx[j] = idx[j-1]
				j--
			}
			dist[j] = d
			idx[j] = i
			n++
			continue
		}

		if d >= dist[k-1] {
			continue
		}
		j := k - 1
		for j > 0 && dist[j-1] > d {
			dist[j] = dist[j-1]
			idx[j] = idx[j-1]
			j--
		}
		dist[j] = d
		idx[j] = i
	}

	var sum float64
	for i := 0; i < n; i++ {
		sum += biases[idx[i]]
	}
	return sum / float64(n)
}

// Estimate returns the estimated cardinality of unique elements.
//
// KNOWN LIMITATION, not fixed here (deferred, see tasks/lessons.md): while
// isSparse, Estimate calls flushSparse, which merges sparseTemp into
// sparseList in place - a mutation of shared state from a method that looks
// read-only. Concurrent Estimate calls, or an Estimate concurrent with Add,
// race on sparseList/sparseTemp exactly like the scratch-state bugs fixed
// elsewhere in this release (see pkg/heavyhitter/hierarchical and siblings),
// but unlike those, flushSparse's mutation is not incidental, call-scoped
// scratch - it is the sketch's actual, persistent sparse-representation
// cache, so pooling it per-call (this release's fix pattern) does not apply;
// a correct fix needs either a mutex (cost on every Add while sparse, this
// structure's hot path) or a redesign of the sparse/dense transition to not
// require a side-effecting read. Treat concurrent use of one Sketch,
// including Estimate alone from multiple goroutines, as unsafe until that
// design work happens.
func (s *Sketch) Estimate() uint64 {
	if s.isSparse {
		s.flushSparse()
		zeros := s.m - uint32(len(s.sparseList))
		return uint64(math.Round(linearCounting(s.m, zeros)))
	}

	var sum float64
	var zeros uint32
	for _, val := range s.registers {
		sum += 1.0 / float64(uint64(1)<<val)
		if val == 0 {
			zeros++
		}
	}
	rawEstimate := s.alpha * float64(s.m) * float64(s.m) / sum

	threshold := float64(thresholdData[s.p-4])
	if rawEstimate <= threshold {
		return uint64(math.Round(linearCounting(s.m, zeros)))
	}

	biasCorrected := rawEstimate - estimateBias(rawEstimate, s.p)
	if biasCorrected < 0 {
		biasCorrected = 0
	}
	return uint64(math.Round(biasCorrected))
}

// Reset resets the estimator to its initial (sparse, empty) state.
func (s *Sketch) Reset() {
	s.isSparse = true
	s.sparseList = nil
	s.sparseTemp = nil
	s.registers = nil
}

// Space returns the memory footprint of the estimator in bytes.
func (s *Sketch) Space() uint64 {
	base := uint64(unsafe.Sizeof(*s))
	if s.isSparse {
		return base + uint64(len(s.sparseList)+len(s.sparseTemp))*4
	}
	return base + uint64(len(s.registers))
}
