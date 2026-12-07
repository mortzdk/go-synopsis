//
// succinct.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package succinct

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/urand"

	"unsafe"
)

// Succinct implementation of the succinct systematic sampling method from Bringmann and Larsen (2013).
type Succinct struct {
	n             int
	oneMinusFracs []float64
	bv            *wordvector.Wordvector
	rank          bitvector.Rank
	sum           float64
	totalB        int
	totalBF       float64
	nOverSum      float64
	rng           urand.Source
}

// New creates a new Succinct sampler.
func New(weights []uint64, rng urand.Source) *Succinct {
	n := len(weights)
	if n == 0 {
		return nil
	}

	var sum uint64
	for _, w := range weights {
		sum += w
	}
	if sum == 0 {
		return nil
	}

	nOverSum := float64(n) / float64(sum)

	totalB := 0
	for _, w := range weights {
		totalB += int(float64(w)*nOverSum) + 1
	}

	bv := wordvector.New(uint64(totalB + 1))
	offset := 0
	for _, w := range weights {
		offset += int(float64(w)*nOverSum) + 1
		bv.SetUint8(uint64(offset), 1, 1)
	}

	rankIndex := rank9.New(bv)

	oneMinusFracs := make([]float64, n)
	for i, w := range weights {
		val := float64(w) * nOverSum
		frac := val - float64(int(val))
		oneMinusFracs[i] = 1.0 - frac
	}

	return &Succinct{
		n:             n,
		oneMinusFracs: oneMinusFracs,
		bv:            bv,
		rank:          rankIndex,
		sum:           float64(sum),
		totalB:        offset,
		totalBF:       float64(offset),
		nOverSum:      nOverSum,
		rng:           rng,
	}
}

// Draw returns a sample from the distribution.
func (s *Succinct) Draw() uint64 {
	for {
		rU1 := s.rng.Float64() * s.totalBF
		k := uint64(rU1)
		res := s.rank.Rank(k + 1)

		bit, _ := s.bv.Uint8(k+1, 1)
		if k == 0 || bit == 1 {
			if rU1 < float64(k)+s.oneMinusFracs[res] {
				continue
			}
		}

		return res
	}
}

// Space returns the memory usage in bytes of the data structure.
func (s *Succinct) Space() uint64 {
	return s.bv.Space() + s.rank.Space() + uint64(unsafe.Sizeof(*s)) + uint64(cap(s.oneMinusFracs))*8
}
