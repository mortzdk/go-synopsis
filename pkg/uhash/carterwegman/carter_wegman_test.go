//
// carter_wegman_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package carterwegman provides implementations of the carter wegman hash
// functions
package carterwegman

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

func testGen(t *testing.T, hash uhash.Uhash, w int64, name string) {
	var (
		data []byte
		a    int64
		b    int64
		j    int64
		o    int64
		m    uint8 = uhash.Uint64ToM(w)
	)

	// Config hash function
	hash.SetBins(w)
	hash.SetM(m)

	for j = 0; j < RUNS; j++ {
		data = hash.Gen()

		o = int64(len(data) / 8)
		a = int64(binary.LittleEndian.Uint64(data[:8]))

		if a == 0 {
			t.Error(
				name,
				"for",
				"a",
				"expected",
				"a > 0",
				"got",
				a,
			)
			return
		}

		if a > prime {
			t.Error(
				name,
				"with prime",
				prime,
				"expected",
				"a < prime",
				"got",
				a,
			)
			return
		}

		if o == 2 {
			b = int64(binary.LittleEndian.Uint64(data[8:]))

			if b > prime {
				t.Error(
					name,
					"with prime",
					prime,
					"expected",
					"b < prime",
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

func TestCarterWegmanUniversal(t *testing.T) {
	h1 := New1Uni(mwc.New(42))
	h2 := New1UniP2(mwc.New(42))
	h3 := New2Uni(mwc.New(42))
	h4 := New2UniP2(mwc.New(42))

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

	if h2.Universal() != 1 {
		t.Error(
			"1UniP2",
			"should be",
			1,
			"universal",
			"got",
			h2.Universal(),
		)
		return
	}

	if h3.Universal() != 2 {
		t.Error(
			"2Uni",
			"should be",
			2,
			"universal",
			"got",
			h3.Universal(),
		)
		return
	}

	if h4.Universal() != 2 {
		t.Error(
			"2UniP2",
			"should be",
			2,
			"universal",
			"got",
			h4.Universal(),
		)
		return
	}
}

func TestCarterWegmanGen(t *testing.T) {
	testGen(t, New1Uni(mwc.New(42)), 100, "1Uni")
	testGen(t, New1UniP2(mwc.New(42)), 128, "1UniP2")
	testGen(t, New2Uni(mwc.New(42)), 100, "2Uni")
	testGen(t, New2UniP2(mwc.New(42)), 128, "2UniP2")
}

func TestCarterWegmanHash(t *testing.T) {
	testHash(t, New1Uni(mwc.New(42)), 100, "1Uni")
	testHash(t, New1UniP2(mwc.New(42)), 128, "1UniP2")
	testHash(t, New2Uni(mwc.New(42)), 100, "2Uni")
	testHash(t, New2UniP2(mwc.New(42)), 128, "2UniP2")
}

func TestCarterWegmanSign(t *testing.T) {
	testSign(t, New1Uni(mwc.New(42)), 100, "1Uni")
	testSign(t, New1UniP2(mwc.New(42)), 128, "1UniP2")
	testSign(t, New2Uni(mwc.New(42)), 100, "2Uni")
	testSign(t, New2UniP2(mwc.New(42)), 128, "2UniP2")
}

// TestCarterWegmanSetBinsZeroNoPanic reproduces a divide-by-zero panic: none
// of the constructors initialized bins before this fix, and SetBins(w) with
// w <= 0 stored that value as-is, so the first Hash call computed
// val % uint64(v.bins) with bins == 0.
func TestCarterWegmanSetBinsZeroNoPanic(t *testing.T) {
	ctors := []struct {
		name string
		h    uhash.Uhash
	}{
		{"1Uni", New1Uni(mwc.New(42))},
		{"2Uni", New2Uni(mwc.New(42))},
		{"1UniP2", New1UniP2(mwc.New(42))},
		{"2UniP2", New2UniP2(mwc.New(42))},
	}

	for _, c := range ctors {
		t.Run(c.name+"_NeverCalled", func(t *testing.T) {
			data := c.h.Gen()
			if res := c.h.Hash(data, 1); res != 0 {
				t.Errorf("Hash with default bins got %d, want 0", res)
			}
		})
	}

	for _, w := range []int64{0, -1, -1000} {
		for _, c := range ctors {
			t.Run(c.name, func(t *testing.T) {
				c.h.SetBins(w)
				data := c.h.Gen()
				if res := c.h.Hash(data, 1); res != 0 {
					t.Errorf("SetBins(%d): Hash got %d, want 0 (clamped to 1 bin)", w, res)
				}
			})
		}
	}
}

func TestCarterWegmanSeedAndReset(t *testing.T) {
	h1 := New1Uni(mwc.New(42))
	h2 := New1UniP2(mwc.New(42))
	h3 := New2Uni(mwc.New(42))
	h4 := New2UniP2(mwc.New(42))

	h1.Seed(1337)
	h2.Seed(1337)
	h3.Seed(1337)
	h4.Seed(1337)

	h1.Reset()
	h2.Reset()
	h3.Reset()
	h4.Reset()
}
