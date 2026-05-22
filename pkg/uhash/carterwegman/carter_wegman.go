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

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand"
)

type cw1uni struct {
	bins int64
	seed uint64
	m    uint8
	u    float64
	rng  urand.Source
}

type cw2uni struct {
	bins int64
	seed uint64
	m    uint8
	u    float64
	rng  urand.Source
}

type cw1unip2 struct {
	bins int64
	seed uint64
	m    uint8
	u    float64
	rng  urand.Source
}

type cw2unip2 struct {
	bins int64
	seed uint64
	m    uint8
	u    float64
	rng  urand.Source
}

const (
	prime       int64  = 9223372036854775783 // Largest prime below 2^63
	mersenne    int64  = 2305843009213693951 // The Mersenne prime 2^61-1
	defaultSeed uint64 = 513098431           // Random seed
)

// New1Uni creates a Carter Wegman hash.
func New1Uni(rng urand.Source) uhash.Uhash {
	var v *cw1uni = &cw1uni{
		u: 1,
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// New2Uni creates a Carter Wegman hash.
func New2Uni(rng urand.Source) uhash.Uhash {
	var v *cw2uni = &cw2uni{
		u: 2,
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// New1UniP2 creates a Carter Wegman hash.
func New1UniP2(rng urand.Source) uhash.Uhash {
	var v *cw1unip2 = &cw1unip2{
		u: 1,
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// New2UniP2 creates a Carter Wegman hash.
func New2UniP2(rng urand.Source) uhash.Uhash {
	var v *cw2unip2 = &cw2unip2{
		u: 2,
	}
	v.SetSource(rng)
	v.Seed(defaultSeed)
	return v
}

// Gen generates pseudo-random data.
func (v *cw1uni) Gen() (data []byte) {
	var (
		a int64 = int64(1 + (v.rng.Uint64() % uint64(prime-1)))
		b int64 = int64(v.rng.Uint64() % uint64(prime))
	)

	data = make([]byte, 16)

	binary.LittleEndian.PutUint64(data[:8], uint64(a))
	binary.LittleEndian.PutUint64(data[8:], uint64(b))
	return
}

// Gen generates pseudo-random data.
func (v *cw2uni) Gen() (data []byte) {
	var a int64 = int64(1 + (v.rng.Uint64() % uint64(prime-1)))
	data = make([]byte, 8)
	binary.LittleEndian.PutUint64(data, uint64(a))
	return
}

// Gen generates pseudo-random data.
func (v *cw1unip2) Gen() (data []byte) {
	var (
		a int64 = 0x1 | int64(1+(v.rng.Uint64()%uint64(mersenne-1)))
		b int64 = int64(v.rng.Uint64() % uint64(mersenne))
	)

	data = make([]byte, 16)

	binary.LittleEndian.PutUint64(data[:8], uint64(a))
	binary.LittleEndian.PutUint64(data[8:], uint64(b))
	return
}

// Gen generates pseudo-random data.
func (v *cw2unip2) Gen() (data []byte) {
	var a int64 = 0x1 | int64(1+(v.rng.Uint64()%uint64(mersenne-1)))
	data = make([]byte, 8)
	binary.LittleEndian.PutUint64(data, uint64(a))
	return
}

func (v *cw1uni) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data[:8]))
		b int64 = int64(binary.LittleEndian.Uint64(data[8:]))
	)
	return int64(uint64(uint64(a*i+b)%uint64(prime)) % uint64(v.bins))
}

func (v *cw2uni) Hash(data []byte, i int64) int64 {
	var a int64 = int64(binary.LittleEndian.Uint64(data))
	return int64(uint64(uint64(a*i)%uint64(prime)) % uint64(v.bins))
}

func (v *cw1unip2) Hash(data []byte, i int64) int64 {
	var (
		a int64 = int64(binary.LittleEndian.Uint64(data[:8]))
		b int64 = int64(binary.LittleEndian.Uint64(data[8:]))
	)
	return int64(uint64(uint64(a*i+b)&uint64(mersenne)) & uint64(v.bins-1))
}

func (v *cw2unip2) Hash(data []byte, i int64) int64 {
	var a int64 = int64(binary.LittleEndian.Uint64(data))
	return int64(uint64(uint64(a*i)&uint64(mersenne)) & uint64(v.bins-1))
}

func (v *cw1uni) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *cw2uni) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *cw1unip2) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *cw2unip2) Sign(data []byte, i int64) int8 {
	res := v.Hash(data, i)
	if res&0x01 == 1 {
		return 1
	}
	return -1
}

func (v *cw1uni) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *cw2uni) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *cw1unip2) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *cw2unip2) Seed(seed uint64) {
	v.seed = seed
	v.rng.Seed(seed)
}

func (v *cw1uni) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *cw2uni) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *cw1unip2) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *cw2unip2) SetSource(rng urand.Source) {
	v.rng = rng
}

func (v *cw1uni) Reset() {
	v.Seed(defaultSeed)
}

func (v *cw2uni) Reset() {
	v.Seed(defaultSeed)
}

func (v *cw1unip2) Reset() {
	v.Seed(defaultSeed)
}

func (v *cw2unip2) Reset() {
	v.Seed(defaultSeed)
}

func (v *cw1uni) Universal() float64 {
	return v.u
}

func (v *cw2uni) Universal() float64 {
	return v.u
}

func (v *cw1unip2) Universal() float64 {
	return v.u
}

func (v *cw2unip2) Universal() float64 {
	return v.u
}

func (v *cw1uni) SetBins(w int64) {
	v.bins = w
}

func (v *cw2uni) SetBins(w int64) {
	v.bins = w
}

func (v *cw1unip2) SetBins(w int64) {
	v.bins = w
}

func (v *cw2unip2) SetBins(w int64) {
	v.bins = w
}

func (v *cw1uni) SetM(m uint8) {
	v.m = m
}

func (v *cw2uni) SetM(m uint8) {
	v.m = m
}

func (v *cw1unip2) SetM(m uint8) {
	v.m = m
}

func (v *cw2unip2) SetM(m uint8) {
	v.m = m
}
