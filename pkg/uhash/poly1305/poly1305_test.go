//
// poly1305_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package poly1305

import (
	"encoding/binary"
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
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

func TestPoly1305(t *testing.T) {
	h := New(mwc.New(42))
	testHash(t, h, 128, "Poly1305")
	testSign(t, h, 128, "Poly1305")
}

func TestPoly1305Methods(t *testing.T) {
	h := New(mwc.New(0))
	h.SetBins(100)
	h.SetM(10)

	if h.Universal() != 1.0 {
		t.Errorf("Universal: expected 1.0, got %f", h.Universal())
	}

	h.Reset()

	data := h.Gen()
	if len(data) != 16 {
		t.Errorf("Gen: expected 16 bytes, got %d", len(data))
	}

	val := h.Hash(data, 1)
	if val < 0 || val >= 100 {
		t.Errorf("Hash: value %d out of bounds [0, 100)", val)
	}

	sign := h.Sign(data, 1)
	if sign != 1 && sign != -1 {
		t.Errorf("Sign: expected 1 or -1, got %d", sign)
	}
}

// TestPoly1305SetBinsZeroNoPanic reproduces a divide-by-zero panic: the
// constructor didn't initialize bins before this fix, and SetBins(w) with
// w <= 0 stored that value as-is, so the first Hash call (via bits.Div64)
// divided by bins == 0.
func TestPoly1305SetBinsZeroNoPanic(t *testing.T) {
	h := New(mwc.New(42))
	data := h.Gen()
	if res := h.Hash(data, 1); res != 0 {
		t.Errorf("Hash with default bins got %d, want 0", res)
	}

	for _, w := range []int64{0, -1, -1000} {
		h.SetBins(w)
		if res := h.Hash(data, 1); res != 0 {
			t.Errorf("SetBins(%d): Hash got %d, want 0 (clamped to 1 bin)", w, res)
		}
	}
}

// evenRNG is a stub urand.Source that always yields an even Uint64, to
// reproduce the even-r bias deterministically regardless of the real RNG's
// current output sequence.
type evenRNG struct{ v uint64 }

func (e *evenRNG) Uint64() uint64   { e.v += 2; return e.v }
func (e *evenRNG) Float64() float64 { return 0 }
func (e *evenRNG) Seed(uint64)      {}

// TestPoly1305EvenRNoSignBias reproduces a sign-balance collapse: Hash/Sign
// implement Dietzfelbinger-style multiply-shift hashing, whose universality
// guarantee requires the multiplier r to be odd (invertible mod 2^64).
// Before this fix, Gen() took r straight from the RNG with no parity
// constraint; whenever the RNG produced an even value for r (reproduced here
// via evenRNG, and previously observed in practice from a real MWC sequence),
// every Sign() call returned the exact same value regardless of input,
// since multiplying by an even r can never produce an odd product.
func TestPoly1305EvenRNoSignBias(t *testing.T) {
	h := New(&evenRNG{})
	h.SetBins(128)
	h.SetM(uhash.Uint64ToM(128))
	data := h.Gen()

	if binary.LittleEndian.Uint64(data[:8])&1 != 1 {
		t.Fatal("Gen(): r is not odd despite an even-only RNG source")
	}

	const runs = 100000
	var balance int64
	for i := int64(0); i < runs; i++ {
		balance += int64(h.Sign(data, i))
	}
	err := math.Abs(float64(balance)) / float64(runs)
	if err >= EPSILON {
		t.Errorf("Sign() balance error = %f, want < %f (even r should not collapse Sign to a constant)", err, EPSILON)
	}
}
