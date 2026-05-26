//
// wavingsketch.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// A WavingSketch implementation for frequency estimation (Point Query Mode).
//
// Distributed under terms of the MIT license.
//

package wavingsketch

import (
	"errors"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/median"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Bucket represents a bucket in WavingSketch.
type Bucket struct {
	Item  int64 // Candidate item key
	Count int64 // Candidate estimated frequency
	Noise int64 // Signed noise accumulator
}

// Sketch represents a WavingSketch for frequency estimation in Point Query Mode.
type Sketch struct {
	width     int64              // Number of buckets per row (w)
	depth     int64              // Number of rows (d)
	matrix    []Bucket           // 2D matrix of buckets [d * w]
	hash      uhash.Uhash        // The universal hash engine
	hSize     int                // Hash seed size per row (total for mapping & signs)
	hashData  []byte             // Pre-serialized seeds
	medianBuf []int64            // Pre-allocated buffer for median calculations to avoid allocations
	medFunc   median.Func[int64] // Median function used
}

// New creates a new WavingSketch instance with w buckets and d rows.
func New(h uhash.Uhash, w int64, d int64) (*Sketch, error) {
	if w <= 0 {
		return nil, errors.New("w (width) must be greater than 0")
	}
	if d <= 0 {
		return nil, errors.New("d (depth) must be greater than 0")
	}
	if h == nil {
		return nil, errors.New("hash function cannot be nil")
	}

	m := uhash.Uint64ToM(w)

	// Config hash function for w bins
	h.SetBins(w)
	h.SetM(m)

	data := h.Gen()
	o := len(data)

	s := &Sketch{
		width:     w,
		depth:     d,
		matrix:    make([]Bucket, d*w),
		hash:      h,
		hSize:     o * 2,
		hashData:  make([]byte, d*int64(o)*2),
		medianBuf: make([]int64, d),
	}

	if d <= 600 {
		s.medFunc = median.QS[int64]
	} else {
		s.medFunc = median.FloydRivest[int64]
	}

	for i := int64(0); i < d; i++ {
		for j := int64(0); j < 2; j++ {
			copy(s.hashData[i*int64(o)*2+j*int64(o) : i*int64(o)*2+(j+1)*int64(o)], h.Gen())
		}
	}

	return s, nil
}

// SetMedianFunc sets the median function used in the sketch.
func (s *Sketch) SetMedianFunc(f median.Func[int64]) {
	s.medFunc = f
}

// Update registers the arrival of an item with a given frequency count.
func (s *Sketch) Update(item int64, count int64) {
	if count == 0 {
		return
	}

	var (
		wi int64
		di int64
	)

	matrix := s.matrix
	width := s.width
	hash := s.hash
	depth := s.depth
	hData := s.hashData
	o := int64(s.hSize) / 2

	isP2 := (width & (width - 1)) == 0

	for di = 0; di < depth; di++ {
		rowHData := hData[di*int64(s.hSize) : (di+1)*int64(s.hSize)]
		hashVal := hash.Hash(rowHData[:o], item)

		if isP2 {
			wi = hashVal & (width - 1)
		} else {
			wi = hashVal % width
		}

		s_i := int64(hash.Sign(rowHData[o:], item))
		bucket := &matrix[di*width+wi]

		if bucket.Item == item {
			bucket.Count += count
			if bucket.Count < 0 {
				bucket.Count = -bucket.Count
			}
		} else {
			bucket.Noise += s_i * count
			absNoise := bucket.Noise
			if absNoise < 0 {
				absNoise = -absNoise
			}
			if absNoise > bucket.Count {
				bucket.Item = item
				bucket.Count = absNoise
				bucket.Noise = 0
			}
		}
	}
}

// Point performs a point query and returns the median of the row estimations.
func (s *Sketch) Point(item int64) int64 {
	var (
		wi int64
		di int64
	)

	matrix := s.matrix
	width := s.width
	hash := s.hash
	depth := s.depth
	hData := s.hashData
	o := int64(s.hSize) / 2
	medianBuf := s.medianBuf

	isP2 := (width & (width - 1)) == 0

	for di = 0; di < depth; di++ {
		rowHData := hData[di*int64(s.hSize) : (di+1)*int64(s.hSize)]
		hashVal := hash.Hash(rowHData[:o], item)

		if isP2 {
			wi = hashVal & (width - 1)
		} else {
			wi = hashVal % width
		}

		s_i := int64(hash.Sign(rowHData[o:], item))
		bucket := matrix[di*width+wi]

		var est_r int64
		if bucket.Item == item {
			est_r = bucket.Count
		} else {
			est_r = s_i * bucket.Noise
			if est_r < 0 {
				est_r = 0
			}
		}
		medianBuf[di] = est_r
	}

	return s.medFunc(medianBuf)
}

// RangeSum performs a naive range sum query on the sketch.
func (s *Sketch) RangeSum(l int64, r int64) int64 {
	var (
		sum int64
		i   int64
	)

	for i = l; i <= r; i++ {
		sum += s.Point(i)
	}

	return sum
}

// Reset resets the sketch to its original state.
func (s *Sketch) Reset() {
	for i := range s.matrix {
		s.matrix[i] = Bucket{}
	}
	s.hash.Reset()
}

// Space returns the memory footprint of the WavingSketch in bytes.
func (s *Sketch) Space() uint64 {
	space := uint64(unsafe.Sizeof(*s))
	space += uint64(cap(s.matrix)) * uint64(unsafe.Sizeof(Bucket{}))
	space += uint64(cap(s.hashData))
	space += uint64(cap(s.medianBuf)) * 8
	if s.hash != nil {
		space += s.hash.Space()
	}
	return space
}
