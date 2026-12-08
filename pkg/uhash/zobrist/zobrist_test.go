//
// zobrist_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package zobrist

import (
	"encoding/binary"
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// referenceHash is the original, data-dependent-branchy Zobrist
// accumulation loop that Hash's branchless mask-and-XOR rewrite replaced,
// kept here only as an independent reference implementation for
// TestZobristBranchlessMatchesReference below - not production code.
func referenceHash(data []byte, i int64, bins int64) int64 {
	val := uint64(i)
	var h uint64
	for j := uint(0); j < 64; j++ {
		if (val>>j)&1 == 1 {
			offset := j * 8
			h ^= binary.LittleEndian.Uint64(data[offset : offset+8])
		}
	}
	return int64(h % uint64(bins))
}

// TestZobristBranchlessMatchesReference is a differential regression test
// for Hash's branchless mask-and-XOR accumulation loop: confirms it produces
// bit-for-bit identical output to the original branchy "if bit set, XOR in
// word" loop (referenceHash above) across many random keys and several bin
// counts, including a power-of-two bins (so the loop's own mask-and-XOR
// math, not the final reduction, is what's actually exercised and checked).
func TestZobristBranchlessMatchesReference(t *testing.T) {
	h := New(mwc.New(42))
	data := h.Gen()

	src := rand.New(rand.NewSource(7))
	const trials = 500000

	for _, bins := range []int64{1, 2, 100, 128, 1 << 20} {
		h.SetBins(bins)
		h.SetM(uhash.Uint64ToM(bins))

		for n := 0; n < trials; n++ {
			i := src.Int63()
			got := h.Hash(data, i)
			want := referenceHash(data, i, bins)
			if got != want {
				t.Fatalf("bins=%d i=%d: Hash = %d, want %d (reference)", bins, i, got, want)
			}
		}
	}
}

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

// testUniversalityCollisionRate measures, across many independently
// regenerated hash functions from the family, the empirical collision rate
// for a handful of distinct-input pairs (including adversarial ones that
// differ only in high bits) and checks it stays within a generous multiple
// of the family's claimed Universal() bound c/m (Zobrist is exactly
// pairwise/XOR-universal, c=1 - see the package header comment and
// papers/REFERENCES.md; this only checks the standard pairwise Universal()
// guarantee, not 3-independence, which Zobrist does not claim).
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

func TestZobristUniversalityCollisionRate(t *testing.T) {
	testUniversalityCollisionRate(t, New(mwc.New(42)), 1024, "Zobrist")
}

func TestZobrist(t *testing.T) {
	h := New(mwc.New(42))
	testHash(t, h, 128, "Zobrist")
	testSign(t, h, 128, "Zobrist")
}

// TestZobristSetBinsZeroNoPanic reproduces a divide-by-zero panic: the
// constructor didn't initialize bins before this fix, and SetBins(w) with
// w <= 0 stored that value as-is, so the first Hash call divided by bins == 0.
func TestZobristSetBinsZeroNoPanic(t *testing.T) {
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
