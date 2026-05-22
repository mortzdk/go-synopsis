//
// tabulation_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package tabulation

import (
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

func TestTabulationUniversal(t *testing.T) {
	h := New(xorshift.New(42))

	if h.Universal() != 1 {
		t.Error(
			"Tabulation",
			"should be",
			1,
			"universal",
			"got",
			h.Universal(),
		)
		return
	}
}

func TestTabulationHash(t *testing.T) {
	testHash(t, New(xorshift.New(42)), 128, "Tabulation")
}

func TestTabulationSign(t *testing.T) {
	testSign(t, New(xorshift.New(42)), 128, "Tabulation")
}

func BenchmarkTabulationGen(b *testing.B) {
	benchmarkGen(b, New(xorshift.New(42)), 128)
}

func BenchmarkTabulationHash(b *testing.B) {
	benchmarkHash(b, New(xorshift.New(42)), 128)
}

func BenchmarkTabulationSign(b *testing.B) {
	benchmarkSign(b, New(xorshift.New(42)), 128)
}
