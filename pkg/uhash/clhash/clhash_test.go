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

// TestCLHASHAdversarialPairNoCollisionBias reproduces a confirmed
// universality violation: Hash()'s reduction step used to XOR-fold the
// 128-bit carry-less product (hi^lo) instead of reducing it modulo
// p=2^64+27 per Lemire & Kaser's Lemma 6, which made the pair i=0 and
// i=-1 (0xFFFFFFFFFFFFFFFF) collide with ~50% probability irrespective of
// the random key, instead of the ~1/bins rate expected of a universal
// hash.
func TestCLHASHAdversarialPairNoCollisionBias(t *testing.T) {
	const bins = 1 << 16
	const trials = 200000

	h := New(mwc.New(1))
	h.SetBins(bins)
	h.SetM(uhash.Uint64ToM(bins))

	var collisions int
	for n := 0; n < trials; n++ {
		data := h.Gen()
		if h.Hash(data, 0) == h.Hash(data, -1) {
			collisions++
		}
	}

	got := float64(collisions) / float64(trials)
	want := 1.0 / float64(bins)
	// Generous slack over the ideal 1/bins rate, but far below the ~0.5
	// rate the bug produced.
	if got > want*10+0.01 {
		t.Errorf(
			"collision rate between i=0 and i=-1 too high: got %v, want ~%v (the bug would give ~0.5)",
			got,
			want,
		)
	}
}

// testUniversalityCollisionRate measures, across many independently
// regenerated hash functions from the family, the empirical collision rate
// for a handful of distinct-input pairs (including adversarial ones that
// differ only in high bits) and checks it stays within a generous multiple
// of the family's claimed Universal() bound c/m. A general-sweep companion
// to TestCLHASHAdversarialPairNoCollisionBias above, which only checks one
// specific pair.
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

func TestCLHASHUniversalityCollisionRate(t *testing.T) {
	testUniversalityCollisionRate(t, New(mwc.New(42)), 1024, "CLHASH")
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
