//
// MultiplyShift.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package multiplyshift provides implementations of the multiply-shift hash
// functions
package multiplyshift

import (
	"encoding/binary"
	"math/rand"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

type ms1uni struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
}

type ms2uni struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
}

const (
	defaultSeed int64 = 28375283438 // Random seed
)

// New1Uni creates a Multiply-Shift hash with the precondition that the
// parameter 'bins' is a power of two. Two uint64 integers are used to generate
// a hash.
func New1Uni() uhash.Uhash {
	var v *ms1uni = &ms1uni{
		u: 1,
	}
	v.Seed(defaultSeed)
	return v
}

// New2Uni creates a Multiply-Shift hash with the precondition that the
// parameter 'bins' is a power of two. One uint64 integer is used to generate a
// hash.
func New2Uni() uhash.Uhash {
	var v *ms2uni = &ms2uni{
		u: 2,
	}
	v.Seed(defaultSeed)
	return v
}

// Gen generates pseudo-random data, which is used internally in the hash
// function to generate the same hashes given the same parameters. This function
// generates a [16]byte slice
func (v *ms1uni) Gen() (data []byte) {
	var (
		a int64 = int64(0x1) | v.rng.Int63()
		b int64 = int64(v.rng.Int63n(int64(uint64(1 << uint64(64-v.m)))))
	)
	data = make([]byte, 16)

	binary.LittleEndian.PutUint64(data[:8], uint64(a))
	binary.LittleEndian.PutUint64(data[8:], uint64(b))

	return
}

// Gen generates pseudo-random data, which is used internally in the hash
// function to generate the same hashes given the same parameters. This function
// generates a [8]byte slice
func (v *ms2uni) Gen() (data []byte) {
	var a int64 = int64(0x1) | v.rng.Int63()
	data = make([]byte, 8)
	binary.LittleEndian.PutUint64(data, uint64(a))
	return
}

// Hash generates a hash represented as a uint64 and produced using the given
// parameters. The constraints are that data is a [16]byte slice produced from
// the 'Gen' method.
func (v *ms1uni) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data[:8]))
		b int64 = int64(binary.LittleEndian.Uint64(data[8:]))
	)
	return int64(uint64(a*i+b) >> (64 - v.m))
}

// Hash generates a hash represented as a uint64 and produced using the given
// parameters. The constraints are that data is a [8]byte slice produced from
// the 'Gen' method.
func (v *ms2uni) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data))
	)
	return int64(uint64(a*i) >> (64 - v.m))
}

// Sign generates a sign represented as a int8. The constraints are that data
// is a [16]byte slice produced from the 'Gen' method.
func (v *ms1uni) Sign(data []byte, i int64) int8 {
	var (
		a   int64 = int64(binary.LittleEndian.Uint64(data[:8]))
		b   int64 = int64(binary.LittleEndian.Uint64(data[8:]))
		res int64 = int64(uint64(a*i+b) >> (64 - v.m))
	)

	if res&0x01 == 1 {
		return 1
	}

	return -1
}

// Sign generates a sign represented as a int8. The constraints are that data
// is a [8]byte slice produced from the 'Gen' method.
func (v *ms2uni) Sign(data []byte, i int64) int8 {
	var (
		a   int64 = int64(binary.LittleEndian.Uint64(data))
		res int64 = int64(uint64(a*i) >> (64 - v.m))
	)

	if res&0x01 == 1 {
		return 1
	}

	return -1
}

// Seed gives a new seed for the internal random number generator.
func (v *ms1uni) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

// Seed gives a new seed for the internal random number generator.
func (v *ms2uni) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

// Reset resets the seed of the internal random number generator to the
// original seed
func (v *ms1uni) Reset() {
	v.Seed(defaultSeed)
}

// Reset resets the seed of the internal random number generator to the
// original seed
func (v *ms2uni) Reset() {
	v.Seed(defaultSeed)
}

// Universal returns the universalty of the c-universal hash function
func (v *ms1uni) Universal() float64 {
	return v.u
}

// Universal returns the universalty of the c-universal hash function
func (v *ms2uni) Universal() float64 {
	return v.u
}

// SetBins sets the number of bins
func (v *ms1uni) SetBins(w int64) {
	v.bins = w
}

// SetBins sets the number of bins
func (v *ms2uni) SetBins(w int64) {
	v.bins = w
}

// SetM sets the value M which is the number of bits used to represent the
// number of bins
func (v *ms1uni) SetM(m uint8) {
	v.m = m
}

// SetM sets the value M which is the number of bits used to represent the
// number of bins
func (v *ms2uni) SetM(m uint8) {
	v.m = m
}
