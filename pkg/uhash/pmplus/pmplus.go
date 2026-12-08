//
// pmplus.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// PMPlus implementation.
// Reference: "Regular and almost universal hashing: an efficient
// implementation" by Daniel Lemire, Dmytro Ivanchykhin, and Sergey
// Ignatchenko (2017): the affine PM+-Multilinear family h(x)=(ax+b) mod p
// over a pseudo-Mersenne prime p, here specialized to the actual Mersenne
// prime p=2^61-1 (the paper's own kappa=0 case), which is 1/(p-1-kappa)-
// almost universal - indistinguishable from the ideal c=1.0 at this p.
//
// Distributed under terms of the MIT license.
//

// Package pmplus provides implementation of the PMPlus hash function.
package pmplus

import (
	"encoding/binary"
	"math/bits"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type pmplus struct {
	bins  int64
	seed  uint64
	m     uint8
	u     float64
	rng   urand.Source
	isP2  bool
	magic uhash.MagicDiv
}

const (
	defaultSeed uint64 = 726354821
	prime       uint64 = 2305843009213693951 // Mersenne prime 2^61-1
)

// New creates a PMPlus implementation.
func New(rng urand.Source) uhash.Uhash {
	v := &pmplus{
		u:     1.0,
		bins:  1,
		magic: uhash.NewMagicDiv(1),
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// Gen generates pseudo-random data.
func (v *pmplus) Gen() (data []byte) {
	data = make([]byte, 16)
	binary.LittleEndian.PutUint64(data[:8], v.rng.Uint64()%prime)
	binary.LittleEndian.PutUint64(data[8:], v.rng.Uint64()%prime)
	return
}

func (v *pmplus) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

func (v *pmplus) Hash(data []byte, i int64) int64 {
	a := binary.LittleEndian.Uint64(data[:8])
	b := binary.LittleEndian.Uint64(data[8:])
	ui := uint64(i)

	hi, lo := bits.Mul64(a, ui)
	lo, carry := bits.Add64(lo, b, 0)
	hi, _ = bits.Add64(hi, 0, carry)

	// Reduction modulo p = 2^61 - 1
	// 2^61 = p + 1 => 2^64 = 8p + 8 = 8 (mod p)
	// X = hi * 2^64 + lo = 8 * hi + lo (mod p)
	h2, l2 := bits.Mul64(hi, 8)
	lo, carry = bits.Add64(lo, l2, 0)
	hi, _ = bits.Add64(0, h2, carry)

	// hi is at most 8
	lo, carry = bits.Add64(lo, hi*8, 0)
	if carry != 0 {
		lo += 8
	}

	res := (lo & prime) + (lo >> 61)
	if res >= prime {
		res -= prime
	}
	if v.isP2 {
		return int64(res & uint64(v.bins-1))
	}
	return int64(v.magic.Rem(res))
}

func (v *pmplus) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *pmplus) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *pmplus) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *pmplus) Reset() {
	v.Seed(v.seed)
}

func (v *pmplus) Universal() float64 {
	return v.u
}

func (v *pmplus) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.magic = uhash.NewMagicDiv(uint64(w))
	v.updateIsP2()
}

func (v *pmplus) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

func (v *pmplus) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}
