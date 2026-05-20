//
// pmplus.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// PM+ (Polynomial Multiplication Plus) Universal Hashing implementation.
// Leverages Mersenne prime 2^61-1 for efficient modular reduction.
// Reference: "Regular and almost universal hashing: an efficient implementation"
// by Daniel Lemire et al.
//
// Distributed under terms of the MIT license.
//

package pmplus

import (
	"encoding/binary"
	"math/rand"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

type pm struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
	a    uint64
	b    uint64
}

const (
	p           uint64 = (1 << 61) - 1
	defaultSeed int64  = 314159265
)

// New creates a new PM+ hash instance.
func New() uhash.Uhash {
	v := &pm{
		u: 1.0,
	}
	v.Seed(defaultSeed)
	return v
}

// Gen generates two random parameters a and b.
func (v *pm) Gen() []byte {
	data := make([]byte, 16)

	binary.LittleEndian.PutUint64(data[:8], (uint64(v.rng.Int63())%(p-1))+1)
	binary.LittleEndian.PutUint64(data[8:], uint64(v.rng.Int63())%p)
	return data
}

// Hash hashes a 64-bit integer using (ax + b) mod p.
func (v *pm) Hash(data []byte, i int64) int64 {
	if len(data) < 16 {
		return 0
	}

	a := binary.LittleEndian.Uint64(data[:8])
	b := binary.LittleEndian.Uint64(data[8:])
	x := uint64(i)
	// (ax + b)
	// We need 128-bit intermediate product.
	// Since we are in Go, we can use big.Int or do it manually.
	// For 64-bit a and x, the product can be 128-bit.

	// Fast reduction for Mersenne prime 2^61-1:
	// y mod (2^61 - 1) = (y & (2^61 - 1)) + (y >> 61)

	// To avoid full 128-bit mul, we can use the property of a and x being < 2^61.
	// But our interface uses int64 (can be > 2^61).

	// Let's use a simpler but still correct approach for 64-bit Go.
	// We'll compute low and high 64-bit words of a*x.

	var aLo, aHi uint64 = a & 0xFFFFFFFF, a >> 32
	var xLo, xHi uint64 = x & 0xFFFFFFFF, x >> 32

	var prodLo uint64 = aLo * xLo
	var mid1 uint64 = aHi * xLo
	var mid2 uint64 = aLo * xHi
	var prodHi uint64 = aHi * xHi

	var mid uint64 = mid1 + mid2
	if mid < mid1 { // overflow
		prodHi += (1 << 32)
	}

	prodHi += mid >> 32
	prodLo += mid << 32
	if prodLo < (mid << 32) {
		prodHi++
	}

	// Now we have (prodHi << 64) + prodLo.
	// Reduce modulo 2^61-1:
	// (H << 64 + L) = (H << 3 + L) mod 2^61-1 ?? No.
	// (H << 64) = H * 2^64 = H * 2^3 * 2^61 = H * 8 * 1 = 8H mod 2^61-1.

	h := (prodHi << 3) | (prodLo >> 61)
	l := prodLo & p
	val := h + l
	// val can still be slightly > p
	if val >= p {
		val -= p
	}

	// Add b
	val = (val + (b & p))
	val = (val & p) + (val >> 61)
	if val >= p {
		val -= p
	}

	return int64(val % uint64(v.bins))
}

func (v *pm) Sign(data []byte, i int64) int8 {
	h := v.Hash(data, i)
	if h&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *pm) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

func (v *pm) Reset() {
	v.Seed(v.seed)
}

func (v *pm) Universal() float64 {
	return v.u
}

func (v *pm) SetBins(w int64) {
	v.bins = w
}

func (v *pm) SetM(m uint8) {
	v.m = m
}
