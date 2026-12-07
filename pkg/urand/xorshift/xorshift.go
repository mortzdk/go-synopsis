//
// xorshift.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package xorshift

// Xorshift implementation of a random number generator.
//
// Grounded in: "Xorshift RNGs" (Marsaglia, 2003). The shift triple (13, 7, 17) matches
// the paper's own recommended 64-bit example code exactly.
type Xorshift struct {
	state uint64
}

// New creates a new Xorshift implementation of a random number generator.
func New(seed uint64) *Xorshift {
	x := &Xorshift{}
	x.Seed(seed)
	return x
}

// Seed initializes the generator with a given seed.
func (x *Xorshift) Seed(seed uint64) {
	if seed == 0 {
		seed = 0x8888888888888888
	}
	x.state = seed
}

// Uint64 returns a random 64-bit unsigned integer using bitwise operations.
func (x *Xorshift) Uint64() uint64 {
	x.state ^= x.state << 13
	x.state ^= x.state >> 7
	x.state ^= x.state << 17
	return x.state
}

// Float64 returns a random float64 in the range [0, 1).
func (x *Xorshift) Float64() float64 {
	return float64(x.Uint64()>>11) * (1.0 / (1 << 53))
}
