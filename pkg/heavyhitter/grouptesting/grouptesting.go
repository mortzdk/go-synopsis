//
// grouptesting.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package grouptesting implements the Cormode-Muthukrishnan Non-Adaptive Group Testing
// heavy hitter tracking algorithm (2003/2005) for turnstile data streams.
package grouptesting

import (
	"errors"
	"math"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

// bitWidth is the number of bit-position subgroups tracked per group, i.e.
// log(m)+1 for a universe of 64-bit item ids.
const bitWidth = 64

// GroupTesting tracks heavy hitters in turnstile streams using Non-Adaptive
// Group Testing.
//
// Grounded in: "What's Hot and What's Not: Tracking Most Frequent Items
// Dynamically" (Cormode & Muthukrishnan, PODS 2003 / ACM TODS 30(1), 2005),
// Section 3.2, Figure 3 (Initialize/ProcessItem/GroupTest). k (the number of
// hot items sought) is derived from phi as ceil(1/phi); W (groups per row)
// and T (independent rows) follow the paper's Lemma 3.3/3.4 sizing
// (W >= 2k and W >= 2/epsilon simultaneously - satisfied by W=ceil(2/epsilon)
// alone since epsilon < phi is required - and T = ceil(log2(k/delta))). The
// bit-reconstruction test in GroupTest compares each subgroup's count on
// both sides against the paper's fixed per-query threshold t = n/(k+1),
// rejecting the group outright if neither or both sides clear it (an
// ambiguous split), rather than a simple per-bucket majority; a reconstructed
// candidate is accepted only once it passes the threshold test in every one
// of the T rows (the paper's verification step), not merely a majority of
// them.
type GroupTesting struct {
	phi     float64
	epsilon float64
	delta   float64
	k       int64 // number of hot items sought, derived from phi
	w       int64 // W: number of groups per row
	d       int64 // T: number of independent rows

	// The T x W group matrix is split into two parallel arrays for cache
	// locality: counts holds only each group's total count c[i][j][0] - the
	// only field Query()'s linear threshold scan (bucket.Count <= t) ever
	// touches - while bitCounts holds the much larger per-bit-position
	// subgroup counts c[i][j][l], touched only by Update() and, during
	// decode, only for groups Query() has already confirmed clear the
	// threshold. Same per-group counters and bit-reconstruction test as a
	// single combined struct would hold; only where each field physically
	// lives has changed.
	counts    [][]int64
	bitCounts [][][bitWidth]int64

	hash     uhash.Uhash // T universal hash functions, sharing one Uhash engine
	hSize    int         // size of the hash seed configuration per row
	hashData []byte      // pre-serialized hash seeds for all rows
	n        int64       // sum of stream update weights (total L1 stream weight)
}

// New creates a new Non-Adaptive Group Testing turnstile heavy hitter tracker.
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

	// Lemma 3.3/3.4: k is the number of hot items sought (phi = 1/(k+1)
	// roughly). The paper's W >= 2k and W >= 2/epsilon bounds assume an
	// exactly 2-universal hash family (collision probability <= 1/W, Fact
	// 3.2); generalized to this engine's c-universal hash (collision
	// probability <= c/W), both bounds scale by c: W >= 2kc and
	// W >= 2c/epsilon. T = ceil(log2(k/delta)) is unaffected, since it only
	// depends on achieving a <= 1/(2k) collision probability, which the
	// scaled W already restores.
	k := int64(math.Ceil(1.0 / phi))

	w := int64(math.Ceil(2.0 * c / epsilon))
	if minW := int64(math.Ceil(2.0 * c * float64(k))); w < minW {
		w = minW
	}

	d := int64(math.Ceil(math.Log2(float64(k) / delta)))
	if d < 1 {
		d = 1
	}

	m := uhash.Uint64ToM(w)

	// Configure the universal hash function bins
	h.SetBins(w)
	h.SetM(m)

	data := h.Gen()
	o := int64(len(data))

	counts := make([][]int64, d)
	bitCounts := make([][][bitWidth]int64, d)
	for i := int64(0); i < d; i++ {
		counts[i] = make([]int64, w)
		bitCounts[i] = make([][bitWidth]int64, w)
	}

	hashData := make([]byte, d*o)
	for i := int64(0); i < d; i++ {
		copy(hashData[i*o:(i+1)*o], h.Gen())
	}

	return &GroupTesting{
		phi:       phi,
		epsilon:   epsilon,
		delta:     delta,
		k:         k,
		w:         w,
		d:         d,
		counts:    counts,
		bitCounts: bitCounts,
		hash:      h,
		hSize:     int(o),
		hashData:  hashData,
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

		gt.counts[j][bucket] += count
		bc := &gt.bitCounts[j][bucket]
		temp := uint64(item)
		for temp != 0 {
			i := bits.TrailingZeros64(temp)
			bc[i] += count
			temp = temp & (temp - 1)
		}
		hStart += o
	}
}

// Query returns the current list of candidate heavy hitters, per the GroupTest
// procedure of Figure 3: for every group whose count exceeds the threshold
// t = n/(k+1), each bit of a candidate id is determined only when exactly one
// side of its subgroup split clears t (the group is rejected outright if the
// split is ambiguous); a reconstructed candidate is reported only once it
// re-hashes into the group it was found in, and its group exceeds the
// threshold in every one of the T independent rows.
func (gt *GroupTesting) Query() []int64 {
	if gt.n <= 0 {
		return []int64{}
	}

	k := gt.k
	t := gt.n / (k + 1)

	h := gt.hash
	w := gt.w
	d := gt.d
	o := int64(gt.hSize)
	hData := gt.hashData

	seen := make(map[int64]bool)
	results := make([]int64, 0)

	for i := int64(0); i < d; i++ {
		rowHData := hData[i*o : (i+1)*o]
		for j := int64(0); j < w; j++ {
			c := gt.counts[i][j]
			if c <= t {
				continue
			}

			bc := &gt.bitCounts[i][j]
			var x int64
			r := int64(1)
			ambiguous := false
			for l := 0; l < bitWidth; l++ {
				p := bc[l]
				q := c - p
				pAbove := p > t
				qAbove := q > t
				if pAbove == qAbove {
					// Neither side clears the threshold, or both do: this
					// bit (and hence the candidate in this group) cannot be
					// determined. Reject the group.
					ambiguous = true
					break
				}
				if pAbove {
					x += r
				}
				r *= 2
			}
			if ambiguous {
				continue
			}

			if seen[x] {
				continue
			}
			if h.Hash(rowHData, x) != j {
				continue
			}

			// Verify: every group this candidate belongs to, across all T
			// rows, must also be above the threshold.
			allPass := true
			for l := int64(0); l < d; l++ {
				lHData := hData[l*o : (l+1)*o]
				bl := h.Hash(lHData, x)
				if gt.counts[l][bl] <= t {
					allPass = false
					break
				}
			}
			if !allPass {
				continue
			}

			seen[x] = true
			results = append(results, x)
		}
	}

	return results
}

// Reset clears all tracking state and resets the hash engine.
func (gt *GroupTesting) Reset() {
	for j := int64(0); j < gt.d; j++ {
		for g := int64(0); g < gt.w; g++ {
			gt.counts[j][g] = 0
			gt.bitCounts[j][g] = [bitWidth]int64{}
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

	// Group matrix overhead: two parallel T x W matrices (slice headers +
	// backing arrays) replacing the former single combined Bucket matrix.
	space += uint64(cap(gt.counts)) * 24
	space += uint64(cap(gt.bitCounts)) * 24
	for j := int64(0); j < gt.d; j++ {
		space += uint64(cap(gt.counts[j])) * uint64(unsafe.Sizeof(int64(0)))
		space += uint64(cap(gt.bitCounts[j])) * uint64(unsafe.Sizeof([bitWidth]int64{}))
	}

	// HashData configuration slice
	space += uint64(cap(gt.hashData))

	// Size of hash function internal allocations
	space += gt.hash.Space()

	return space
}

// Compile check to enforce interface compliance
var _ heavyhitter.Integer = (*GroupTesting)(nil)
