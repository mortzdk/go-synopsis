//
// cardinality.go
//
// An interface defining approximate cardinality estimators.
//
// Distributed under terms of the MIT license.
//

// Package cardinality provides interfaces and implementations for distinct count estimation.
package cardinality

// Estimator defines the common interface for distinct value counting algorithms.
type Estimator interface {
	// Add adds a 64-bit integer item to the estimator.
	Add(item uint64)

	// AddBytes adds a byte slice item to the estimator.
	AddBytes(item []byte)

	// Estimate returns the current estimated cardinality of unique elements.
	Estimate() uint64

	// Reset resets the estimator to its initial state.
	Reset()

	// Space returns the memory footprint of the estimator in bytes.
	Space() uint64
}

// HashUint64 applies a 64-bit MurmurHash3 finalizer mixer to distribute bits uniformly.
func HashUint64(x uint64) uint64 {
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	x *= 0xc4ceb9fe1a85ec53
	x ^= x >> 33
	return x
}

// HashBytes computes a 64-bit FNV-1a hash.
func HashBytes(data []byte) uint64 {
	var hash uint64 = 14695981039346656037
	for _, b := range data {
		hash ^= uint64(b)
		hash *= 1099511628211
	}
	return hash
}
