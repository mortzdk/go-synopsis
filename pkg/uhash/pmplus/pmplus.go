//
// pmplus.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// PMPlus implementation.
// Reference: "Universal Hashing with P+M" by Dietzfelbinger et al.
//
// Distributed under terms of the MIT license.
//

// Package pmplus provides implementation of the PMPlus hash function.
package pmplus

import (
	"encoding/binary"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type pmplus struct {
	bins int64
	seed uint64
	m    uint8
	u    float64
	rng  urand.Source
}

const (
	defaultSeed uint64 = 726354821
	prime       uint64 = 2305843009213693951 // Mersenne prime 2^61-1
)

// New creates a PMPlus implementation.
func New(rng urand.Source) uhash.Uhash {
	v := &pmplus{
		u: 1.0,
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

func (v *pmplus) Hash(data []byte, i int64) int64 {
	a := binary.LittleEndian.Uint64(data[:8])
	b := binary.LittleEndian.Uint64(data[8:])

	res := (a*uint64(i) + b) % prime
	return int64(res % uint64(v.bins))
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
	v.bins = w
}

func (v *pmplus) SetM(m uint8) {
	v.m = m
}
