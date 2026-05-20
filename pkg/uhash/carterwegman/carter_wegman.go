//
// carter_wegman.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// 4 different implementations of the Carter and Wegmann 2-universal hash
// function.
//
// Distributed under terms of the MIT license.
//

// Package carterwegman provides implementations of the carter wegman hash
// functions
package carterwegman

import (
	"encoding/binary"
	"math/rand"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
)

type cw1uni struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
}

type cw2uni struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
}

type cw1unip2 struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
}

type cw2unip2 struct {
	bins int64
	seed int64
	m    uint8
	u    float64
	rng  *rand.Rand
}

const (
	prime       int64 = 9223372036854775783 // Largest prime below 2^63
	mersenne    int64 = 2305843009213693951 // The Mersenne prime 2^61-1
	defaultSeed int64 = 513098431           // Random seed
)

// New1Uni creates a Carter Wegman hash where the only constraint is that the
// number of bins < prime. Two int64 integers are used to generate a hash.
func New1Uni() uhash.Uhash {
	var v *cw1uni = &cw1uni{
		u: 1,
	}
	v.Seed(defaultSeed)
	return v
}

// New2Uni creates a Carter Wegman hash where the only constraint is that the
// number of bins < prime. One int64 integer is used to generate a hash
func New2Uni() uhash.Uhash {
	var v *cw2uni = &cw2uni{
		u: 2,
	}
	v.Seed(defaultSeed)
	return v
}

// New1UniP2 creates a Carter Wegman hash with the precondition that the
// parameter 'bins' is a power of two and bins < mersenne. This precondition
// should speed up the process of hashing significantly due to not using modulo.
// Two int64 integers are used to generate a hash.
func New1UniP2() uhash.Uhash {
	var v *cw1unip2 = &cw1unip2{
		u: 1,
	}
	v.Seed(defaultSeed)
	return v
}

// New2UniP2 creates a Carter Wegman hash with the precondition that the
// parameter 'bins' is a power of two and bins < mersenne. This precondition
// should speed up the process of hashing significantly due to not using modulo.
// One int64 integer is used to generate a hash.
func New2UniP2() uhash.Uhash {
	var v *cw2unip2 = &cw2unip2{
		u: 2,
	}
	v.Seed(defaultSeed)
	return v
}

// Gen generates pseudo-random data, which is used internally in the hash
// function to generate the same hashes given the same parameters. This function
// generates a [16]byte slice
func (v *cw1uni) Gen() (data []byte) {
	var (
		a int64 = int64(1 + v.rng.Int63n(prime-1))
		b int64 = int64(v.rng.Int63n(prime))
	)

	data = make([]byte, 16)

	binary.LittleEndian.PutUint64(data[:8], uint64(a))
	binary.LittleEndian.PutUint64(data[8:], uint64(b))
	return
}

// Gen generates pseudo-random data, which is used internally in the hash
// function to generate the same hashes given the same parameters. This function
// generates a [8]byte slice
func (v *cw2uni) Gen() (data []byte) {
	var a int64 = int64(1 + v.rng.Int63n(prime-1))
	data = make([]byte, 8)
	binary.LittleEndian.PutUint64(data, uint64(a))
	return
}

// Gen generates pseudo-random data, which is used internally in the hash
// function to generate the same hashes given the same parameters. This function
// generates a [16]byte slice
func (v *cw1unip2) Gen() (data []byte) {
	var (
		a int64 = 0x1 | int64(1+v.rng.Int63n(mersenne-1))
		b int64 = int64(v.rng.Int63n(mersenne))
	)

	data = make([]byte, 16)

	binary.LittleEndian.PutUint64(data[:8], uint64(a))
	binary.LittleEndian.PutUint64(data[8:], uint64(b))
	return
}

// Gen generates pseudo-random data, which is used internally in the hash
// function to generate the same hashes given the same parameters. This function
// generates a [8]byte slice
func (v *cw2unip2) Gen() (data []byte) {
	var a int64 = 0x1 | int64(1+v.rng.Int63n(mersenne-1))
	data = make([]byte, 8)
	binary.LittleEndian.PutUint64(data, uint64(a))
	return
}

// Hash generates a hash represented as a int64 and produced using the given
// parameters. The constraints are that data is a [16]byte slice produced from
// the 'Gen' method and that bins < prime
func (v *cw1uni) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data[:8]))
		b int64 = int64(binary.LittleEndian.Uint64(data[8:]))
	)

	return int64(uint64(uint64(a*i+b)%uint64(prime)) % uint64(v.bins))
}

// Hash generates a hash represented as a int64 and produced using the given
// parameters. The constraints are that data is a [8]byte slice produced from
// the 'Gen' method, bins < prime, and bins is a power of two
func (v *cw2uni) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data))
	)

	return int64(uint64(uint64(a*i)%uint64(prime)) % uint64(v.bins))
}

// Hash generates a hash represented as a int64 and produced using the given
// parameters. The constraints are that data is a [16]byte slice produced from
// the 'Gen' method and that bins < prime
func (v *cw1unip2) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data[:8]))
		b int64 = int64(binary.LittleEndian.Uint64(data[8:]))
	)
	return int64(uint64(uint64(a*i+b)&uint64(mersenne)) & uint64(v.bins-1))
}

// Hash generates a hash represented as a int64 and produced using the given
// parameters. The constraints are that data is a [8]byte slice produced from
// the 'Gen' method, bins < prime, and bins is a power of two
func (v *cw2unip2) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data))
	)
	return int64(uint64(uint64(a*i)&uint64(mersenne)) & uint64(v.bins-1))
}

// Sign generates a sign represented as a int8 and produced using the given
// parameters. The constraints are that data is a [16]byte slice produced from
// the 'Gen' method and that bins < prime
func (v *cw1uni) Sign(data []byte, i int64) int8 {
	var (
		a   int64 = int64(binary.LittleEndian.Uint64(data[:8]))
		b   int64 = int64(binary.LittleEndian.Uint64(data[8:]))
		res int64 = int64(uint64(uint64(a*i+b)%uint64(prime)) % uint64(v.bins))
	)

	if res&0x01 == 1 {
		return 1
	}

	return -1
}

// Sign generates a sign represented as a int8 and produced using the given
// parameters. The constraints are that data is a [8]byte slice produced from
// the 'Gen' method, bins < prime, and bins is a power of two
func (v *cw2uni) Sign(data []byte, i int64) int8 {
	var (
		a   int64 = int64(binary.LittleEndian.Uint64(data))
		res int64 = int64(uint64(uint64(a*i)%uint64(prime)) % uint64(v.bins))
	)

	if res&0x01 == 1 {
		return 1
	}

	return -1
}

// Sign generates a sign represented as a int8 and produced using the given
// parameters. The constraints are that data is a [16]byte slice produced from
// the 'Gen' method and that bins < prime
func (v *cw1unip2) Sign(data []byte, i int64) int8 {
	var (
		a   int64 = int64(binary.LittleEndian.Uint64(data[:8]))
		b   int64 = int64(binary.LittleEndian.Uint64(data[8:]))
		res int64 = int64(uint64(uint64(a*i+b)&uint64(mersenne)) & uint64(v.bins-1))
	)

	if res&0x01 == 1 {
		return 1
	}

	return -1
}

// Sign generates a sign represented as a int8 and produced using the given
// parameters. The constraints are that data is a [8]byte slice produced from
// the 'Gen' method, bins < prime, and bins is a power of two
func (v *cw2unip2) Sign(data []byte, i int64) int8 {
	var (
		a   int64 = int64(binary.LittleEndian.Uint64(data))
		res int64 = int64(uint64(uint64(a*i)&uint64(mersenne)) & uint64(v.bins-1))
	)
	if res&0x01 == 1 {
		return 1
	}

	return -1
}

// Seed gives a new seed for the internal random number generator.
func (v *cw1uni) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

// Seed gives a new seed for the internal random number generator.
func (v *cw2uni) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

// Seed gives a new seed for the internal random number generator.
func (v *cw1unip2) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

// Seed gives a new seed for the internal random number generator.
func (v *cw2unip2) Seed(seed int64) {
	v.seed = seed
	if v.rng == nil {
		v.rng = rand.New(rand.NewSource(seed))
	} else {
		v.rng.Seed(seed)
	}
}

// Reset resets the seed of the internal random number generator to the
// original seed
func (v *cw1uni) Reset() {
	v.Seed(defaultSeed)
}

// Reset resets the seed of the internal random number generator to the
// original seed
func (v *cw2uni) Reset() {
	v.Seed(defaultSeed)
}

// Reset resets the seed of the internal random number generator to the
// original seed
func (v *cw1unip2) Reset() {
	v.Seed(defaultSeed)
}

// Reset resets the seed of the internal random number generator to the
// original seed
func (v *cw2unip2) Reset() {
	v.Seed(defaultSeed)
}

// Universal return the universalty of the c-universal hash function
func (v *cw1uni) Universal() float64 {
	return v.u
}

// Universal return the universalty of the c-universal hash function
func (v *cw2uni) Universal() float64 {
	return v.u
}

// Universal return the universalty of the c-universal hash function
func (v *cw1unip2) Universal() float64 {
	return v.u
}

// Universal return the universalty of the c-universal hash function
func (v *cw2unip2) Universal() float64 {
	return v.u
}

// SetBins sets the number of bins
func (v *cw1uni) SetBins(w int64) {
	v.bins = w
}

// SetBins sets the number of bins
func (v *cw2uni) SetBins(w int64) {
	v.bins = w
}

// SetBins sets the number of bins
func (v *cw1unip2) SetBins(w int64) {
	v.bins = w
}

// SetBins sets the number of bins
func (v *cw2unip2) SetBins(w int64) {
	v.bins = w
}

// SetM sets the value M which is the number of bits used to represent the
// number of bins
func (v *cw1uni) SetM(m uint8) {
	v.m = m
}

// SetM sets the value M which is the number of bits used to represent the
// number of bins
func (v *cw2uni) SetM(m uint8) {
	v.m = m
}

// SetM sets the value M which is the number of bits used to represent the
// number of bins
func (v *cw1unip2) SetM(m uint8) {
	v.m = m
}

// SetM sets the value M which is the number of bits used to represent the
// number of bins
func (v *cw2unip2) SetM(m uint8) {
	v.m = m
}
