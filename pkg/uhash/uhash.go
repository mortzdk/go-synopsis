//
// Uhash.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// An interface used to define methods of c-universal hash functions.
// https://en.wikipedia.org/wiki/Universal_hashing
//
// Distributed under terms of the MIT license.
//

// Package uhash provides interfaces for c-universal hash functions
package uhash

import (
	"math/bits"

	"github.com/mortzdk/go-synopsis/pkg/urand"
)

// Uhash is the common interface implemented by all c-universal hash functions
type Uhash interface {
	// Gen generates data that should be used in the Hash method
	Gen() []byte

	// Seed applies a new seed to the internal random number generator
	Seed(uint64)

	// SetSource sets the internal random number generator source
	SetSource(urand.Source)

	// Hash hashes a value i from the universe [2^63] -> [bins] using data, m
	// and d
	Hash([]byte, int64) int64

	// Sign hashes a value i from the universe [2^63] -> {1,-1}
	Sign([]byte, int64) int8

	// Reset resets the seed of the c-universal hash function to its original
	// value
	Reset()

	// Universal returns a number indication the universalty of the hash
	// function
	Universal() float64

	// Sets the number of bins
	SetBins(int64)

	// Sets the value M which is the number of bits used to represent the
	// number of bins
	SetM(uint8)

	// The space used by the hash function
	Space() uint64
}

// Uint64ToM extracts the amount of bits needed to represent the w. This is
// intentionally not math.Floor(math.Log2(w))+1
func Uint64ToM(w int64) uint8 {
	if w <= 0 {
		return 1
	}
	return uint8(bits.Len64(uint64(w - 1)))
}
