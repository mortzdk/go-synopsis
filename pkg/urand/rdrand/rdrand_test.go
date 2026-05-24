//
// rdrand_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package rdrand

import (
	"testing"
)

func TestHardware(t *testing.T) {
	seed := uint64(42)
	rng := New(seed)

	if rng == nil {
		t.Fatal("New(seed) returned nil")
	}

	// Test Uint64
	u1 := rng.Uint64()
	u2 := rng.Uint64()
	if u1 == u2 {
		// This might happen with true random, but extremely unlikely for 64-bit
		t.Errorf("Uint64() returned the same value twice: %d", u1)
	}

	// Test Float64
	f := rng.Float64()
	if f < 0 || f >= 1 {
		t.Errorf("Float64() out of range [0, 1): %f", f)
	}

	// Test Seed functionality
	// Note: Seed only affects the fallback generator. If RDRAND is available,
	// Seed() won't make the sequence deterministic.
	// We can't easily test determinism here if RDRAND is active.
	rng.Seed(seed)
	_ = rng.Uint64()
}
