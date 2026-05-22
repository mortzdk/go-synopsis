//
// rank.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package rank provides different data structures to answer rank queries on a bitvector.
package rank

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/classic"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/ef"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/interleaved"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/naivepopcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/popcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/poppy"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rrr"
)

// Rank defines a data structure that answers rank queries on a bitvector.
type Rank = bitvector.Rank

// Factory is a function that creates a new Rank index for a given bitvector.
type Factory func(bv bitvector.Bitvector) Rank

// NewClassic returns a new Classic rank index.
func NewClassic(bv bitvector.Bitvector) Rank {
	return classic.New(bv)
}

// NewEF returns a new Elias-Fano rank index.
func NewEF(bv bitvector.Bitvector) Rank {
	return ef.New(bv)
}

// NewInterleaved returns a new Interleaved rank index.
func NewInterleaved(bv bitvector.Bitvector) Rank {
	return interleaved.New(bv)
}

// NewNaivePopcount returns a new NaivePopcount rank index.
func NewNaivePopcount(bv bitvector.Bitvector) Rank {
	return naivepopcount.New(bv)
}

// NewPopcount returns a new Popcount rank index.
func NewPopcount(bv bitvector.Bitvector) Rank {
	return popcount.New(bv)
}

// NewPoppy returns a new Poppy rank index.
func NewPoppy(bv bitvector.Bitvector) Rank {
	return poppy.New(bv)
}

// NewRank9 returns a new Rank9 rank index.
func NewRank9(bv bitvector.Bitvector) Rank {
	return rank9.New(bv)
}

// NewRRR returns a new RRR rank index.
func NewRRR(bv bitvector.Bitvector) Rank {
	return rrr.New(bv)
}
