//
// wavingsketch_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package wavingsketch

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func TestWavingSketchBasic(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(42))

	s, err := New(h, 512, 20)
	if err != nil {
		t.Fatalf("Failed to create WavingSketch: %v", err)
	}

	if s.width != 512 {
		t.Errorf("Expected width 512, got %d", s.width)
	}
	if s.depth != 20 {
		t.Errorf("Expected depth 20, got %d", s.depth)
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

	// Turnstile negative updates
	s.Update(123, -5)
	est123Dec := s.Point(123)
	if est123Dec > 15 {
		t.Errorf("Expected estimate for 123 to decrease, got %d", est123Dec)
	}

	// RangeSum
	rs := s.RangeSum(100, 200)
	if rs < 0 {
		t.Errorf("Expected non-negative RangeSum, got %d", rs)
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

func TestWavingSketchValidationErrors(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(42))

	if _, err := New(h, 0, 20); err == nil {
		t.Error("Expected error for width <= 0")
	}
	if _, err := New(h, 512, 0); err == nil {
		t.Error("Expected error for depth <= 0")
	}
	if _, err := New(nil, 512, 20); err == nil {
		t.Error("Expected error for nil hash")
	}
}

func TestWavingSketchPowerOfTwo(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(42))

	// Non-power-of-two width
	s, err := New(h, 67, 20)
	if err != nil {
		t.Fatalf("Failed WavingSketch new: %v", err)
	}

	if (s.width & (s.width - 1)) == 0 {
		t.Fatalf("Expected non-power-of-two size, got %d", s.width)
	}

	s.Update(999, 100)
	if s.Point(999) < 100 {
		t.Errorf("Expected estimation to work on non-power-of-two width, got %d", s.Point(999))
	}

	// Power-of-two width
	sP2, err := New(h, 512, 20)
	if err != nil {
		t.Fatalf("Failed WavingSketch power of two new: %v", err)
	}

	if (sP2.width & (sP2.width - 1)) != 0 {
		t.Fatalf("Expected power-of-two size, got %d", sP2.width)
	}

	sP2.Update(999, 100)
	if sP2.Point(999) < 100 {
		t.Errorf("Expected estimation to work on power-of-two width, got %d", sP2.Point(999))
	}
}
