//
// poly1305.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Poly1305-based Universal Hashing implementation for 64-bit inputs.
// Reference: "The Poly1305-AES message-authentication code" by Daniel J. Bernstein.
//
// Distributed under terms of the MIT license.
//

package poly1305

import (
	"encoding/binary"
	"math/big"
	"math/rand"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

type poly struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
	p    *big.Int
	r    *big.Int
}

const (
	defaultSeed int64 = 1122334455
)

// New creates a new Poly1305-based hash.
func New() uhash.Uhash {
	v := &poly{
		u: 1.0,
		p: new(big.Int).Sub(new(big.Int).Exp(big.NewInt(2), big.NewInt(130), nil), big.NewInt(5)),
	}
	v.Seed(defaultSeed)
	return v
}

// Gen generates a 128-bit key 'r'.
func (v *poly) Gen() []byte {
	data := make([]byte, 16)
	binary.LittleEndian.PutUint64(data[:8], uint64(v.rng.Int63())|(uint64(v.rng.Intn(2))<<63))
	binary.LittleEndian.PutUint64(data[8:], uint64(v.rng.Int63())|(uint64(v.rng.Intn(2))<<63))

	// Bernstein's "clamping" for Poly1305:
	// r[3], r[7], r[11], r[15] &= 15;
	// r[4], r[8], r[12] &= 252;
	data[3] &= 15
	data[7] &= 15
	data[11] &= 15
	data[15] &= 15
	data[4] &= 252
	data[8] &= 252
	data[12] &= 252

	return data
}

func (v *poly) Hash(data []byte, i int64) int64 {
	if len(data) < 16 {
		return 0
	}

	r := new(big.Int).SetBytes(data)
	m := big.NewInt(i)
	// (m * r) % p
	hash := new(big.Int).Mul(m, r)
	hash.Mod(hash, v.p)

	// Result reduced to 64 bits for bins
	res := hash.Int64()

	return int64(uint64(res) % uint64(v.bins))
}

func (v *poly) Sign(data []byte, i int64) int8 {
	h := v.Hash(data, i)
	if h&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *poly) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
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
