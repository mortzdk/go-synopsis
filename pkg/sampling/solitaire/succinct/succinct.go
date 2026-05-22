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
	"math"
)

// Succinct implementation of the succinct systematic sampling method from Bringmann and Larsen (2013).
type Succinct struct {
	n       int
	weights []uint64
	bv      *wordvector.Wordvector
	rank    bitvector.Rank
	sum     float64
	totalB  int
	rng     urand.Source
}

// New creates a new Succinct sampler.
func New(weights []uint64, rng urand.Source) *Succinct {
	n := len(weights)
	if n == 0 {
		return nil
	}

	var sum float64
	for _, w := range weights {
		sum += float64(w)
	}

	totalB := 0
	for _, w := range weights {
		totalB += int(math.Floor((float64(n)*float64(w))/sum)) + 1
	}

	bv := wordvector.New(uint64(totalB + 1))
	offset := 0
	for _, w := range weights {
		offset += int(math.Floor((float64(n)*float64(w))/sum)) + 1
		bv.SetUint8(uint64(offset), 1, 1)
	}

	rankIndex := rank9.New(bv)

	return &Succinct{
		n:       n,
		weights: weights,
		bv:      bv,
		rank:    rankIndex,
		sum:     sum,
		totalB:  offset,
		rng:     rng,
	}
}

// Draw returns a sample from the distribution.
func (s *Succinct) Draw() uint64 {
	for {
		rU1 := s.rng.Float64() * float64(s.totalB)
		k := uint64(rU1)
		res := s.rank.Rank(k + 1)

		bit, _ := s.bv.Uint8(k+1, 1)
		if k == 0 || bit == 1 {
			val := float64(s.n) * float64(s.weights[res]) / s.sum
			frac := val - math.Floor(val)
			if rU1 < float64(k)+1.0-frac {
				continue
			}
		}

		return res
	}
}

// Space returns the memory usage in bytes of the data structure.
func (s *Succinct) Space() uint64 {
	return s.bv.Space() + s.rank.Space()
}
