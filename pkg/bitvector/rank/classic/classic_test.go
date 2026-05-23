//
// classic_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package classic

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestClassic(t *testing.T) {
	bv := wordvector.New(100)
	// Set some bits: 0, 10, 20, 30, ..., 90 (10 bits total)
	for i := uint64(0); i < 100; i += 10 {
		bv.SetUint8(i, 1, 1)
	}

	c := New(bv)

	tests := []struct {
		i        uint64
		expected uint64
	}{
		{0, 0},
		{1, 1},
		{10, 1},
		{11, 2},
		{20, 2},
		{21, 3},
		{90, 9},
		{91, 10},
		{100, 10},
		{101, 10}, // Beyond MaxBits
	}

	for _, tt := range tests {
		got := c.Rank(tt.i)
		if got != tt.expected {
			t.Errorf("Rank(%d) = %d; want %d", tt.i, got, tt.expected)
		}
	}

	if c.Space() == 0 {
		t.Errorf("Space() returned 0, want > 0")
	}
}

func TestClassicEmpty(t *testing.T) {
	bv := wordvector.New(0)
	c := New(bv)
	if c.Rank(0) != 0 {
		t.Errorf("Rank(0) on empty bitvector = %d; want 0", c.Rank(0))
	}
	if c.Rank(10) != 0 {
		t.Errorf("Rank(10) on empty bitvector = %d; want 0", c.Rank(10))
	}
}

func TestClassicLarge(t *testing.T) {
	// Test with a larger bitvector to ensure multiple superblocks/blocks
	// Classic has b = log(N)/2, s = b * log(N).
	// For N=1000, log(N) approx 10. b=5, s=50.
	N := uint64(1000)
	bv := wordvector.New(N)
	for i := uint64(0); i < N; i++ {
		if i%3 == 0 {
			bv.SetUint8(i, 1, 1)
		}
	}

	c := New(bv)
	for i := uint64(0); i <= N+10; i++ {
		expected, _ := bv.OnesInRange(0, i)
		if i > N {
			expected, _ = bv.OnesInRange(0, N)
		}
		got := c.Rank(i)
		if got != expected {
			t.Fatalf("Rank(%d) = %d; want %d", i, got, expected)
		}
	}
}
