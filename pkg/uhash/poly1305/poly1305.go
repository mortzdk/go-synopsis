//
// poly1305.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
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
	bins int64
	seed uint64
	m    uint8
	u    float64
	rng  urand.Source
}

const (
	defaultSeed uint64 = 192837465
)

// New creates a Poly1305 implementation.
func New(rng urand.Source) uhash.Uhash {
	v := &poly{
		u: 1.0,
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// Gen generates pseudo-random data.
func (v *poly) Gen() (data []byte) {
	data = make([]byte, 16)
	binary.LittleEndian.PutUint64(data[:8], v.rng.Uint64())
	binary.LittleEndian.PutUint64(data[8:], v.rng.Uint64())
	return
}

func (v *poly) Hash(data []byte, i int64) int64 {
	r := binary.LittleEndian.Uint64(data[:8])
	s := binary.LittleEndian.Uint64(data[8:])
	ui := uint64(i)
	bins := uint64(v.bins)

	hi, lo := bits.Mul64(r, ui)
	lo, carry := bits.Add64(lo, s, 0)
	hi, _ = bits.Add64(hi, 0, carry)

	// Since r*i + s can be up to ~2^128, and bins can be small,
	// bits.Div64(hi, lo, bins) will panic if the quotient overflows 64 bits (hi >= bins).
	// We use the property: (hi * 2^64 + lo) % bins = (hi * (2^64 % bins) + lo) % bins

	// R = 2^64 % bins
	// 2^64 % bins = (^uint64(0) % bins + 1) % bins
	rem264 := (^uint64(0)%bins + 1) % bins

	hi2, lo2 := bits.Mul64(hi, rem264)
	lo3, carry2 := bits.Add64(lo2, lo, 0)
	hi3, _ := bits.Add64(hi2, 0, carry2)

	// Now (hi3, lo3) < bins * 2^64, so Div64 is safe.
	_, rem := bits.Div64(hi3, lo3, bins)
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
	v.bins = w
}

func (v *poly) SetM(m uint8) {
	v.m = m
}

func (v *poly) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}
