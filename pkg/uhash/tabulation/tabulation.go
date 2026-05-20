//
// tabulation.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Tabulation Hashing implementation.
// Provides 3-independence and is very fast when tables fit in L1 cache.
// Reference: "Tabulation-based 5-independent hashing" by Pătrașcu and Thorup.
//
// Distributed under terms of the MIT license.
//

package tabulation

import (
	"encoding/binary"
	"math/rand"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

type tabulation struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
}

const (
	defaultSeed int64 = 987654321
)

// New creates a new Tabulation hash.
func New() uhash.Uhash {
	v := &tabulation{
		u: 1.0, // Standard tabulation is universal
	}
	v.Seed(defaultSeed)
	return v
}

// Gen generates the random tables for the hash function.
func (v *tabulation) Gen() []byte {
	data := make([]byte, 16384)
	for i := 0; i < 8; i++ {
		for j := 0; j < 256; j++ {
			binary.LittleEndian.PutUint64(data[(i*256+j)*8:], uint64(v.rng.Int63())|(uint64(v.rng.Intn(2))<<63))
		}
	}
	return data
}

// Hash hashes a 64-bit integer using the random tables.
// The 'data' parameter is expected to be the output of Gen().
func (v *tabulation) Hash(data []byte, i int64) int64 {
	var (
		tables *[8][256]uint64
		hash   uint64
	)

	if len(data) < 16384 {
		return 0
	}

	tables = (*[8][256]uint64)(unsafe.Pointer(&data[0]))

	val := uint64(i)

	// XOR lookups for each of the 8 bytes
	hash ^= tables[0][uint8(val)]
	hash ^= tables[1][uint8(val>>8)]
	hash ^= tables[2][uint8(val>>16)]
	hash ^= tables[3][uint8(val>>24)]
	hash ^= tables[4][uint8(val>>32)]
	hash ^= tables[5][uint8(val>>40)]
	hash ^= tables[6][uint8(val>>48)]
	hash ^= tables[7][uint8(val>>56)]

	return int64(hash % uint64(v.bins))
}

// Sign returns a random sign {1, -1} based on the hash.
func (v *tabulation) Sign(data []byte, i int64) int8 {
	h := v.Hash(data, i)
	if h&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *tabulation) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

func (v *tabulation) Reset() {
	v.Seed(v.seed)
}

func (v *tabulation) Universal() float64 {
	return v.u
}

func (v *tabulation) SetBins(w int64) {
	v.bins = w
}

func (v *tabulation) SetM(m uint8) {
	v.m = m
}
