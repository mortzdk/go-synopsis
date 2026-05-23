//
// ef_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package ef

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestEF(t *testing.T) {
	bv := wordvector.New(100)
	for i := uint64(0); i < 100; i += 10 {
		bv.SetUint8(i, 1, 1)
	}

	e := New(bv)

	tests := []struct {
		i        uint64
		expected uint64
	}{
		{0, 0},
		{1, 1},
		{10, 1},
		{11, 2},
		{100, 10},
		{101, 10},
	}

	for _, tt := range tests {
		got := e.Rank(tt.i)
		if got != tt.expected {
			t.Errorf("Rank(%d) = %d; want %d", tt.i, got, tt.expected)
		}
	}

	for i := uint64(1); i <= 10; i++ {
		expected := (i-1)*10 + 1
		got := e.Select(i)
		if got != expected {
			t.Errorf("Select(%d) = %d; want %d", i, got, expected)
		}
	}

	if e.Select(11) != 0 {
		t.Errorf("Select(11) = %d; want 0", e.Select(11))
	}
	if e.Select(0) != 0 {
		t.Errorf("Select(0) = %d; want 0", e.Select(0))
	}

	if e.Space() == 0 {
		t.Errorf("Space() = 0; want > 0")
	}
}

func TestEFEmpty(t *testing.T) {
	bv := wordvector.New(0)
	e := New(bv)
	if e.Rank(0) != 0 {
		t.Errorf("Rank(0) = %d; want 0", e.Rank(0))
	}
	if e.Rank(10) != 0 {
		t.Errorf("Rank(10) = %d; want 0", e.Rank(10))
	}
	if e.Select(1) != 0 {
		t.Errorf("Select(1) = %d; want 0", e.Select(1))
	}
}

func TestEFLarge(t *testing.T) {
	N := uint64(1000)
	bv := wordvector.New(N)
	for i := uint64(0); i < N; i++ {
		if i%3 == 0 {
			bv.SetUint8(i, 1, 1)
		}
	}

	e := New(bv)
	for i := uint64(0); i <= N+10; i++ {
		expected, _ := bv.OnesInRange(0, i)
		if i > N {
			expected, _ = bv.OnesInRange(0, N)
		}
		got := e.Rank(i)
		if got != expected {
			t.Fatalf("Rank(%d) = %d; want %d", i, got, expected)
		}
	}

	ones, _ := bv.OnesInRange(0, N)
	for i := uint64(1); i <= ones; i++ {
		got := e.Select(i)
		// Bit i-th (1-based) is at index (i-1)*3
		expected := (i-1)*3 + 1
		if got != expected {
			t.Fatalf("Select(%d) = %d; want %d", i, got, expected)
		}
	}
}
