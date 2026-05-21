//
// select.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package select provides different data structures to answer select queries on a bitvector.
package bselect

// Select defines a data structure that answers select queries on a bitvector.
type Select interface {
	// Select returns the 0-indexed position of the j-th set bit (1 <= j <= total_ones).
	// Returns (0, error) if j is out of bounds or not found.
	Select(j uint64) (uint64, error)
	// Space returns the extra memory in bytes allocated by the select structure.
	Space() uint64
}
