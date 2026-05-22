//
// urand.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package urand provides high-performance random number generators.
package urand

// Source is the interface that all random number generators in this package must implement.
type Source interface {
	// Uint64 returns a random 64-bit unsigned integer.
	Uint64() uint64
	// Float64 returns a random float64 in the range [0, 1).
	Float64() float64
	// Seed initializes the generator with a given seed.
	Seed(seed uint64)
}

const (
	// MaxUint64Inv is 1.0 / (2^64)
	MaxUint64Inv = 1.0 / 18446744073709551616.0
	// MaxUint32Inv is 1.0 / (2^32)
	MaxUint32Inv = 1.0 / 4294967296.0
)
