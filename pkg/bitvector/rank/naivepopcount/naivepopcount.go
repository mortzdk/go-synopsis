//
// naivepopcount.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package naivepopcount provides a word-by-word sequential scan implementation of rank.
package naivepopcount

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector"

	"unsafe"
)

// NaivePopcount is a word-by-word sequential scan implementation of Rank.
type NaivePopcount struct {
	bv bitvector.Bitvector
}

// New returns a new NaivePopcount rank structure.
func New(bv bitvector.Bitvector) *NaivePopcount {
	return &NaivePopcount{bv: bv}
}

// Rank returns the number of 1s in the bitvector up to (but not including) index i.
func (np *NaivePopcount) Rank(i uint64) uint64 {
	if i == 0 {
		return 0
	}
	count, _ := np.bv.OnesInRange(0, i)
	return count
}

// Space returns the extra memory in bytes allocated by the rank structure.
func (np *NaivePopcount) Space() uint64 {
	return uint64(unsafe.Sizeof(*np))
}
