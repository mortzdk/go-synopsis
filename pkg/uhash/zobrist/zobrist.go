//
// zobrist.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Zobrist Hashing implementation for 64-bit integers.
// Similar to Tabulation Hashing but using 16-bit chunks for fewer XORs.
// Reference: "A New Hashing Method" by Albert Zobrist (1970).
//
// Distributed under terms of the MIT license.
//

package zobrist

import (
	"encoding/binary"
	"math/rand"
	"unsafe"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

type zobrist struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
}

const (
	defaultSeed int64 = 543210987
)

// New creates a new Zobrist hash.
func New() uhash.Uhash {
	v := &zobrist{
		u: 1.0,
	}
	v.Seed(defaultSeed)
	return v
}

// Gen generates the random tables for the hash function.
// 4 tables * 65536 entries * 8 bytes = 2,097,152 bytes.
func (v *zobrist) Gen() []byte {
	data := make([]byte, 2097152)
	for i := 0; i < 4; i++ {
		for j := 0; j < 65536; j++ {
			binary.LittleEndian.PutUint64(data[(i*65536+j)*8:], uint64(v.rng.Int63())|(uint64(v.rng.Intn(2))<<63))
		}
	}
	return data
}

func (v *zobrist) Hash(data []byte, i int64) int64 {
	var (
		hash   uint64
		tables *[4][65536]uint64
	)

	if len(data) < 2097152 {
		return 0
	}

	tables = (*[4][65536]uint64)(unsafe.Pointer(&data[0]))

	val := uint64(i)

	// XOR lookups for each of the 4 16-bit chunks
	hash ^= tables[0][uint16(val)]
	hash ^= tables[1][uint16(val>>16)]
	hash ^= tables[2][uint16(val>>32)]
	hash ^= tables[3][uint16(val>>48)]

	return int64(hash % uint64(v.bins))
}

func (v *zobrist) Sign(data []byte, i int64) int8 {
	h := v.Hash(data, i)
	if h&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *zobrist) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

func (v *zobrist) Reset() {
	v.Seed(v.seed)
}

func (v *zobrist) Universal() float64 {
	return v.u
}

func (v *zobrist) SetBins(w int64) {
	v.bins = w
}

func (v *zobrist) SetM(m uint8) {
	v.m = m
}
