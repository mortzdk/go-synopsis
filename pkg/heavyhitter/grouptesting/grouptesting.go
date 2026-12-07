//
// grouptesting.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package grouptesting implements the Cormode-Muthukrishnan Randomized Group Testing
// heavy hitter tracking algorithm (2005) for turnstile data streams.
package grouptesting

import (
	"errors"
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// Bucket represents a single bitwise group testing bin.
type Bucket struct {
	Count     int64
	BitCounts [64]int64
}

// GroupTesting tracks heavy hitters in turnstile streams using bitwise group testing.
// It implements the heavyhitter.HeavyHitterInteger interface.
type GroupTesting struct {
	phi      float64
	epsilon  float64
	delta    float64
	w        int64       // Number of buckets per row
	d        int64       // Number of independent rows
	rows     [][]Bucket  // Matrix storing bitwise counts
	hash     uhash.Uhash // Universal hash engine
	hSize    int         // Size of the hash seed configuration per row
	hashData []byte      // Pre-serialized hash seeds for all rows
	n        int64       // Sum of stream update weights (total L1 stream weight)
}

// New creates a new Randomized Group Testing turnstile heavy hitter tracker.
func New(h uhash.Uhash, phi float64, epsilon float64, delta float64) (*GroupTesting, error) {
	if h == nil {
		return nil, errors.New("hash engine cannot be nil")
	}

	c := h.Universal()
	if c < 1.0 {
		return nil, errors.New("the universality of the hash function must be >= 1")
	}

	if phi <= 0.0 || phi > 0.5 {
		return nil, errors.New("phi must be in (0, 0.5]")
	}

	if epsilon <= 0.0 || epsilon >= phi {
		return nil, errors.New("epsilon must be in (0, phi)")
	}

	if delta <= 0.0 || delta > 0.5 {
		return nil, errors.New("delta must be in (0, 0.5]")
	}

	// Calculate buckets width and independent rows depth
	w := int64(math.Ceil(2.0 / epsilon))
	d := int64(math.Ceil(math.Log(1.0 / delta)))
	if d < 1 {
		d = 1
	}

	m := uhash.Uint64ToM(w)

	// Configure the universal hash function bins
	h.SetBins(w)
	h.SetM(m)

	data := h.Gen()
	o := int64(len(data))

	rows := make([][]Bucket, d)
	for i := int64(0); i < d; i++ {
		rows[i] = make([]Bucket, w)
	}

	hashData := make([]byte, d*o)
	for i := int64(0); i < d; i++ {
		copy(hashData[i*o:(i+1)*o], h.Gen())
	}

	return &GroupTesting{
		phi:      phi,
		epsilon:  epsilon,
		delta:    delta,
		w:        w,
		d:        d,
		rows:     rows,
		hash:     h,
		hSize:    int(o),
		hashData: hashData,
	}, nil
}

// Update registers the arrival of an item with a given frequency count (supports turnstile additions and deletions).
func (gt *GroupTesting) Update(item int64, count int64) {
	if count == 0 {
		return
	}

	gt.n += count

	h := gt.hash
	d := gt.d
	o := int64(gt.hSize)
	hData := gt.hashData

	hStart := int64(0)
	for j := int64(0); j < d; j++ {
		rowHData := hData[hStart : hStart+o]
		bucket := h.Hash(rowHData, item)

		gt.rows[j][bucket].Count += count
		temp := uint64(item)
		for temp != 0 {
			i := bits.TrailingZeros64(temp)
			gt.rows[j][bucket].BitCounts[i] += count
			temp = temp & (temp - 1)
		}
		hStart += o
	}
}

// Query returns the current list of candidate heavy hitters reconstructed bit-by-bit.
func (gt *GroupTesting) Query() []int64 {
	if gt.n == 0 {
		return []int64{}
	}

	absN := gt.n
	if absN < 0 {
		absN = -absN
	}

	threshold := int64(math.Ceil(gt.phi * float64(absN)))
	if threshold < 1 {
		threshold = 1
	}

	candidatesMap := make(map[int64]int)

	w := gt.w
	d := gt.d
	h := gt.hash
	o := int64(gt.hSize)
	hData := gt.hashData

	hStart := int64(0)
	for j := int64(0); j < d; j++ {
		rowHData := hData[hStart : hStart+o]
		for g := int64(0); g < w; g++ {
			bucket := gt.rows[j][g]

			absCount := bucket.Count
			if absCount < 0 {
				absCount = -absCount
			}

			// If the bucket weight exceeds the threshold, attempt bit-by-bit reconstruction
			if absCount >= threshold {
				var reconstructed int64 = 0
				for i := 0; i < 64; i++ {
					bitVal := bucket.BitCounts[i]
					absBitVal := bitVal
					if absBitVal < 0 {
						absBitVal = -absBitVal
					}

					// Majority bit verification under turnstile signed values
					if absBitVal >= absCount/2 {
						reconstructed |= (1 << uint(i))
					}
				}

				// Verify the candidate hashes back to this bucket in this row
				if h.Hash(rowHData, reconstructed) == g {
					candidatesMap[reconstructed]++
				}
			}
		}
		hStart += o
	}

	// Filter candidates using majority consensus across rows
	minConsensus := int(d/2) + 1
	if minConsensus < 1 {
		minConsensus = 1
	}

	candidates := make([]int64, 0)
	for item, consensusCount := range candidatesMap {
		if consensusCount >= minConsensus {
			candidates = append(candidates, item)
		}
	}

	return candidates
}

// Reset clears all tracking state and resets the hash engine.
func (gt *GroupTesting) Reset() {
	for j := int64(0); j < gt.d; j++ {
		for g := int64(0); g < gt.w; g++ {
			gt.rows[j][g] = Bucket{}
		}
	}
	gt.n = 0
	gt.hash.Reset()
}

// L1 returns the L1 norm of the data stream.
func (gt *GroupTesting) L1() uint64 {
	return uint64(gt.n)
}

// Space returns the memory footprint of the GroupTesting tracker in bytes.
func (gt *GroupTesting) Space() uint64 {
	space := uint64(unsafe.Sizeof(*gt))

	// Rows matrix overhead
	space += uint64(cap(gt.rows)) * 24
	for j := int64(0); j < gt.d; j++ {
		space += uint64(cap(gt.rows[j])) * uint64(unsafe.Sizeof(Bucket{}))
	}

	// HashData configuration slice
	space += uint64(cap(gt.hashData))

	// Size of hash function internal allocations
	space += gt.hash.Space()

	return space
}

// Compile check to enforce interface compliance
var _ heavyhitter.Integer = (*GroupTesting)(nil)
