//
// count_median_sketch.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// A Count-Median Sketch implementation
//
// Distributed under terms of the MIT license.
//

package countmedian

import (
	"errors"
	"math"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/frequency"
	"github.com/mortzdk/go-synopsis/pkg/median"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Sketch datastructure holds data used to facilitate the CountMedianSketch
// algorithm
type Sketch struct {
	width      int64               // The width of the sketch
	depth      int64               // The depth of the sketch
	matrix     []uint64            // The matrix defined by the width and depth
	median     []uint64            // Holds the values for which the median should be found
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
	cms.median = make([]uint64, d)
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
	medianVals := cms.median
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

	// Size of median
	space += uint64(cap(cms.median)) * 8

	// Size of hash data
	space += uint64(cap(cms.hashData))

	// Size of hash function internal allocations
	space += cms.hash.Space()

	return space
}
