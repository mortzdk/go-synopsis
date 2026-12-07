//
// venkatraman_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package venkatraman

import (
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
	"testing"
)

func TestVenkatraman(t *testing.T) {
	rng := xorshift.New(42)
	weights := []uint64{10, 20, 30, 40}
	s := New(weights, rng)
	if s == nil {
		t.Fatal("New returned nil for valid weights")
	}

	for i := 0; i < 100; i++ {
		res := s.Draw()
		if res >= uint64(len(weights)) {
			t.Errorf("Draw returned out of bounds: %d", res)
		}
	}

	if s.Space() == 0 {
		t.Error("Space returned 0")
	}
}

func TestVenkatraman_EdgeCases(t *testing.T) {
	rng := xorshift.New(42)

	// Nil weights
	if s := New(nil, rng); s != nil {
		t.Error("New(nil) should return nil")
	}

	// Empty weights
	if s := New([]uint64{}, rng); s != nil {
		t.Error("New([]) should return nil")
	}

	// Zero weights
	if s := New([]uint64{0, 0, 0}, rng); s != nil {
		t.Error("New([0, 0, 0]) should return nil")
	}
}

// TestVenkatraman_CDFPrecision reproduces a silent CDF corruption bug: a
// float64-based (currentSum/sum)*2^64 rescale could round to exactly 2^64
// whenever currentSum/sum rounded to 1.0 before the final index, which
// silently truncated the out-of-range conversion to exactly 2^63 (50%)
// instead of the correct near-100% cutoff. Fixed-point bits.Mul64/Div64
// rescaling must not exhibit this.
func TestVenkatraman_CDFPrecision(t *testing.T) {
	rng := xorshift.New(42)
	// currentSum/sum = (2^54-1)/2^54 rounds to exactly 1.0 in float64. The
	// majority weight sorts first, so probs[0] covers it.
	weights := []uint64{(1 << 54) - 1, 1}
	s := New(weights, rng)
	if s == nil {
		t.Fatal("New returned nil for valid weights")
	}

	threshold := uint64(1) << 63
	if s.probs[0] <= threshold {
		t.Errorf("probs[0] = %d, want > 2^63 (CDF corruption regression)", s.probs[0])
	}

	const trials = 500000
	minority := 0
	for i := 0; i < trials; i++ {
		if s.Draw() == 1 {
			minority++
		}
	}
	if minority > trials/100 {
		t.Errorf("minority index drawn %d/%d times, want near 0 (CDF corruption regression)", minority, trials)
	}
}
