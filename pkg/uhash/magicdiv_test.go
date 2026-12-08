//
// magicdiv_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package uhash

import (
	"math/rand"
	"testing"
)

// TestMagicDivRemMatchesHardwareModulo is the critical correctness check for
// MagicDiv: deriving a magic multiplier for a runtime-variable divisor is
// notoriously easy to get subtly wrong at edge values (e.g. divisors just
// above/below a power of two, or near 2^32/2^63), so this exhaustively
// compares MagicDiv.Rem(n) against Go's own "n % d" (the ground truth,
// compiled to a hardware DIVQ) across a wide range of divisors - small,
// large, powers of two, powers of two +/- 1, and values near 2^32 and
// 2^63 - each checked against 1,000,000+ random/edge-case dividends.
func TestMagicDivRemMatchesHardwareModulo(t *testing.T) {
	divisors := []uint64{
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		100, 1000, 1023, 1024, 1025,
		3 * 7 * 11,
		1<<16 - 1, 1 << 16, 1<<16 + 1,
		1<<32 - 1, 1 << 32, 1<<32 + 1,
		1<<62 - 1, 1 << 62, 1<<62 + 1,
		1<<63 - 1, 1 << 63, 1<<63 + 1,
		1<<64 - 1,
		0xFFFFFFFFFFFFFFFF,
		12345678901234567,
		9223372036854775783, // largest prime below 2^63 (carterwegman's "prime")
		2305843009213693951, // mersenne prime 2^61-1 (pmplus/carterwegman)
	}

	const trialsPerDivisor = 1_000_000
	src := rand.New(rand.NewSource(1))

	edgeDividends := []uint64{
		0, 1, 2,
		1<<32 - 1, 1 << 32, 1<<32 + 1,
		1<<63 - 1, 1 << 63, 1<<63 + 1,
		1<<64 - 1,
	}

	for _, d := range divisors {
		md := NewMagicDiv(d)

		// Edge-case dividends, including some >= d and some < d.
		for _, n := range edgeDividends {
			want := n % d
			if got := md.Rem(n); got != want {
				t.Fatalf("MagicDiv(%d).Rem(%d) = %d, want %d (edge case)", d, n, got, want)
			}
		}

		for trial := 0; trial < trialsPerDivisor; trial++ {
			n := src.Uint64()
			want := n % d
			if got := md.Rem(n); got != want {
				t.Fatalf("MagicDiv(%d).Rem(%d) = %d, want %d", d, n, got, want)
			}
		}
	}
}

// TestMagicDivRemZeroDivisorClampsToOne mirrors every uhash family's own
// SetBins(w) clamp of w<=0 to 1 bin: NewMagicDiv(0) must behave like
// NewMagicDiv(1), never divide by zero.
func TestMagicDivRemZeroDivisorClampsToOne(t *testing.T) {
	md := NewMagicDiv(0)
	for _, n := range []uint64{0, 1, 2, 1 << 62, 1<<64 - 1} {
		if got := md.Rem(n); got != 0 {
			t.Errorf("NewMagicDiv(0).Rem(%d) = %d, want 0", n, got)
		}
	}
}
