//
// rank.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package rank provides different data structures to answer rank queries on a bitvector.
package rank

// Rank defines a data structure that answers rank queries on a bitvector.
type Rank interface {
	// Rank returns the number of 1s in the bitvector up to (but not including) index i.
	Rank(i uint64) uint64
	// Space returns the extra memory in bytes allocated by the rank structure.
	Space() uint64
}
