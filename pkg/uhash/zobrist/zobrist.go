//
// zobrist.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Zobrist Hashing implementation.
// Reference: "A New Hashing Method With Application for Game Playing" by
// Albert L. Zobrist (University of Wisconsin-Madison TR #88, 1970): XOR
// together one random 64-bit value per set bit of the key. This is a
// linear map over GF(2) (a random Toeplitz-style matrix), so it is
// exactly XOR/pairwise universal (Universal()=1.0, verified directly),
// but - unlike general simple tabulation hashing with alphabets of size
// > 2 - it is NOT 3-independent: for any x, y with z = x xor y, Hash(z)
// always equals Hash(x) xor Hash(y) by linearity, which a true 3-wise
// independent family must not guarantee.
//
// Distributed under terms of the MIT license.
//

// Package zobrist provides implementation of Zobrist Hashing.
package zobrist

import (
	"encoding/binary"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type zob struct {
	bins int64
	seed uint64
	m    uint8
	u    float64
	rng  urand.Source
	isP2 bool
}

const (
	defaultSeed uint64 = 1122334455
)

// New creates a Zobrist Hashing implementation.
func New(rng urand.Source) uhash.Uhash {
	v := &zob{
		u:    1.0,
		bins: 1,
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// Gen generates pseudo-random data.
func (v *zob) Gen() (data []byte) {
	// Zobrist for 64-bit keys needs 64 * 8 bytes (each bit gets a 64-bit random value)
	dataSize := 64 * 8
	data = make([]byte, dataSize)
	for i := 0; i < dataSize; i += 8 {
		binary.LittleEndian.PutUint64(data[i:i+8], v.rng.Uint64())
	}
	return
}

func (v *zob) Hash(data []byte, i int64) int64 {
	val := uint64(i)
	var h uint64
	for j := uint(0); j < 64; j++ {
		offset := j * 8
		word := binary.LittleEndian.Uint64(data[offset : offset+8])
		// mask is all-ones when bit j of val is set, all-zeros otherwise -
		// branchless equivalent of "if bit set, XOR in word". Unary minus on
		// an unsigned value wraps modulo 2^64 (Go spec), so -(uint64(1))
		// yields 0xFFFF...FFFF and -(uint64(0)) yields 0. This computes
		// exactly the same final h as the original branchy loop for every
		// input - Zobrist is an exact XOR of the random words selected by
		// set bits of val, and this only changes how that selection is
		// computed, avoiding the ~50% data-dependent branch misprediction
		// the original "if (val>>j)&1 == 1" loop paid on every call.
		mask := -((val >> j) & 1)
		h ^= word & mask
	}

	if v.isP2 {
		return int64(h & uint64(v.bins-1))
	}
	return int64(h % uint64(v.bins))
}

func (v *zob) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *zob) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *zob) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *zob) Reset() {
	v.Seed(v.seed)
}

func (v *zob) Universal() float64 {
	return v.u
}

func (v *zob) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

func (v *zob) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.updateIsP2()
}

func (v *zob) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

func (v *zob) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}
