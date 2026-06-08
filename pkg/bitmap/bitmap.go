//
// bitmap.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package bitmap provides unified bitmap interfaces and implementations.
package bitmap

// Bitmap defines a unified interface for bitmap collections.
type Bitmap interface {
	// Add inserts an integer x into the bitmap. Returns true if the item was added,
	// or false if it was already present.
	Add(x uint64) bool

	// Contains checks if the integer x is present in the bitmap.
	Contains(x uint64) bool

	// Remove deletes the integer x from the bitmap. Returns true if the item was removed,
	// or false if it was not present.
	Remove(x uint64) bool

	// Union computes the union of this bitmap and another, returning a new Bitmap.
	Union(other Bitmap) Bitmap

	// Intersection computes the intersection of this bitmap and another, returning a new Bitmap.
	Intersection(other Bitmap) Bitmap

	// Cardinality returns the number of set bits (unique integers) in the bitmap.
	Cardinality() uint64

	// Reset clears all elements from the bitmap.
	Reset()

	// ForEach calls f for each set bit in the bitmap in ascending order.
	ForEach(f func(uint64))

	// Space returns the space (memory footprint) of the bitmap in bytes.
	Space() uint64
}

// RankSelectBitmap defines a bitmap that also supports Rank and Select queries.
type RankSelectBitmap interface {
	Bitmap
	Rank(x uint64) uint64            // Number of elements <= x
	Select(k uint64) (uint64, error) // The k-th smallest element (1-based)
}


