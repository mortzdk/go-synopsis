//
// twisted_tabulation.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Twisted Tabulation Hashing implementation.
// Reference: "Twisted Tabulation Hashing" by Mihai Pătrașcu and Mikkel
// Thorup (SODA 2013, pp. 209-228). The construction here follows equation
// (9) of M. Thorup's survey "Fast and Powerful Hashing using Tabulation"
// (arXiv:1505.01523), which restates the original SODA paper's scheme:
//
//	A key x = (x0, x1, ..., x7) is a head character x0 and a tail
//	(x1, ..., x7). For i = 1..7, a "twister" table Twi : Σ -> Σ and an
//	ordinary hash table Hi : Σ -> R are applied to each tail character,
//	giving a combined twister t = Tw1[x1] xor ... xor Tw7[x7] and a tail
//	hash h_{>0} = H1[x1] xor ... xor H7[x7]. The head's own table H0 is
//	never twisted and is indexed by the *twisted* head character x0 xor t
//	instead of the raw x0. The final hash is h_{>0} xor H0[x0 xor t].
//
// Splitting each h*_i into two independent tables (Twi, Hi) rather than one
// table of (twister, hash) pairs is mathematically equivalent: a uniformly
// random function into a product space Σ x R is the same distribution as
// two independent uniformly random functions into Σ and R respectively, so
// XOR-combining their outputs separately and then combining those sums is
// identical to XOR-combining the pairs and splitting afterwards.
//
// As the survey notes, twisting is a permutation of the key space (a
// single-round Feistel permutation with simple tabulation as the round
// function), so twisted tabulation inherits every property of simple
// tabulation that holds regardless of concrete key values - including its
// 3-independence and its exact 1/m pairwise collision bound (Universal()
// below) - while additionally satisfying Theorem 5's far more general
// Chernoff-style concentration bound (error u^-gamma instead of simple
// tabulation's m^-gamma, which matters when m is small, e.g. m=2 for a
// coin toss), not reflected in the single Universal() scalar.
//
// Distributed under terms of the MIT license.
//

// Package twistedtabulation provides implementation of Twisted Tabulation
// Hashing.
package twistedtabulation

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
	defaultSeed uint64 = 123456789
)

// New creates a Twisted Tabulation Hashing implementation.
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

// mainTableBytes holds the 8 ordinary hash tables H0..H7 (one per byte of a
// 64-bit key), identical in layout to pkg/uhash/tabulation's single table
// set: 8 tables of 256 uint64 entries.
const mainTableBytes = 8 * 256 * 8

// twisterTableBytes holds the 7 twister tables Tw1..Tw7 (one per non-head
// byte; the head, table index 0, has no twister), each 256 single-byte
// entries.
const twisterTableBytes = 7 * 256

// tableBytes is the exact total size of data Gen() produces and Hash()
// requires.
const tableBytes = mainTableBytes + twisterTableBytes

// Gen generates pseudo-random data: the 8 main tables followed by the 7
// twister tables.
func (v *tab) Gen() (data []byte) {
	data = make([]byte, tableBytes)
	for i := 0; i < mainTableBytes; i += 8 {
		binary.LittleEndian.PutUint64(data[i:i+8], v.rng.Uint64())
	}
	for i := mainTableBytes; i < tableBytes; i += 8 {
		end := i + 8
		if end > tableBytes {
			end = tableBytes
		}
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], v.rng.Uint64())
		copy(data[i:end], buf[:])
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
	main := (*[8][256]uint64)(unsafe.Pointer(&data[0]))
	twist := (*[7][256]byte)(unsafe.Pointer(&data[mainTableBytes]))

	x0 := uint8(val)
	x1 := uint8(val >> 8)
	x2 := uint8(val >> 16)
	x3 := uint8(val >> 24)
	x4 := uint8(val >> 32)
	x5 := uint8(val >> 40)
	x6 := uint8(val >> 48)
	x7 := uint8(val >> 56)

	// Tail hash h_{>0} and combined twister t, per equation (9).
	hTail := main[1][x1] ^ main[2][x2] ^ main[3][x3] ^ main[4][x4] ^
		main[5][x5] ^ main[6][x6] ^ main[7][x7]
	t := twist[0][x1] ^ twist[1][x2] ^ twist[2][x3] ^ twist[3][x4] ^
		twist[4][x5] ^ twist[5][x6] ^ twist[6][x7]

	// Twisted head lookup: h0[x0 xor t].
	h := hTail ^ main[0][x0^t]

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

// Universal returns 1.0: twisting is a permutation of the key space, so
// twisted tabulation inherits simple tabulation's exact 1/m pairwise
// collision bound for any two distinct keys (see the package doc comment).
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
