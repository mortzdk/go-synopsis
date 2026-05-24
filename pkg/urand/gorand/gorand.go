//
// gorand.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package gorand

import "math/rand"

// GoRand is a wrapper around the standard library's rand.Rand.
type GoRand struct {
	rng *rand.Rand
}

// New creates a new GoRand instance using the standard library's math/rand.
func New(seed uint64) *GoRand {
	return &GoRand{
		rng: rand.New(rand.NewSource(int64(seed))),
	}
}

// Seed initializes the generator with a given seed.
func (g *GoRand) Seed(seed uint64) {
	g.rng.Seed(int64(seed))
}

// Uint64 returns a random 64-bit unsigned integer.
func (g *GoRand) Uint64() uint64 {
	return g.rng.Uint64()
}

// Float64 returns a random float64 in the range [0, 1).
func (g *GoRand) Float64() float64 {
	return float64(g.rng.Uint64()>>11) * (1.0 / (1 << 53))
}
