//
// urand.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package urand provides high-performance random number generators.
package urand

import "math/bits"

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

// Intn returns a random integer in the range [0, n) using the provided source.
// It uses the high-bits of product method for speed.
func Intn(src Source, n int) int {
	if n <= 0 {
		return 0
	}
	hi, _ := bits.Mul64(src.Uint64(), uint64(n))
	return int(hi)
}

// Shuffle shuffles the given slice in-place using the provided source and the
// Fisher-Yates algorithm.
func Shuffle[T any](src Source, values []T) {
	n := len(values)
	for i := n - 1; i > 0; i-- {
		j := Intn(src, i+1)
		values[i], values[j] = values[j], values[i]
	}
}
