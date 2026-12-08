//
// count_min_cu_sketch.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// A Count-Min Sketch with Conservative Update implementation
//
// Cash-Register Model only (non-negative updates): Conservative Update's
// "raise only the counters currently at the row minimum" rule has no sound
// inverse for decrements - it cannot be used on a turnstile stream. Use
// pkg/frequency/countmin instead if deletions are required.
//
// Distributed under terms of the MIT license.
//

package countmincu

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/frequency"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Sketch holds the data used to facilitate the Count-Min Sketch with
// Conservative Update algorithm. It has the exact same dimensions, error
// guarantee, and Point/RangeSum/Space behavior as plain Count-Min - only the
// Update rule differs: instead of unconditionally incrementing every row's
// counter, it first finds the current minimum estimate across all rows,
// then raises only the counters currently below that minimum (plus the
// incoming count) up to it, leaving any counter already past that value
// untouched. This strictly reduces (never increases) the sketch's
// overestimation error relative to plain Count-Min on the same stream,
// at no extra space or asymptotic time cost.
type Sketch struct {
	width    int64       // The width of the sketch
	depth    int64       // The depth of the sketch
	matrix   []uint64    // The matrix defined by the width and depth
	epsilon  float64     // The approximation value
	delta    float64     // The accepted error rate
	hash     uhash.Uhash // The hash function
	base     float64     // The base of the logarithm to use
	m        uint8       // The bits used to represent the width of the sketch
	hashData []byte      // Pre-serialized hash data for each row
	hSize    int         // Size of hash data per row
	indices  []int64     // Pre-allocated scratch buffer (length depth), reused by Update to avoid re-hashing or allocating on the second pass
}

// New creates a new Count-Min Sketch with Conservative Update instance.
func New() frequency.Sketch {
	return &Sketch{}
}

// Init initializes the sketch according to error guaranteeing parameters.
// Sizing is identical to plain Count-Min, since Conservative Update only
// changes the update rule, not the dimensions needed for the same (epsilon,
// delta) guarantee.
func (cms *Sketch) Init(h uhash.Uhash, b float64, epsilon float64, delta float64) (err error) {
	var (
		data []byte
		o    int64
		i    int64
		c    float64 = h.Universal()
	)

	if c < 1.0 {
		err = errors.New("the universalty of the hash function must be greater than or equal to 1")
		return
	}

	if b < 2.0 {
		err = errors.New("the base of the logarithm must be greater than or equal to 2")
		return
	}

	if epsilon <= 0.0 || epsilon > 0.5 {
		err = errors.New("epsilon must be greater than 0 and less than or equal to 0.5")
		return
	}

	if delta <= 0.0 || delta > 0.5 {
		err = errors.New("delta must be greater than 0 and less than or equal to 0.5")
		return
	}

	w := int64(math.Ceil((b * c) / epsilon))
	d := int64(math.Ceil(math.Log2(1/delta) / math.Log2(b)))
	m := uhash.Uint64ToM(w)

	// Config hash function
	h.SetBins(w)
	h.SetM(m)

	data = h.Gen()
	o = int64(len(data))

	cms.width = w
	cms.depth = d
	cms.base = b
	cms.epsilon = epsilon
	cms.delta = delta
	cms.matrix = make([]uint64, d*w)
	cms.hash = h
	cms.m = m
	cms.hSize = int(o)
	cms.hashData = make([]byte, d*o)
	cms.indices = make([]int64, d)

	for i = 0; i < d; i++ {
		copy(cms.hashData[i*o:(i+1)*o], h.Gen())
	}

	return
}

// InitFixed initializes the sketch according to an explicit width and depth.
func (cms *Sketch) InitFixed(h uhash.Uhash, b float64, w int64, d int64) (err error) {
	var (
		epsilon float64
		delta   float64
		c       float64 = h.Universal()
	)

	if d <= 0.0 {
		err = errors.New("the depth of the sketch cannot be less than or equal to 0")
		return
	}

	if w <= 0.0 {
		err = errors.New("the width of the sketch cannot be less than or equal to 0")
		return
	}

	if c < 1.0 {
		err = errors.New("the universalty of the hash function must be greater than or equal to 1")
		return
	}

	if b < 2.0 {
		err = errors.New("the base of the logarithm must be greater than or equal to 2")
		return
	}

	epsilon = (b * c) / float64(w)
	delta = math.Pow(b, float64(-d))

	if epsilon > 0.5 {
		err = errors.New("width and base does not create an epsilon less than or equal to 0.5")
		return
	}

	if delta > 0.5 {
		err = errors.New("depth and base does not create a delta less than or equal to 0.5")
		return
	}

	err = cms.Init(h, b, epsilon, delta)
	return
}

// Update registers the arrival of an item with the given count, using the
// Conservative Update rule. Cash-Register model only: count <= 0 is a no-op,
// since this update rule has no sound inverse for decrements (matching the
// convention used by the package's flat Cash-Register trackers, e.g.
// pkg/heavyhitter/spacesaving, misragries, lossycounting).
func (cms *Sketch) Update(i int64, c int64) {
	if c <= 0 {
		return
	}

	matrix := cms.matrix
	width := cms.width
	hash := cms.hash
	depth := cms.depth
	hData := cms.hashData
	hSize := int64(cms.hSize)
	indices := cms.indices

	// First pass: hash every row, remembering each row's column index, and
	// find the current minimum estimate across all rows. minVal starts at
	// the all-ones sentinel (^uint64(0)) so that the very first row's value
	// always becomes the running minimum, letting the loop body use a
	// branchless min() on every iteration instead of special-casing di==0.
	minVal := ^uint64(0)
	hStart := int64(0)
	mStart := int64(0)
	for di := int64(0); di < depth; di++ {
		wi := hash.Hash(hData[hStart:hStart+hSize], i)
		indices[di] = wi
		v := matrix[mStart+wi]
		minVal = min(minVal, v)
		hStart += hSize
		mStart += width
	}

	// Second pass: raise only the counters still below the new minimum up to
	// it; a counter already at or above newMin (because some other item
	// pushed it higher) is left untouched - this is the entire difference
	// from plain Count-Min's unconditional per-row increment. Written with
	// the builtin max() (instead of a branching if) so the compiler can emit
	// a branchless CMOV - the row counters are essentially random relative to
	// newMin, so the data-dependent branch here mispredicts heavily.
	newMin := minVal + uint64(c)
	mStart = 0
	for di := int64(0); di < depth; di++ {
		wi := indices[di]
		idx := mStart + wi
		matrix[idx] = max(matrix[idx], newMin)
		mStart += width
	}
}

// Point performs a point query into the sketch and returns an approximation
// of the value assigned to a given index. Identical to plain Count-Min:
// Conservative Update only changes how counters are written, not how they
// are read (still the minimum across rows).
func (cms *Sketch) Point(i int64) int64 {
	var (
		wi       int64
		estimate uint64
		di       int64
	)

	matrix := cms.matrix
	width := cms.width
	hash := cms.hash
	depth := cms.depth
	hData := cms.hashData
	hSize := int64(cms.hSize)

	wi = hash.Hash(hData[:hSize], i)
	estimate = matrix[wi]

	hStart := hSize
	mStart := width
	for di = 1; di < depth; di++ {
		wi = hash.Hash(hData[hStart:hStart+hSize], i)
		e := matrix[mStart+wi]
		if e < estimate {
			estimate = e
		}
		hStart += hSize
		mStart += width
	}

	return int64(estimate)
}

// AboveThreshold checks that all estimates of the element i is above a certain
// threshold.
func (cms *Sketch) AboveThreshold(i int64, th uint64) bool {
	var (
		wi int64
		di int64
	)

	matrix := cms.matrix
	width := cms.width
	hash := cms.hash
	depth := cms.depth
	hData := cms.hashData
	hSize := int64(cms.hSize)

	hStart := int64(0)
	mStart := int64(0)
	for di = 0; di < depth; di++ {
		wi = hash.Hash(hData[hStart:hStart+hSize], i)
		if matrix[mStart+wi] < th {
			return false
		}
		hStart += hSize
		mStart += width
	}

	return true
}

// RangeSum performs a naive range sum query on the sketch and returns an
// approximation of the range sum of the sketch.
func (cms *Sketch) RangeSum(l int64, r int64) int64 {
	var (
		sum int64
		i   int64
	)

	for i = l; i <= r; i++ {
		sum += cms.Point(i)
	}

	return sum
}

// Reset resets the sketch to its original state.
func (cms *Sketch) Reset() {
	for i := range cms.matrix {
		cms.matrix[i] = 0
	}
	cms.hash.Reset()
}

// Depth returns the depth of the sketch.
func (cms *Sketch) Depth() int64 {
	return cms.depth
}

// Width returns the width of the sketch.
func (cms *Sketch) Width() int64 {
	return cms.width
}

// Epsilon returns the approximation factor guaranteed by the sketch.
func (cms *Sketch) Epsilon() float64 {
	return cms.epsilon
}

// Delta returns the error factor guaranteed by the sketch.
func (cms *Sketch) Delta() float64 {
	return cms.delta
}

// Base returns the base of the logarithm used.
func (cms *Sketch) Base() float64 {
	return cms.base
}

// Space returns the space in bytes used internally in the sketch.
func (cms *Sketch) Space() uint64 {
	// Size of struct itself
	space := uint64(unsafe.Sizeof(*cms))

	// Size of matrix
	space += uint64(cap(cms.matrix)) * 8

	// Size of hash data
	space += uint64(cap(cms.hashData))

	// Size of the pre-allocated row-index scratch buffer
	space += uint64(cap(cms.indices)) * 8

	// Size of hash function internal allocations
	space += cms.hash.Space()

	return space
}
