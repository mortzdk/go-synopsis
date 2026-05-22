//
// multiply_shift_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

// Package carterwegman provides implementations of the carter wegman hash
// functions
package multiplyshift

import (
	"encoding/binary"
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

const (
	EPSILON float64 = 0.05
	RUNS    int64   = 10000000
)

func testGen(t *testing.T, hash uhash.Uhash, w int64, name string) {
	var (
		data []byte
		a    int64
		b    int64
		j    int64
		o    int64
		m    uint8 = uhash.Uint64ToM(w)
	)

	pow := math.Pow(2, float64(64-m))

	// Config hash function
	hash.SetBins(w)
	hash.SetM(m)

	for j = 0; j < RUNS; j++ {
		data = hash.Gen()

		o = int64(len(data) / 8)
		a = int64(binary.LittleEndian.Uint64(data[:8]))

		if a&1 == 0 {
			t.Error(
				name,
				"for",
				"a",
				"expected",
				"a to be odd",
				"got",
				a,
			)
			return
		}

		if o == 2 {
			b = int64(binary.LittleEndian.Uint64(data[8:]))

			if b > int64(pow) {
				t.Error(
					name,
					"with 2^w-M",
					int64(pow),
					"expected",
					"b < 2^w-M",
					"got",
					b,
				)
				return
			}
		}
	}
}

func testHash(t *testing.T, hash uhash.Uhash, w int64, name string) {
	var (
		data []byte
		c    []uint64
		j    int64
		m    uint8 = uhash.Uint64ToM(w)
	)

	// Config hash function
	hash.SetBins(w)
	hash.SetM(m)

	data = hash.Gen()

	c = make([]uint64, w)
	for j = 0; j < RUNS; j++ {
		c[hash.Hash(data, rand.Int63())]++
	}

	for j = 0; j < w; j++ {
		var exp float64 = float64(RUNS / w)
		var err float64 = (math.Abs(exp - float64(c[j]))) / exp

		if err >= EPSILON {
			t.Error(
				name,
				"sampled",
				exp,
				"expected",
				"error of rng to be less than",
				EPSILON,
				"",
				err,
			)
			return
		}
	}
}

func testSign(t *testing.T, hash uhash.Uhash, w int64, name string) {
	var (
		data []byte
		j    int64
		m    uint8 = uhash.Uint64ToM(w)
		v    int64
		err  float64
	)

	// Config hash function
	hash.SetBins(w)
	hash.SetM(m)

	data = hash.Gen()
	for j = 0; j < RUNS; j++ {
		v += int64(hash.Sign(data, rand.Int63()))
	}

	err = math.Abs(float64(v)) / float64(RUNS)
	if err >= EPSILON {
		t.Error(
			name,
			"sampled signs",
			"expected",
			"error of rng to be less than or equal to",
			EPSILON,
			"got",
			err,
		)
		return
	}
}

func benchmarkGen(b *testing.B, hash uhash.Uhash, w int64) {
	var (
		m uint8 = uhash.Uint64ToM(w)
	)

	// Config hash function
	hash.SetBins(w)
	hash.SetM(m)

	for b.Loop() {
		hash.Gen()
	}
}

func benchmarkHash(b *testing.B, hash uhash.Uhash, w int64) {
	var (
		data []byte
		m    uint8 = uhash.Uint64ToM(w)
	)

	// Config hash function
	hash.SetBins(w)
	hash.SetM(m)

	data = hash.Gen()
	for b.Loop() {
		hash.Hash(data, rand.Int63())
	}
}

func benchmarkSign(b *testing.B, hash uhash.Uhash, w int64) {
	var (
		data []byte
		m    uint8 = uhash.Uint64ToM(w)
	)

	// Config hash function
	hash.SetBins(w)
	hash.SetM(m)

	data = hash.Gen()
	for b.Loop() {
		hash.Sign(data, rand.Int63())
	}
}

func TestMultiplyShiftUniversal(t *testing.T) {
	h1 := New1Uni(xorshift.New(42))
	h2 := New2Uni(xorshift.New(42))

	if h1.Universal() != 1 {
		t.Error(
			"1Uni",
			"should be",
			1,
			"universal",
			"got",
			h1.Universal(),
		)
		return
	}

	if h2.Universal() != 2 {
		t.Error(
			"2Uni",
			"should be",
			2,
			"universal",
			"got",
			h2.Universal(),
		)
		return
	}
}

func TestMultiplyShiftGen(t *testing.T) {
	testGen(t, New1Uni(xorshift.New(42)), 128, "1Uni")
	testGen(t, New2Uni(xorshift.New(42)), 128, "2Uni")
}

func TestMultiplyShiftHash(t *testing.T) {
	testHash(t, New1Uni(xorshift.New(42)), 128, "1Uni")
	testHash(t, New2Uni(xorshift.New(42)), 128, "2Uni")
}

func TestMultiplyShiftSign(t *testing.T) {
	testSign(t, New1Uni(xorshift.New(42)), 128, "1Uni")
	testSign(t, New2Uni(xorshift.New(42)), 128, "2Uni")
}

func TestMultiplyShiftSeedAndReset(t *testing.T) {
	h1 := New1Uni(xorshift.New(42))
	h2 := New2Uni(xorshift.New(42))

	h1.Seed(1337)
	h2.Seed(1337)

	h1.Reset()
	h2.Reset()

	// TODO: check reset of hash generates same hashes
}

func BenchmarkMultiplyShift1UniGen(b *testing.B) {
	benchmarkGen(b, New1Uni(xorshift.New(42)), 128)
}

func BenchmarkMultiplyShift2UniGen(b *testing.B) {
	benchmarkGen(b, New2Uni(xorshift.New(42)), 128)
}

func BenchmarkMultiplyShift1UniHash(b *testing.B) {
	benchmarkHash(b, New1Uni(xorshift.New(42)), 128)
}

func BenchmarkMultiplyShift2UniHash(b *testing.B) {
	benchmarkHash(b, New2Uni(xorshift.New(42)), 128)
}

func BenchmarkMultiplyShift1UniSign(b *testing.B) {
	benchmarkSign(b, New1Uni(xorshift.New(42)), 128)
}

func BenchmarkMultiplyShift2UniSign(b *testing.B) {
	benchmarkSign(b, New2Uni(xorshift.New(42)), 128)
}
