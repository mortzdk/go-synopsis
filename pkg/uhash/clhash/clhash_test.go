//
// clhash_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package clhash

import (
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

func TestCLHASHUniversal(t *testing.T) {
	h := New(mwc.New(42))

	if h.Universal() != 1 {
		t.Error(
			"CLHASH",
			"should be",
			1,
			"universal",
			"got",
			h.Universal(),
		)
		return
	}
}

func TestCLHASHHash(t *testing.T) {
	testHash(t, New(mwc.New(42)), 128, "CLHASH")
}

func TestCLHASHSign(t *testing.T) {
	testSign(t, New(mwc.New(42)), 128, "CLHASH")
}

// TestCLHASHSetBinsZeroNoPanic reproduces a divide-by-zero panic: the
// constructor didn't initialize bins before this fix, and SetBins(w) with
// w <= 0 stored that value as-is, so the first Hash call divided by bins == 0.
func TestCLHASHSetBinsZeroNoPanic(t *testing.T) {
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
