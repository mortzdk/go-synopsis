//
// count_sketch.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package countsketch

import (
	"errors"
	"math"
	"sync"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/frequency"
	"github.com/mortzdk/go-synopsis/pkg/median"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Sketch datastructure holds data used to facilitate the CountSketch
// algorithm
//
// Concurrency: Point may now be called concurrently with itself on one
// instance - it no longer reuses an unsynchronized scratch field (see
// medianPool below). Update is NOT safe for concurrent calls, with itself or
// with a concurrent Point: it writes directly into matrix with no
// synchronization. Making Update itself concurrency-safe is deferred future
// work (see tasks/lessons.md), not done in this release.
type Sketch struct {
	width      int64              // The width of the sketch
	depth      int64              // The depth of the sketch
	matrix     []int64            // The matrix defined by the width and depth
	medianPool sync.Pool          // Pools []int64 scratch buffers for Point(), fully overwritten on every use, so no drain-to-empty invariant is needed
	epsilon    float64            // The approximation value
	delta      float64            // The accepted error rate
	hash       uhash.Uhash        // The hash function
	base       float64            // The base of the logarithm to use
	m          uint8              // The bits used to represent the width of the sketch
	medianFunc median.Func[int64] // Median function to use
	hashData   []byte             // Pre-serialized hash data for each row
	hSize      int                // Size of hash data per row (total for hash and sign)
}

// New creates a new CountSketch instance
func New() frequency.Sketch {
	return &Sketch{}
}

// Init initializes the CountSketch according to error guaranteeing parameters
func (cms *Sketch) Init(h uhash.Uhash, k float64, epsilon float64, delta float64) (err error) {
	var (
		data []byte
		o    int64
		i, j int64
		c    float64 = h.Universal()
		w, d int64
		m    uint8
	)

	if k <= 2 {
		err = errors.New("the probability of a bucket deviating with more than the expected variance must be less than or equal to 0.5, that is 1/k <= 0.5")
		return
	}

	if c < 1 {
		err = errors.New("the universalty of the hash function must be greater than or equal to 1")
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

	// Chebyshev gives each row a failure probability q = 1/k (k > 2, so q < 0.5).
	// By Hoeffding's inequality, Pr[Binomial(d, q) >= d/2] <= exp(-2*d*(0.5-q)^2),
	// so d rows suffice for the median's failure probability to be at most delta
	// once d >= ln(1/delta) / (2*(0.5-q)^2). (A prior formula, 1/6 - 1/(3k), is
	// the exact Chernoff bound for the specific case k=3 - it matches this one
	// exactly at k=3, which is also pkg/frequency/theoretical_bounds_test.go's
	// WavingSketch L2 test constant (18 = 1/(1/6-1/9)) - but decays only linearly
	// as k -> 2 instead of quadratically, under-provisioning depth there: e.g. at
	// k=2.1, delta=0.01, it picked d=581, whose true failure probability is
	// ~0.125, over 12x the promised delta (confirmed via exact binomial-tail
	// computation).
	gap := 0.5 - (1.0 / k)
	if gap <= 0 {
		err = errors.New("k is too close to 2, resulting sketch depth is too large")
		return
	}

	wFloat := math.Ceil((k * c) / (epsilon * epsilon))
	dFloat := math.Ceil(math.Log(1.0/delta) / (2 * gap * gap))
	if math.IsInf(wFloat, 0) || math.IsInf(dFloat, 0) {
		err = errors.New("resulting sketch dimensions are too large")
		return
	}

	// Bound the total matrix size (depth*width): a near-degenerate k, or an
	// epsilon/delta pair demanding an extreme number of cells, would otherwise
	// silently attempt a multi-gigabyte-to-terabyte allocation.
	const maxMatrixCells = 1 << 28 // 268,435,456 cells (~2 GiB for an int64 matrix)
	if wFloat*dFloat > float64(maxMatrixCells) {
		err = errors.New("resulting sketch dimensions are too large, choose a larger epsilon, delta, or k further from 2")
		return
	}

	w = int64(wFloat)
	d = int64(dFloat)
	m = uhash.Uint64ToM(w)

	// Config hash function
	h.SetBins(w)
	h.SetM(m)

	data = h.Gen()
	o = int64(len(data))

	cms.width = w
	cms.depth = d
	cms.base = math.E
	cms.epsilon = epsilon
	cms.delta = delta
	cms.matrix = make([]int64, d*w)
	cms.medianPool.New = func() any {
		m := make([]int64, d)
		return &m
	}
	cms.hash = h
	cms.m = m
	cms.hSize = int(o * 2)
	cms.hashData = make([]byte, d*o*2)

	// Fastest choices of median
	if d <= 600 {
		cms.SetMedianFunc(median.QS[int64])
	} else {
		cms.SetMedianFunc(median.FloydRivest[int64])
	}

	for i = 0; i < d; i++ {
		for j = 0; j < 2; j++ {
			copy(cms.hashData[i*o*2+j*o:(i*o*2)+(j+1)*o], h.Gen())
		}
	}

	return
}

// InitFixed initializes the CountSketch with a fixed width, depth and base of the logarithm
func (cms *Sketch) InitFixed(h uhash.Uhash, k float64, w int64, d int64) (err error) {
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

	if k <= 2.0 {
		err = errors.New("the base of the logarithm must be greater than or equal to 2")
		return
	}

	epsilon = math.Sqrt((c * k) / float64(w))
	gap := 0.5 - (1.0 / k)
	delta = math.Exp(-2 * float64(d) * gap * gap)

	if epsilon > 0.5 {
		err = errors.New("width and error probability of a bucket does not create an epsilon less than or equal to 0.5")
		return
	}

	if delta > 0.5 {
		err = errors.New("depth and error probabilty of a bucket does not create a delta less than or equal to 0.5")
		return
	}

	err = cms.Init(h, k, epsilon, delta)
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
	o := hSize / 2

	hStart := int64(0)
	mStart := int64(0)
	for di = 0; di < depth; di++ {
		rowHData := hData[hStart : hStart+hSize]
		wi = hash.Hash(rowHData[:o], i)
		matrix[mStart+wi] += c * int64(hash.Sign(rowHData[o:], i))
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
	medianValsPtr := cms.medianPool.Get().(*[]int64)
	defer cms.medianPool.Put(medianValsPtr)
	medianVals := *medianValsPtr
	width := cms.width
	hash := cms.hash
	depth := cms.depth
	hData := cms.hashData
	hSize := int64(cms.hSize)
	o := hSize / 2

	hStart := int64(0)
	mStart := int64(0)
	for di = 0; di < depth; di++ {
		rowHData := hData[hStart : hStart+hSize]
		wi = hash.Hash(rowHData[:o], i)
		medianVals[di] = matrix[mStart+wi] * int64(hash.Sign(rowHData[o:], i))
		hStart += hSize
		mStart += width
	}

	return cms.medianFunc(medianVals)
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
func (cms *Sketch) SetMedianFunc(fun median.Func[int64]) *Sketch {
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
