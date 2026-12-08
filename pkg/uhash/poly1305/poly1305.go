//
// poly1305.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Poly1305 implementation.
// Reference: "The Poly1305-AES Message-Authentication Code" by Daniel J. Bernstein.
//
// Distributed under terms of the MIT license.
//

// Package poly1305 provides implementation of the Poly1305 hash function.
package poly1305

import (
	"encoding/binary"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type poly struct {
	bins   int64
	seed   uint64
	m      uint8
	u      float64
	rng    urand.Source
	isP2   bool
	rem264 uint64
}

const (
	defaultSeed uint64 = 192837465
)

// New creates a Poly1305 implementation.
func New(rng urand.Source) uhash.Uhash {
	v := &poly{
		u:    1.0,
		bins: 1,
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// Gen generates pseudo-random data. The multiplier r is forced odd: Hash/Sign
// implement Dietzfelbinger-style multiply-shift hashing (h(x) = (r*x+s) mod 2^64,
// reduced to bins), whose universality guarantee requires r to be invertible mod
// 2^64 - i.e. odd. An even r collapses the low output bit for every input (Sign
// would then return the same value regardless of input), since multiplying by an
// even r can never produce an odd product.
func (v *poly) Gen() (data []byte) {
	data = make([]byte, 16)
	binary.LittleEndian.PutUint64(data[:8], v.rng.Uint64()|1)
	binary.LittleEndian.PutUint64(data[8:], v.rng.Uint64())
	return
}

func (v *poly) Hash(data []byte, i int64) int64 {
	r := binary.LittleEndian.Uint64(data[:8])
	s := binary.LittleEndian.Uint64(data[8:])
	ui := uint64(i)

	hi, lo := bits.Mul64(r, ui)
	lo, carry := bits.Add64(lo, s, 0)
	hi, _ = bits.Add64(hi, 0, carry)

	if v.isP2 {
		// Top bits, not low bits: with an odd multiplier r, h = r*x+s mod
		// 2^64 has low bits that barely mix - e.g. for x a multiple of
		// 2^62, h's low 61 bits equal s's low 61 bits regardless of r, so
		// masking the low m bits collided deterministically for any such
		// pair (confirmed via TestPoly1305UniversalityCollisionRate: i=0
		// and i=1<<62 always collided). The top bits of a multiply-shift
		// product are the ones with the universality guarantee - this
		// mirrors pkg/uhash/carterwegman's cw1uni/cw2uni P2 branch.
		return int64(lo >> (64 - v.m))
	}

	hi2, lo2 := bits.Mul64(hi, v.rem264)
	lo3, carry2 := bits.Add64(lo2, lo, 0)
	hi3, _ := bits.Add64(hi2, 0, carry2)

	// Now (hi3, lo3) < bins * 2^64, so Div64 is safe.
	//
	// This is intentionally still a hardware DIVQ (bits.Div64), not the
	// libdivide-style magic-multiplier reduction used by the other
	// non-power-of-two uhash families (pkg/uhash.MagicDiv, wired into
	// carterwegman/multiplyshift/pmplus/tabulation/twistedtabulation). Those
	// all reduce a single 64-bit value modulo bins; this reduces a genuine
	// 128-bit dividend (hi3:lo3) modulo a 64-bit bins. Deriving a correct
	// magic multiplier for a 128-bit-by-64-bit division requires a
	// materially different (and considerably more error-prone) derivation -
	// effectively a 128-bit mulhi against a >64-bit magic constant - and
	// getting it subtly wrong at edge values would silently corrupt every
	// Hash() result for non-power-of-two bins. Per this package's own
	// optimization review, the risk of an unverified 128-bit magic-number
	// derivation outweighs the win here, so this call site is left as-is;
	// the other five families (64-bit-dividend case) were converted instead.
	_, rem := bits.Div64(hi3, lo3, uint64(v.bins))
	return int64(rem)
}

func (v *poly) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *poly) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *poly) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *poly) Reset() {
	v.Seed(v.seed)
}

func (v *poly) Universal() float64 {
	return v.u
}

func (v *poly) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	bins := uint64(w)
	v.isP2 = (bins & (bins - 1)) == 0
	v.rem264 = (^uint64(0)%bins + 1) % bins
}

func (v *poly) SetM(m uint8) {
	v.m = m
}

func (v *poly) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}
