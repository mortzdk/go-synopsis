//
// tabulation.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Tabulation Hashing implementation.
// Reference: "The Power of Simple Tabulation Hashing" by Mihai Pătrașcu and
// Mikkel Thorup (2011): a key viewed as c=8 bytes is hashed to
// T1[x1] xor ... xor T8[x8] across 8 random tables, one per byte, giving
// 3-independence (proven only, not 4-independence).
//
// Distributed under terms of the MIT license.
//

// Package tabulation provides implementation of Tabulation Hashing.
package tabulation

import (
	"encoding/binary"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type tab struct {
	bins  int64
	seed  uint64
	m     uint8
	u     float64
	rng   urand.Source
	isP2  bool
	magic uhash.MagicDiv
}

const (
	defaultSeed uint64 = 987654321
)

// New creates a Tabulation Hashing implementation.
func New(rng urand.Source) uhash.Uhash {
	v := &tab{
		u:     1.0,
		bins:  1,
		magic: uhash.NewMagicDiv(1),
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// tableBytes is the exact size of data Gen() produces and Hash() requires:
// 8 tables of 256 uint64s (one table per 8-bit chunk of a 64-bit key).
const tableBytes = 8 * 256 * 8

// Gen generates pseudo-random data.
func (v *tab) Gen() (data []byte) {
	data = make([]byte, tableBytes)
	for i := 0; i < tableBytes; i += 8 {
		binary.LittleEndian.PutUint64(data[i:i+8], v.rng.Uint64())
	}
	return
}

func (v *tab) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

func (v *tab) Hash(data []byte, i int64) int64 {
	if len(data) < tableBytes {
		return 0
	}
	val := uint64(i)
	table := (*[8][256]uint64)(unsafe.Pointer(&data[0]))
	h := table[0][uint8(val)] ^
		table[1][uint8(val>>8)] ^
		table[2][uint8(val>>16)] ^
		table[3][uint8(val>>24)] ^
		table[4][uint8(val>>32)] ^
		table[5][uint8(val>>40)] ^
		table[6][uint8(val>>48)] ^
		table[7][uint8(val>>56)]

	if v.isP2 {
		return int64(h & uint64(v.bins-1))
	}
	return int64(v.magic.Rem(h))
}

func (v *tab) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *tab) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *tab) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *tab) Reset() {
	v.Seed(v.seed)
}

func (v *tab) Universal() float64 {
	return v.u
}

func (v *tab) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.magic = uhash.NewMagicDiv(uint64(w))
	v.updateIsP2()
}

func (v *tab) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

func (v *tab) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}
