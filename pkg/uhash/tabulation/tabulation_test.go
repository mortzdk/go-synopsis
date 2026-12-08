//
// tabulation_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package tabulation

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

// TestTabulationMagicDivRemMatchesHardwareModulo is a differential
// regression test for the libdivide-style magic-number reduction
// (pkg/uhash.MagicDiv) that Hash's non-power-of-two fallback now uses
// instead of a runtime "h % bins": confirms it is bit-for-bit identical to
// Go's own "%" (a hardware DIVQ) across many random dividends, for a range
// of small/large/near-power-of-two divisors. See pkg/uhash/magicdiv_test.go
// for the exhaustive version covering edge values across the full uint64
// range.
func TestTabulationMagicDivRemMatchesHardwareModulo(t *testing.T) {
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

func TestTabulationUniversalityCollisionRate(t *testing.T) {
	testUniversalityCollisionRate(t, New(mwc.New(42)), 1024, "Tabulation")
}

func TestTabulationUniversal(t *testing.T) {
	h := New(mwc.New(42))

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
	testHash(t, New(mwc.New(42)), 128, "Tabulation")
}

func TestTabulationSign(t *testing.T) {
	testSign(t, New(mwc.New(42)), 128, "Tabulation")
}

// TestTabulationSetBinsZeroNoPanic reproduces a divide-by-zero panic: the
// constructor didn't initialize bins before this fix, and SetBins(w) with
// w <= 0 stored that value as-is, so the first Hash call computed
// h % uint64(v.bins) with bins == 0.
func TestTabulationSetBinsZeroNoPanic(t *testing.T) {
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

// TestTabulationHashShortDataNoOOB reproduces an out-of-bounds heap read:
// Hash cast data to *[8][256]uint64 (requiring exactly tableBytes bytes) with
// no length check, so data shorter than tableBytes let the cast read past the
// end of the backing array. Hash must now return 0 for any data shorter than
// tableBytes instead of reading out of bounds.
func TestTabulationHashShortDataNoOOB(t *testing.T) {
	h := New(mwc.New(42))
	h.SetBins(128)
	h.SetM(uhash.Uint64ToM(128))

	for _, n := range []int{0, 1, 8, tableBytes - 1} {
		data := make([]byte, n)
		if res := h.Hash(data, 1); res != 0 {
			t.Errorf("Hash with %d-byte data got %d, want 0", n, res)
		}
	}
}
