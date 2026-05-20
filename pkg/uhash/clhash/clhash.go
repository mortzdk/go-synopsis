//
// clhash.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// CLHASH implementation for 64-bit inputs.
// Leverages Carry-less Multiplication (CLMUL) for high performance.
// Reference: "Speeding up universal hashing using carry-less multiplication"
// by Daniel Lemire and Owen Kaser.
//
// Distributed under terms of the MIT license.
//

package clhash

import (
	"encoding/binary"
	"math/rand"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

type clh struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
}

const (
	defaultSeed int64 = 123456789
)

// New creates a new CLHASH instance.
func New() uhash.Uhash {
	v := &clh{
		u: 1.0,
	}
	v.Seed(defaultSeed)
	return v
}

// Gen generates two 64-bit random words (16 bytes) to be used as keys.
func (v *clh) Gen() []byte {
	data := make([]byte, 16)
	binary.LittleEndian.PutUint64(data[:8], uint64(v.rng.Int63())|(uint64(v.rng.Intn(2))<<63))
	binary.LittleEndian.PutUint64(data[8:], uint64(v.rng.Int63())|(uint64(v.rng.Intn(2))<<63)|1)
	return data
}

// Hash hashes a 64-bit integer using CLMUL and polynomial reduction.
func (v *clh) Hash(data []byte, i int64) int64 {
	if len(data) < 16 {
		// Fallback or panic if data is insufficient
		return 0
	}

	k1 := binary.LittleEndian.Uint64(data[:8])
	k2 := binary.LittleEndian.Uint64(data[8:])
	m1 := uint64(i)

	// NH-like construction: (m1 ^ k1) * k2
	// For 64-bit input, we use one message word and two key words.
	lo, hi := clmul(m1^k1, k2)

	// Reduction modulo x^64 + x^7
	// clhash_reduce: low ^ (high << 7) ^ (high >> (64 - 7))
	hash := lo ^ (hi << 7) ^ (hi >> 57)

	return int64(hash % uint64(v.bins))
}

// Sign returns a random sign {1, -1} based on the hash.
func (v *clh) Sign(data []byte, i int64) int8 {
	h := v.Hash(data, i)
	if h&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *clh) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

func (v *clh) Reset() {
	v.Seed(v.seed)
}

func (v *clh) Universal() float64 {
	return v.u
}

func (v *clh) SetBins(w int64) {
	v.bins = w
}

func (v *clh) SetM(m uint8) {
	v.m = m
}
