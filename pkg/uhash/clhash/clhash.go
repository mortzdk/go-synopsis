//
// clhash.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// CLHASH implementation for 64-bit inputs.
// Leverages Carry-less Multiplication (CLMUL) for high performance.
// Reference: "Faster 64-bit universal hashing using carry-less
// multiplications" by Daniel Lemire and Owen Kaser (arXiv:1503.03465,
// Journal of Cryptographic Engineering, 2016): h(x) = (k1 (x) x) mod p,
// for the carry-less product (x) and p = 2^64 + 27 (Lemma 6), affinized
// with an XOR'd k2. The 128-bit carry-less product is reduced via the
// paper's Lemma 6/Algorithm 4 "modulo" step: z = hi (x) 27, w = z's high
// part (degree <= 3 bits), result = lo xor (z mod 2^64) xor (w (x) 27).
//
// Distributed under terms of the MIT license.
//

// Package clhash provides high-performance universal hashing using PCLMULQDQ.
package clhash

import (
	"encoding/binary"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type clh struct {
	bins int64
	seed uint64
	m    uint8
	u    float64
	rng  urand.Source
	isP2 bool
}

const (
	defaultSeed uint64 = 827364123
)

// New creates a CLHASH implementation.
func New(rng urand.Source) uhash.Uhash {
	v := &clh{
		u:    1.0,
		bins: 1,
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// Gen generates pseudo-random data.
func (v *clh) Gen() (data []byte) {
	// CLHASH needs 16 bytes (two 64-bit keys)
	data = make([]byte, 16)
	binary.LittleEndian.PutUint64(data[:8], v.rng.Uint64())
	binary.LittleEndian.PutUint64(data[8:], v.rng.Uint64())
	return
}

func (v *clh) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

// clhashR is the Lemma 6 constant r for the irreducible polynomial
// p = 2^64 + r = 2^64 + 2^4 + 2^3 + 2 + 1 used by CLHASH's reduction.
const clhashR = 27

// Hash hashes a value using CLMUL.
func (v *clh) Hash(data []byte, i int64) int64 {
	k1 := binary.LittleEndian.Uint64(data[:8])
	k2 := binary.LittleEndian.Uint64(data[8:])

	lo, hi := clmul(uint64(i), k1)

	// Reduce the 128-bit carry-less product x=hi:lo modulo p=2^64+27, per
	// Lemire & Kaser's Lemma 6 / Algorithm 4 "modulo" step: 2^64 = r
	// (mod p), so x mod p = (hi (x) r) xor lo, and the top few bits of
	// that product (degree <= 3) are themselves reduced the same way.
	zlo, zhi := clmul(hi, clhashR)
	wlo, _ := clmul(zhi, clhashR)
	res := lo ^ zlo ^ wlo ^ k2

	if v.isP2 {
		return int64(res >> (64 - v.m))
	}
	return int64(res % uint64(v.bins))
}

// Sign hashes a value to {1, -1}.
func (v *clh) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

// Seed gives a new seed.
func (v *clh) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *clh) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *clh) Reset() {
	v.Seed(v.seed)
}

func (v *clh) Universal() float64 {
	return v.u
}

func (v *clh) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.updateIsP2()
}

func (v *clh) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

func (v *clh) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}
