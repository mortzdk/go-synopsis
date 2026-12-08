//
// multiply_shift_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

// Package multiplyshift provides implementations of the multiply-shift hash
// functions
package multiplyshift

import (
	"bytes"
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

// testUniversalityCollisionRate measures, across many independently
// regenerated hash functions from the family, the empirical collision rate
// for a handful of distinct-input pairs (including adversarial ones that
// differ only in high bits) and checks it stays within a generous multiple
// of the family's claimed Universal() bound c/m. This is what would have
// caught CLHASH's Lemma-6 reduction bug (pkg/uhash/clhash), which produced a
// ~0.5 collision rate for i=0 vs i=-1 instead of the claimed ~1/bins.
func testUniversalityCollisionRate(t *testing.T, hash uhash.Uhash, w int64, name string) {
	const trials = 200000

	hash.SetBins(w)
	hash.SetM(uhash.Uint64ToM(w))

	src := rand.New(rand.NewSource(1))
	pairs := [][2]int64{
		{0, 1},
		{0, -1},
		{0, 1 << 62},
		{src.Int63(), src.Int63()},
		{src.Int63(), src.Int63()},
	}
	collisions := make([]int, len(pairs))

	for n := 0; n < trials; n++ {
		data := hash.Gen()
		for i, p := range pairs {
			if hash.Hash(data, p[0]) == hash.Hash(data, p[1]) {
				collisions[i]++
			}
		}
	}

	want := hash.Universal() / float64(w)
	const margin = 5.0
	const slack = 0.01
	for i, p := range pairs {
		got := float64(collisions[i]) / float64(trials)
		if got > want*margin+slack {
			t.Errorf(
				"%s: collision rate for pair (%d,%d) too high: got %v, want <= ~%v (c/m=%v)",
				name, p[0], p[1], got, want*margin+slack, want,
			)
		}
	}
}

func TestMultiplyShiftUniversalityCollisionRate(t *testing.T) {
	testUniversalityCollisionRate(t, New1Uni(mwc.New(42)), 1024, "1Uni")
	testUniversalityCollisionRate(t, New2Uni(mwc.New(42)), 1024, "2Uni")
}

func TestMultiplyShiftUniversal(t *testing.T) {
	h1 := New1Uni(mwc.New(42))
	h2 := New2Uni(mwc.New(42))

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

// TestMultiplyShiftMagicDivRemMatchesHardwareModulo is a differential
// regression test for the libdivide-style magic-number reduction
// (pkg/uhash.MagicDiv) that Hash's non-power-of-two fallback now uses
// instead of a runtime "res % bins": confirms it is bit-for-bit identical to
// Go's own "%" (a hardware DIVQ) across many random dividends, for a range
// of small/large/near-power-of-two divisors. See pkg/uhash/magicdiv_test.go
// for the exhaustive version covering edge values across the full uint64
// range.
func TestMultiplyShiftMagicDivRemMatchesHardwareModulo(t *testing.T) {
	divisors := []uint64{
		3, 7, 100, 1000,
		1<<16 - 1, 1<<16 + 1,
		1<<32 - 1, 1<<32 + 1,
		1<<62 - 1, 1<<62 + 1,
	}

	src := rand.New(rand.NewSource(2024))
	const trials = 200000

	for _, d := range divisors {
		md := uhash.NewMagicDiv(d)
		for n := 0; n < trials; n++ {
			x := src.Uint64()
			want := x % d
			if got := md.Rem(x); got != want {
				t.Fatalf("MagicDiv(%d).Rem(%d) = %d, want %d", d, x, got, want)
			}
		}
	}
}

func TestMultiplyShiftGen(t *testing.T) {
	testGen(t, New1Uni(mwc.New(42)), 128, "1Uni")
	testGen(t, New2Uni(mwc.New(42)), 128, "2Uni")
}

func TestMultiplyShiftHash(t *testing.T) {
	testHash(t, New1Uni(mwc.New(42)), 128, "1Uni")
	testHash(t, New2Uni(mwc.New(42)), 128, "2Uni")
}

func TestMultiplyShiftSign(t *testing.T) {
	testSign(t, New1Uni(mwc.New(42)), 128, "1Uni")
	testSign(t, New2Uni(mwc.New(42)), 128, "2Uni")
}

// TestMultiplyShiftSetBinsZeroNoPanic reproduces a divide-by-zero panic: none
// of the constructors initialized bins before this fix, and SetBins(w) with
// w <= 0 stored that value as-is, so the first Hash call computed
// val % uint64(v.bins) with bins == 0.
func TestMultiplyShiftSetBinsZeroNoPanic(t *testing.T) {
	ctors := []struct {
		name string
		h    uhash.Uhash
	}{
		{"1Uni", New1Uni(mwc.New(42))},
		{"2Uni", New2Uni(mwc.New(42))},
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

func TestMultiplyShiftSeedAndReset(t *testing.T) {
	h1 := New1Uni(mwc.New(42))
	h2 := New2Uni(mwc.New(42))

	h1.Seed(1337)
	h2.Seed(1337)

	h1.Reset()
	h2.Reset()

	// Reset() must restore the engine to the exact same deterministic state
	// as a freshly constructed instance that was never re-seeded - checked
	// by comparing Gen()'s raw bytes, and every Hash() output derived from
	// them, bit for bit against a fresh instance.
	fresh1 := New1Uni(mwc.New(42))
	fresh2 := New2Uni(mwc.New(42))

	data1Reset := h1.Gen()
	data1Fresh := fresh1.Gen()
	if !bytes.Equal(data1Reset, data1Fresh) {
		t.Fatalf("New1Uni: Reset() after Seed(1337) produced Gen() = %v, want %v (fresh instance)", data1Reset, data1Fresh)
	}

	data2Reset := h2.Gen()
	data2Fresh := fresh2.Gen()
	if !bytes.Equal(data2Reset, data2Fresh) {
		t.Fatalf("New2Uni: Reset() after Seed(1337) produced Gen() = %v, want %v (fresh instance)", data2Reset, data2Fresh)
	}

	for _, i := range []int64{0, 1, 2, 100, -1} {
		if got, want := h1.Hash(data1Reset, i), fresh1.Hash(data1Fresh, i); got != want {
			t.Errorf("New1Uni: Hash(%d) after Reset = %d, want %d (fresh instance)", i, got, want)
		}
		if got, want := h2.Hash(data2Reset, i), fresh2.Hash(data2Fresh, i); got != want {
			t.Errorf("New2Uni: Hash(%d) after Reset = %d, want %d (fresh instance)", i, got, want)
		}
	}
}
