//
// mwc_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package mwc

import (
	"testing"
)

func TestMWC(t *testing.T) {
	seed := uint64(42)
	rng := New(seed)

	if rng == nil {
		t.Fatal("New(seed) returned nil")
	}

	// Test Uint32 (direct call to verify)
	u32_1 := rng.Uint32()
	u32_2 := rng.Uint32()
	if u32_1 == u32_2 {
		t.Errorf("Uint32() returned the same value twice: %d", u32_1)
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
	u32_3 := rng.Uint32()
	if u32_1 != u32_3 {
		t.Errorf("Seed() did not reset the sequence: got %d, expected %d", u32_3, u32_1)
	}

	// Test edge case seeds (0)
	rng.Seed(0)
	if rng.Uint64() == 0 {
		t.Error("Seed(0) resulted in zero output")
	}
}
