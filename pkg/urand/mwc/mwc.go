//
// mwc.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package mwc

import (
	"math/bits"
)

// MWC (Multiply-with-Carry) implementation of a 64-bit random number generator.
// Based on George Marsaglia's MWC.
type MWC struct {
	x uint64
	c uint64
}

// New creates a new MWC (Multiply-with-Carry) generator.
func New(seed uint64) *MWC {
	m := &MWC{}
	m.Seed(seed)
	return m
}

// Seed initializes the generator with a given seed.
func (m *MWC) Seed(seed uint64) {
	if seed == 0 {
		seed = 0x8888888888888888
	}
	// Use Xorshift to derive the two 64-bit state words from a single seed
	m.x = seed
	m.x ^= m.x << 13
	m.x ^= m.x >> 7
	m.x ^= m.x << 17
	m.c = m.x
	m.x ^= m.x << 13
	m.x ^= m.x >> 7
	m.x ^= m.x << 17
}

// Uint32 returns a random 32-bit unsigned integer.
func (m *MWC) Uint32() uint32 {
	return uint32(m.Uint64() >> 32)
}

// Uint64 returns a random 64-bit unsigned integer.
func (m *MWC) Uint64() uint64 {
	// MWC multiplier from Marsaglia: a = 4294967118
	const a uint64 = 4294967118
	hi, lo := bits.Mul64(a, m.x)
	m.x, lo = bits.Add64(lo, m.c, 0)
	m.c, _ = bits.Add64(hi, 0, lo) // Correct carry propagation
	return m.x
}

// Float64 returns a random float64 in the range [0, 1).
func (m *MWC) Float64() float64 {
	// Use 53 bits for precision
	return float64(m.Uint64()>>11) * (1.0 / (1 << 53))
}
