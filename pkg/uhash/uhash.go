//
// Uhash.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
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

// MagicDiv precomputes a "division by invariant integer" reduction for a
// runtime-variable, non-power-of-two divisor d, so that n % d can be
// computed exactly (bit-for-bit identical to what a hardware DIVQ produces)
// via a 64x64->128 multiply-high and a shift instead of an actual division.
//
// Reference: Granlund & Montgomery, "Division by Invariant Integers using
// Multiplication" (PLDI 1994); see also Hacker's Delight (2nd ed.), ch. 10,
// and the open-source libdivide library (https://libdivide.com, zlib
// license), whose branching unsigned-64-bit algorithm this mirrors exactly.
// This is purely an internal reduction technique shared by every uhash
// family that falls back to a non-power-of-two bin count - it is NOT
// Lemire's biased (x*d)>>64 range-reduction trick (which changes the output
// distribution and must never be substituted here).
type MagicDiv struct {
	d     uint64
	magic uint64
	shift uint8
	add   bool
	p2    bool
}

// NewMagicDiv precomputes the constants needed to replace a runtime "n % d"
// with a multiply-and-shift reduction. d is clamped to 1 if given as 0.
func NewMagicDiv(d uint64) MagicDiv {
	if d == 0 {
		d = 1
	}

	if d&(d-1) == 0 {
		// Power of two: a plain mask reduction is exact and needs no magic
		// multiply at all.
		return MagicDiv{d: d, p2: true}
	}

	floorLog2D := uint(bits.Len64(d)) - 1
	hi := uint64(1) << floorLog2D

	// proposedM = floor(2^(64+floorLog2D) / d), via a 128-bit-by-64-bit
	// division: the dividend (hi:lo) = (1<<floorLog2D):0 represents
	// 2^(64+floorLog2D). This is safe (no quotient overflow) because d is
	// not a power of two here, so d > 2^floorLog2D == hi, which is exactly
	// bits.Div64's no-panic precondition (y > hi).
	proposedM, rem := bits.Div64(hi, 0, d)

	add := false
	if e := d - rem; e >= hi {
		// The floorLog2D-bit magic constant doesn't fit; fall back to the
		// general 65-bit algorithm: double the already-computed
		// quotient/remainder (for 2^(floorLog2D+1)) and correct, marking the
		// "add" correction path used at reduction time.
		proposedM += proposedM
		twiceRem := rem + rem
		if twiceRem >= d || twiceRem < rem {
			proposedM++
		}
		add = true
	}

	return MagicDiv{d: d, magic: proposedM + 1, shift: uint8(floorLog2D), add: add}
}

// Rem returns n % d, bit-for-bit identical to the hardware-division result,
// computed via the precomputed magic multiplier instead of an actual
// division.
func (md MagicDiv) Rem(n uint64) uint64 {
	if md.p2 {
		return n & (md.d - 1)
	}

	hi, _ := bits.Mul64(md.magic, n)

	var q uint64
	if md.add {
		t := ((n - hi) >> 1) + hi
		q = t >> md.shift
	} else {
		q = hi >> md.shift
	}
	return n - q*md.d
}
