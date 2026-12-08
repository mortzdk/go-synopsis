//
// count_median_sketch.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// A Count-Median Sketch implementation: a reduced-bias variant of Count-Min
// (see pkg/frequency/countmin) that takes the MEDIAN, rather than the
// minimum, of the d row estimates. Per-row sizing follows the same Markov
// argument as Count-Min (width w = ceil(b*c/epsilon) gives each row a
// failure probability 1/b), but the required depth is governed by a
// majority-vote Hoeffding bound instead of Count-Min's AND-of-all-rows bound,
// since the median is wrong only when more than half the rows are:
// d = ceil(ln(1/delta) / (2*(0.5-1/b)^2)), mirroring the derivation in
// pkg/frequency/countsketch for the same median-of-rows reason.
//
// Distributed under terms of the MIT license.
//

package countmedian

import (
	"errors"
	"math"
	"sync"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/frequency"
	"github.com/mortzdk/go-synopsis/pkg/median"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Sketch datastructure holds data used to facilitate the CountMedianSketch
// algorithm
//
// Concurrency: Point may now be called concurrently with itself on one
// instance - it no longer reuses an unsynchronized scratch field (see
// medianPool below). Update is NOT safe for concurrent calls, with itself or
// with a concurrent Point: it writes directly into matrix with no
// synchronization. Making Update itself concurrency-safe is deferred future
// work (see tasks/lessons.md), not done in this release.
type Sketch struct {
	width      int64               // The width of the sketch
	depth      int64               // The depth of the sketch
	matrix     []uint64            // The matrix defined by the width and depth
	medianPool sync.Pool           // Pools []uint64 scratch buffers for Point(), fully overwritten on every use, so no drain-to-empty invariant is needed
	epsilon    float64             // The approximation value
	delta      float64             // The accepted error rate
	hash       uhash.Uhash         // The hash function
	base       float64             // The base of the logarithm to use
	m          uint8               // The bits used to represent the width of the sketch
	medianFunc median.Func[uint64] // Median function to use
	hashData   []byte              // Pre-serialized hash data for each row
	hSize      int                 // Size of hash data per row
}

// New creates a new CountMedianSketch instance
func New() frequency.Sketch {
	return &Sketch{}
}

// Init initializes the CountMedianSketch according to error guaranteeing parameters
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

	if b <= 2.0 {
		err = errors.New("the base of the logarithm must be greater than 2, so that 1/b < 0.5")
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

	// Markov's inequality gives each row a failure probability p = 1/b (b > 2,
	// so p < 0.5), same as Count-Min's per-row bound. But Point takes the
	// MEDIAN across rows, not the minimum: it is wrong (and only wrong) only if
	// a MAJORITY of rows fail, so the required depth is a Hoeffding
	// majority-vote bound - Pr[Binomial(d, p) >= d/2] <= exp(-2*d*(0.5-p)^2) -
	// exactly as pkg/frequency/countsketch/count_sketch.go derives for its own
	// median combiner, not the AND-of-all-rows d=ceil(log_b(1/delta)) formula
	// this previously reused from Count-Min's MIN estimator. That formula
	// drastically under-provisioned depth: confirmed via exact binomial-tail
	// computation that at b=2.0 (this package's own test used exactly this
	// base) it picked d=7, whose true worst-case median failure probability is
	// 0.5 - 50x the claimed delta=0.01, and even at b=4 it was 5x too high.
	gap := 0.5 - (1.0 / b)

	w := int64(math.Ceil((b * c) / epsilon))
	d := int64(math.Ceil(math.Log(1.0/delta) / (2 * gap * gap)))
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
	cms.medianPool.New = func() any {
		m := make([]uint64, d)
		return &m
	}
	cms.hash = h
	cms.m = m
	cms.hSize = int(o)
	cms.hashData = make([]byte, d*o)

	// Fastest choices of median
	if d <= 600 {
		cms.SetMedianFunc(median.QS[uint64])
	} else {
		cms.SetMedianFunc(median.FloydRivest[uint64])
	}

	for i = 0; i < d; i++ {
		copy(cms.hashData[i*o:(i+1)*o], h.Gen())
	}

	return
}

// InitFixed initializes the CountMedianSketch according a width and depth of the sketch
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

	if b <= 2.0 {
		err = errors.New("the base of the logarithm must be greater than 2, so that 1/b < 0.5")
		return
	}

	epsilon = (b * c) / float64(w)
	gap := 0.5 - (1.0 / b)
	delta = math.Exp(-2 * float64(d) * gap * gap)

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

// Update updates the sketch for a given index with the given value
func (cms *Sketch) Update(i int64, c int64) {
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
		matrix[mStart+wi] += uint64(c)
		hStart += hSize
		mStart += width
	}
}

// Point performs a point query into the sketch and returns an
// approximation of the value assigned to a given index
func (cms *Sketch) Point(i int64) int64 {
	var (
		wi int64
		di int64
	)

	matrix := cms.matrix
	medianValsPtr := cms.medianPool.Get().(*[]uint64)
	defer cms.medianPool.Put(medianValsPtr)
	medianVals := *medianValsPtr
	width := cms.width
	hash := cms.hash
	depth := cms.depth
	hData := cms.hashData
	hSize := int64(cms.hSize)

	hStart := int64(0)
	mStart := int64(0)
	for di = 0; di < depth; di++ {
		wi = hash.Hash(hData[hStart:hStart+hSize], i)
		medianVals[di] = matrix[mStart+wi]
		hStart += hSize
		mStart += width
	}

	return int64(cms.medianFunc(medianVals))
}

// RangeSum performs a naive range sum query on the sketch and returns
// an approximation of the range sum of the sketch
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

// SetMedianFunc sets the median function used in the sketch.
func (cms *Sketch) SetMedianFunc(fun median.Func[uint64]) *Sketch {
	cms.medianFunc = fun
	return cms
}

// Reset resets the sketch to its original state
func (cms *Sketch) Reset() {
	for i := range cms.matrix {
		cms.matrix[i] = 0
	}
	cms.hash.Reset()
}

// Depth returns the depth of the sketch
func (cms *Sketch) Depth() int64 {
	return cms.depth
}

// Width returns the width of the sketch
func (cms *Sketch) Width() int64 {
	return cms.width
}

// Epsilon returns the approximation factor guaranteed by the sketch
func (cms *Sketch) Epsilon() float64 {
	return cms.epsilon
}

// Delta returns the error factor guaranteed by the sketch
func (cms *Sketch) Delta() float64 {
	return cms.delta
}

// Base returns the base of the logarithm used
func (cms *Sketch) Base() float64 {
	return cms.base
}

// Space returns the space in bytes used internally in the sketch
func (cms *Sketch) Space() uint64 {
	// Size of hierarchical struct
	space := uint64(unsafe.Sizeof(*cms))

	// Size of matrix
	space += uint64(cap(cms.matrix)) * 8

	// medianPool holds pooled, GC-reclaimable scratch state shared across
	// concurrent Point() calls via sync.Pool rather than a field with a fixed,
	// always-resident size, so there is nothing deterministic to add here for it.

	// Size of hash data
	space += uint64(cap(cms.hashData))

	// Size of hash function internal allocations
	space += cms.hash.Space()

	return space
}
