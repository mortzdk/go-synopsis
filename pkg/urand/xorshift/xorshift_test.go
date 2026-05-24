//
// xorshift_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package xorshift

import (
	"testing"
)

func TestXorshift(t *testing.T) {
	seed := uint64(42)
	rng := New(seed)

	if rng == nil {
		t.Fatal("New(seed) returned nil")
	}

	// Test Uint64
	u1 := rng.Uint64()
	u2 := rng.Uint64()
	if u1 == u2 {
		t.Errorf("Uint64() returned the same value twice: %d", u1)
	}

	// Test Float64
	f := rng.Float64()
	if f < 0 || f >= 1 {
		t.Errorf("Float64() out of range [0, 1): %f", f)
	}

	// Test Seed functionality - same seed should produce same sequence
	rng.Seed(seed)
	u3 := rng.Uint64()
	if u1 != u3 {
		t.Errorf("Seed() did not reset the sequence: got %d, expected %d", u3, u1)
	}

	// Test zero seed handling
	rng.Seed(0)
	if rng.state == 0 {
		t.Error("Seed(0) did not handle zero seed correctly")
	}
}
