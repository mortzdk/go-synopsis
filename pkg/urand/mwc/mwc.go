//
// mwc.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package mwc

import "github.com/mortzdk/go-synopsis/pkg/urand"

// MWC (Multiply-with-Carry) implementation of a random number generator.
type MWC struct {
	i1 uint32
	i2 uint32
}

// New creates a new MWC (Multiply-with-Carry) generator.
func New(seed uint64) *MWC {
	m := &MWC{}
	m.Seed(seed)
	return m
}

// Seed initializes the generator with a given seed.
func (m *MWC) Seed(seed uint64) {
	m.i1 = uint32(seed)
	m.i2 = uint32(seed >> 32)
	// Avoid 0
	if m.i1 == 0 {
		m.i1 = 36969
	}
	if m.i2 == 0 {
		m.i2 = 18000
	}
}

// Uint32 returns a random 32-bit unsigned integer.
func (m *MWC) Uint32() uint32 {
	m.i1 = 36969*(m.i1&0xFFFF) + (m.i1 >> 16)
	m.i2 = 18000*(m.i2&0xFFFF) + (m.i2 >> 16)
	return (m.i1 << 16) ^ (m.i2 & 0xFFFF)
}

// Uint64 returns a random 64-bit unsigned integer.
func (m *MWC) Uint64() uint64 {
	// Combine two Uint32 calls for a 64-bit result
	return (uint64(m.Uint32()) << 32) | uint64(m.Uint32())
}

// Float64 returns a random float64 in the range [0, 1).
func (m *MWC) Float64() float64 {
	return float64(m.Uint32()) * urand.MaxUint32Inv
}
