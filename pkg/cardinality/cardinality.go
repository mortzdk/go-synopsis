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
//
// x is perturbed by a fixed odd constant before mixing so that x=0 - a
// value common in real streams (counters, default zero values, empty
// keys) - does not hit the finalizer's own degenerate fixed point: every
// step of the unperturbed finalizer (xor-shift, multiply) maps 0 to 0, so
// HashUint64(0) used to equal 0 exactly, handing every register-based
// cardinality estimator built on this hash a hash value with an all-zero
// bit pattern. Adding a constant first is a bijection (mod 2^64), so it
// does not change the output distribution for uniformly-distributed
// inputs; it only relabels which input maps to which output, moving the
// trivial fixed point away from the one input value real streams
// routinely contain.
func HashUint64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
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
