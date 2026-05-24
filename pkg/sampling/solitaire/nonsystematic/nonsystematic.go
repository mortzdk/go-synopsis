//
// nonsystematic.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package nonsystematic

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"math"
)

// Nonsystematic implementation of the non-systematic sampling method from Bringmann and Larsen (2013).
type Nonsystematic struct {
	n       int
	c       uint8
	w       uint8
	t       bool // True if large sum case
	sum     float64
	weights bitvector.Bitvector // Compressed or plain weights
	iBv     *wordvector.Wordvector
	iRank   bitvector.Rank
	bBv     *wordvector.Wordvector
	bRank   bitvector.Rank
	rng     urand.Source
}

// New returns a new Nonsystematic sampler.
func New(weights []uint64, rng urand.Source) *Nonsystematic {
	n := len(weights)
	if n == 0 {
		return nil
	}

	c := uint8(7)
	w := uint8(64)
	wc := w - c
	twoWc := uint64(1) << wc

	var sum uint64
	for _, weight := range weights {
		sum += weight
	}
	if sum == 0 {
		return nil
	}

	sumF := float64(sum)

	// Large Sum condition (*) from paper
	// t := sum >= 2^(w-c-1) * n
	t := sumF >= float64(uint64(1)<<(wc-1))*float64(n)

	ns := &Nonsystematic{
		n:   n,
		c:   c,
		w:   w,
		t:   t,
		sum: sumF,
		rng: rng,
	}

	if t {
		// Large Sum case: store weights plainly
		bv := wordvector.New(uint64(n) * uint64(w))
		for i, weight := range weights {
			bv.SetUint64(uint64(i)*uint64(w), uint64(w), weight)
		}
		ns.weights = bv
	} else {
		// Small Sum case: compress weights
		iBv := wordvector.New(uint64(n))

		var totalBitPos uint64
		for i, weight := range weights {
			if weight >= twoWc {
				totalBitPos += uint64(w)
				iBv.SetUint8(uint64(i), 1, 1)
			} else {
				totalBitPos += uint64(wc)
				iBv.SetUint8(uint64(i), 1, 0)
			}
		}

		compressedWeights := wordvector.New(totalBitPos)
		var currPos uint64
		for i, weight := range weights {
			bit, _ := iBv.Uint8(uint64(i), 1)
			if bit == 1 {
				compressedWeights.SetUint64(currPos, uint64(w), weight)
				currPos += uint64(w)
			} else {
				compressedWeights.SetUint64(currPos, uint64(wc), weight)
				currPos += uint64(wc)
			}
		}
		ns.weights = compressedWeights
		ns.iBv = iBv
		ns.iRank = rank9.New(iBv)

		nOverSum := float64(n) / sumF

		var totalB uint64
		for _, weight := range weights {
			totalB += uint64(float64(weight)*nOverSum) + 1
		}

		bBv := wordvector.New(totalB + 1)
		var offset uint64
		for _, weight := range weights {
			offset += uint64(float64(weight)*nOverSum) + 1
			bBv.SetUint8(offset, 1, 1)
		}
		ns.bBv = bBv
		ns.bRank = rank9.New(bBv)
	}

	return ns
}

// Draw returns a sample from the distribution.
func (ns *Nonsystematic) Draw() uint64 {
	if ns.t {
		// twoW is 2^64 if w=64.
		invTwoW := 1.0 / math.Max(1.0, math.Pow(2, float64(ns.w)))
		if ns.w == 64 {
			invTwoW = urand.MaxUint64Inv
		}
		nF := float64(ns.n)

		for {
			rU1 := ns.rng.Float64() * nF
			i := uint64(rU1)
			p, _ := ns.weights.Uint64(i*uint64(ns.w), uint64(ns.w))

			if rU1 < float64(i)+(1.0-float64(p)*invTwoW) {
				continue
			}
			return i
		}
	} else {
		wc := ns.w - ns.c
		totalB := ns.bBv.Bits() - 1
		totalBF := float64(totalB)
		nOverSum := float64(ns.n) / ns.sum

		for {
			rU1 := ns.rng.Float64() * totalBF
			k := uint64(rU1)

			res := ns.bRank.Rank(k + 1)

			bit, _ := ns.bBv.Uint8(k+1, 1)
			if k == 0 || bit == 1 {
				countHigh := ns.iRank.Rank(res)
				offset := countHigh*uint64(ns.w) + (res-countHigh)*uint64(wc)

				var p uint64
				bitI, _ := ns.iBv.Uint8(res, 1)
				if bitI == 1 {
					p, _ = ns.weights.Uint64(offset, uint64(ns.w))
				} else {
					p, _ = ns.weights.Uint64(offset, uint64(wc))
				}

				val := float64(p) * nOverSum
				frac := val - float64(int(val))
				if rU1 < float64(k)+1.0-frac {
					continue
				}
			}
			return res
		}
	}
}

// Space returns the memory usage in bytes of the data structure.
func (ns *Nonsystematic) Space() uint64 {
	total := ns.weights.Space()
	if !ns.t {
		total += ns.iBv.Space() + ns.iRank.Space() + ns.bBv.Space() + ns.bRank.Space()
	}
	return total
}
