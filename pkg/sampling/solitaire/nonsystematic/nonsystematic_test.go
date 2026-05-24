//
// nonsystematic_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package nonsystematic

import (
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
	"testing"
)

func TestNonsystematic(t *testing.T) {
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

func TestNonsystematic_EdgeCases(t *testing.T) {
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

	// Large sum case to cover ns.t = true
	// t := sumF >= float64(uint64(1)<<(wc-1))*float64(n)
	// wc = 57, wc-1 = 56. 1<<56 is 72057594037927936.
	largeWeights := []uint64{1 << 60, 1 << 60}
	sLarge := New(largeWeights, rng)
	if sLarge == nil {
		t.Fatal("New returned nil for large weights")
	}
	if !sLarge.t {
		t.Error("Expected t to be true for large weights")
	}
	for i := 0; i < 100; i++ {
		sLarge.Draw()
	}
	if sLarge.Space() == 0 {
		t.Error("Space returned 0 for large sum case")
	}
}
