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
	"math/big"
	"math/bits"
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

func TestCarterWegmanUniversalityCollisionRate(t *testing.T) {
	testUniversalityCollisionRate(t, New1Uni(mwc.New(42)), 1024, "1Uni")
	testUniversalityCollisionRate(t, New1UniP2(mwc.New(42)), 1024, "1UniP2")
	testUniversalityCollisionRate(t, New2Uni(mwc.New(42)), 1024, "2Uni")
	testUniversalityCollisionRate(t, New2UniP2(mwc.New(42)), 1024, "2UniP2")
}

// TestReduceMersenne61MatchesBigIntModulo is a direct arithmetic-correctness
// check for reduceMersenne61, independent of TestCarterWegmanUniversalityCollisionRate
// above. That collision test only checks whether two Hash outputs are equal,
// which cannot distinguish a correct reduction from one that is merely
// congruent-but-non-canonical: an incompletely reduced value (off by a
// multiple of mersenne) can under-report a true collision but can never
// manufacture a false one, so a reduction can pass the collision test while
// still being numerically wrong. A first fix for the bug documented on
// reduceMersenne61 (one fold of the hi:lo limbs via 2^64=8 mod mersenne, but
// no second fold down from 64 bits into the 61-bit domain) was exactly this:
// wrong for roughly half of random 128-bit inputs when checked here, despite
// passing the collision test above.
func TestReduceMersenne61MatchesBigIntModulo(t *testing.T) {
	m := new(big.Int).SetUint64(uint64(mersenne))
	src := rand.New(rand.NewSource(7))

	const trials = 2000000
	for n := 0; n < trials; n++ {
		hi := src.Uint64()
		lo := src.Uint64()

		got := reduceMersenne61(hi, lo)
		if got >= uint64(mersenne) {
			t.Fatalf("trial %d: reduceMersenne61(%d, %d) = %d, not canonical (>= mersenne)", n, hi, lo, got)
		}

		x := new(big.Int).Lsh(new(big.Int).SetUint64(hi), 64)
		x.Add(x, new(big.Int).SetUint64(lo))
		want := new(big.Int).Mod(x, m)

		if want.Cmp(new(big.Int).SetUint64(got)) != 0 {
			t.Fatalf("trial %d: reduceMersenne61(%d, %d) = %d, want %s", n, hi, lo, got, want.String())
		}
	}
}

// TestReduceMersenne61AgreesWithNaiveMul64Path is a second, independent
// cross-check: computes the same a*ui+b product using bits.Mul64/Add64 (as
// Hash does) for randomly generated a, ui, b in the ranges Hash actually
// uses, and confirms reduceMersenne61's result matches math/big exactly -
// i.e. this exercises the function the way production code actually calls
// it, not just arbitrary hi:lo pairs.
func TestReduceMersenne61AgreesWithNaiveMul64Path(t *testing.T) {
	m := new(big.Int).SetUint64(uint64(mersenne))
	src := rand.New(rand.NewSource(11))

	const trials = 1000000
	for n := 0; n < trials; n++ {
		a := 1 + (src.Uint64() % uint64(mersenne-1))
		b := src.Uint64() % uint64(mersenne)
		ui := src.Uint64()

		hi, lo := bits.Mul64(a, ui)
		lo, carry := bits.Add64(lo, b, 0)
		hi, _ = bits.Add64(hi, 0, carry)

		got := reduceMersenne61(hi, lo)

		x := new(big.Int).Lsh(new(big.Int).SetUint64(hi), 64)
		x.Add(x, new(big.Int).SetUint64(lo))
		want := new(big.Int).Mod(x, m)

		if want.Cmp(new(big.Int).SetUint64(got)) != 0 {
			t.Fatalf("trial %d: a=%d ui=%d b=%d: reduceMersenne61 = %d, want %s", n, a, ui, b, got, want.String())
		}
	}
}

// TestCarterWegmanMagicDivRemMatchesHardwareModulo is a differential
// regression test for the libdivide-style magic-number reduction
// (pkg/uhash.MagicDiv) that Hash's non-power-of-two fallback now uses
// instead of a runtime "val % bins": confirms it is bit-for-bit identical to
// Go's own "%" (a hardware DIVQ) across many random dividends, for bins
// values spanning this package's own moduli (prime, mersenne) and a range of
// small/large/near-power-of-two divisors. See pkg/uhash/magicdiv_test.go for
// the exhaustive version covering edge values across the full uint64 range.
func TestCarterWegmanMagicDivRemMatchesHardwareModulo(t *testing.T) {
	divisors := []uint64{
		3, 7, 100, 1000,
		uint64(prime),
		uint64(mersenne),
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
