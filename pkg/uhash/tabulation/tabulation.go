//
// tabulation.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Tabulation Hashing implementation.
// Reference: "Tabulation Hashing with 64-bit Keys and 32-bit Hashes" by Mikkel Thorup.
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
	bins int64
	seed uint64
	m    uint8
	u    float64
	rng  urand.Source
}

const (
	defaultSeed uint64 = 987654321
)

// New creates a Tabulation Hashing implementation.
func New(rng urand.Source) uhash.Uhash {
	v := &tab{
		u: 1.0,
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// Gen generates pseudo-random data.
func (v *tab) Gen() (data []byte) {
	// Simple tabulation uses 256 * 8 = 2048 bytes for each 8-bit chunk of key
	// For 64-bit key, we need 8 tables of 256 uint64s.
	dataSize := 8 * 256 * 8
	data = make([]byte, dataSize)
	for i := 0; i < dataSize; i += 8 {
		binary.LittleEndian.PutUint64(data[i:i+8], v.rng.Uint64())
	}
	return
}

func (v *tab) Hash(data []byte, i int64) int64 {
	val := uint64(i)
	var h uint64
	for j := uint(0); j < 8; j++ {
		chunk := uint8(val >> (j * 8))
		offset := (j * 256 * 8) + (uint(chunk) * 8)
		h ^= binary.LittleEndian.Uint64(data[offset : offset+8])
	}
	return int64(h % uint64(v.bins))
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
	v.bins = w
}

func (v *tab) SetM(m uint8) {
	v.m = m
}

func (v *tab) Space() uint64 {
	return uint64(unsafe.Sizeof(*v))
}
