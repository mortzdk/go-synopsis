//
// simdvector_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package wordvector

import (
	"testing"
)

func TestSimdvectorOnesInRange(t *testing.T) {
	// Test basic functionality
	q := NewSimd(1024)
	val := uint64(0xAAAAAAAAAAAAAAAA) // 32 ones
	for i := uint64(0); i < 1024; i += 64 {
		_, _ = q.SetUint64(i, 64, val)
	}

	ones, _ := q.OnesInRange(0, 1024)
	expected := uint64(32 * (1024 / 64))
	if ones != expected {
		t.Errorf("Simdvector: expected %d ones, got %d", expected, ones)
	}

	// Test unaligned range
	q2 := NewSimd(1024)
	for i := uint64(0); i < 1024; i++ {
		_, _ = q2.SetUint8(i, 1, 1)
	}
	ones, _ = q2.OnesInRange(10, 100)
	if ones != 100 {
		t.Errorf("Simdvector unaligned: expected 100 ones, got %d", ones)
	}
}

func TestSimdvectorZeroSkip(t *testing.T) {
	// Test LeadingZerosInRange with large sparse ranges to trigger SIMD skip
	size := uint64(4096)
	q := NewSimd(size)

	// Set bit at 3000
	_, _ = q.SetUint8(3000, 1, 1)

	lz, _ := q.LeadingZerosInRange(0, size)
	if lz != 3000 {
		t.Errorf("Simdvector Zero-Skip Leading: expected 3000, got %d", lz)
	}

	// Test TrailingZerosInRange
	tz, _ := q.TrailingZerosInRange(0, size)
	if tz != (size - 3001) {
		t.Errorf("Simdvector Zero-Skip Trailing: expected %d, got %d", size-3001, tz)
	}

	// Test skewed Zero-Skip
	lz, _ = q.LeadingZerosInRange(10, 3000)
	if lz != 2990 {
		t.Errorf("Simdvector skewed Zero-Skip: expected 2990, got %d", lz)
	}
}

func TestSimdvectorSkewed(t *testing.T) {
	q := NewSimd(256)
	val := uint64(0xAAAAAAAAAAAAAAAA)

	for offset := uint64(0); offset < 64; offset++ {
		// Reset
		for i := range q.data {
			q.data[i] = 0
		}

		_, err := q.SetUint64(offset, 64, val)
		if err != nil {
			t.Fatalf("Offset %d: SetUint64 failed: %v", offset, err)
		}

		read, err := q.Uint64(offset, 64)
		if err != nil {
			t.Fatalf("Offset %d: Uint64 failed: %v", offset, err)
		}
		if read != val {
			t.Errorf("Offset %d: expected 0x%X, got 0x%X", offset, val, read)
		}

		ones, _ := q.OnesInRange(offset, 64)
		if ones != 32 {
			t.Errorf("Offset %d: expected 32 ones, got %d", offset, ones)
		}
	}
}
