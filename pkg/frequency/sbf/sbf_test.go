//
// sbf_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package sbf

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func TestSBFBasic(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(42))

	s, err := New(h, 1024, 4)
	if err != nil {
		t.Fatalf("Failed to create SBF: %v", err)
	}

	if s.m != 1024 {
		t.Errorf("Expected m to be 1024, got %d", s.m)
	}
	if s.k != 4 {
		t.Errorf("Expected k to be 4, got %d", s.k)
	}

	// Test Update & Point
	s.Update(123, 10)
	s.Update(456, 20)
	s.Update(123, 5)

	est123 := s.Point(123)
	if est123 < 15 {
		t.Errorf("Expected estimate for 123 to be at least 15, got %d", est123)
	}

	est456 := s.Point(456)
	if est456 < 20 {
		t.Errorf("Expected estimate for 456 to be at least 20, got %d", est456)
	}

	// RangeSum
	rs := s.RangeSum(100, 200)
	if rs < 15 {
		t.Errorf("Expected RangeSum to be at least 15, got %d", rs)
	}

	// Space
	space := s.Space()
	if space == 0 {
		t.Errorf("Expected non-zero memory footprint")
	}

	// Reset
	s.Reset()
	if s.Point(123) != 0 {
		t.Errorf("Expected 0 after Reset, got %d", s.Point(123))
	}
}

func TestSBFValidationErrors(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(42))

	if _, err := New(h, 0, 4); err == nil {
		t.Error("Expected error for m <= 0")
	}
	if _, err := New(h, 100, 0); err == nil {
		t.Error("Expected error for k <= 0")
	}
	if _, err := New(nil, 100, 4); err == nil {
		t.Error("Expected error for nil hash")
	}
}

func TestSBFPowerOfTwo(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(42))

	// Non-power-of-two width
	s, err := New(h, 67, 4)
	if err != nil {
		t.Fatalf("Failed SBF new: %v", err)
	}

	if (s.m & (s.m - 1)) == 0 {
		t.Fatalf("Expected non-power-of-two size, got %d", s.m)
	}

	s.Update(999, 100)
	if s.Point(999) < 100 {
		t.Errorf("Expected estimation to work on non-power-of-two width, got %d", s.Point(999))
	}

	// Power-of-two width
	sP2, err := New(h, 512, 4)
	if err != nil {
		t.Fatalf("Failed SBF power of two new: %v", err)
	}

	if (sP2.m & (sP2.m - 1)) != 0 {
		t.Fatalf("Expected power-of-two size, got %d", sP2.m)
	}

	sP2.Update(999, 100)
	if sP2.Point(999) < 100 {
		t.Errorf("Expected estimation to work on power-of-two width, got %d", sP2.Point(999))
	}
}
