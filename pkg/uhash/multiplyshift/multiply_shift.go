//
// MultiplyShift.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package multiplyshift provides implementations of the multiply-shift hash
// functions
package multiplyshift

import (
	"encoding/binary"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type ms1uni struct {
	bins  int64
	seed  uint64
	m     uint8
	u     float64
	rng   urand.Source
	isP2  bool
	magic uhash.MagicDiv
}

type ms2uni struct {
	bins  int64
	seed  uint64
	m     uint8
	u     float64
	rng   urand.Source
	isP2  bool
	magic uhash.MagicDiv
}

const (
	defaultSeed uint64 = 28375283438 // Random seed
)

// New1Uni creates a Multiply-Shift hash.
func New1Uni(rng urand.Source) uhash.Uhash {
	var v *ms1uni = &ms1uni{
		u:     1,
		bins:  1,
		magic: uhash.NewMagicDiv(1),
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// New2Uni creates a Multiply-Shift hash.
func New2Uni(rng urand.Source) uhash.Uhash {
	var v *ms2uni = &ms2uni{
		u:     2,
		bins:  1,
		magic: uhash.NewMagicDiv(1),
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

func (v *ms1uni) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

func (v *ms2uni) updateIsP2() {
	v.isP2 = v.m > 0 && (uint64(1)<<v.m) == uint64(v.bins)
}

// Gen generates pseudo-random data.
func (v *ms1uni) Gen() (data []byte) {
	var (
		a int64 = int64(0x1) | int64(v.rng.Uint64()>>1)
		b int64 = int64(v.rng.Uint64() >> uint64(v.m))
	)
	data = make([]byte, 16)

	binary.LittleEndian.PutUint64(data[:8], uint64(a))
	binary.LittleEndian.PutUint64(data[8:], uint64(b))

	return
}

// Gen generates pseudo-random data.
func (v *ms2uni) Gen() (data []byte) {
	var a int64 = int64(0x1) | int64(v.rng.Uint64()>>1)
	data = make([]byte, 8)
	binary.LittleEndian.PutUint64(data, uint64(a))
	return
}

// Hash generates a hash.
func (v *ms1uni) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data[:8]))
		b int64 = int64(binary.LittleEndian.Uint64(data[8:]))
	)
	res := uint64(a*i + b)
	if v.isP2 {
		return int64(res >> (64 - v.m))
	}
	return int64(v.magic.Rem(res))
}

// Hash generates a hash.
func (v *ms2uni) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data))
	)
	res := uint64(a * i)
	if v.isP2 {
		return int64(res >> (64 - v.m))
	}
	return int64(v.magic.Rem(res))
}

// Sign generates a sign.
func (v *ms1uni) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

// Sign generates a sign.
func (v *ms2uni) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

// Seed gives a new seed for the internal random number generator.
func (v *ms1uni) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

// Seed gives a new seed for the internal random number generator.
func (v *ms2uni) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *ms1uni) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *ms2uni) SetSource(rng urand.Source) {
	v.rng = rng
}

// Reset resets the seed.
func (v *ms1uni) Reset() {
	v.Seed(defaultSeed)
}

// Reset resets the seed.
func (v *ms2uni) Reset() {
	v.Seed(defaultSeed)
}

// Universal returns the universalty.
func (v *ms1uni) Universal() float64 {
	return v.u
}

// Universal returns the universalty.
func (v *ms2uni) Universal() float64 {
	return v.u
}

// SetBins sets the number of bins.
func (v *ms1uni) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.magic = uhash.NewMagicDiv(uint64(w))
	v.updateIsP2()
}

// SetBins sets the number of bins.
func (v *ms2uni) SetBins(w int64) {
	if w <= 0 {
		w = 1
	}
	v.bins = w
	v.magic = uhash.NewMagicDiv(uint64(w))
	v.updateIsP2()
}

// SetM sets the value M.
func (v *ms1uni) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

// SetM sets the value M.
func (v *ms2uni) SetM(m uint8) {
	v.m = m
	v.updateIsP2()
}

func (v *ms1uni) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}

func (v *ms2uni) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}
