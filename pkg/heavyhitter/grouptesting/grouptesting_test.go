//
// grouptesting_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package grouptesting

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

// MockUhash is a universal hash that allows custom universality value
type MockUhash struct {
	uhash.Uhash
	univ float64
}

func (m *MockUhash) Universal() float64 {
	return m.univ
}

func TestGroupTestingInternalCoverage(t *testing.T) {
	h := multiplyshift.New2Uni(xorshift.New(42))

	// 1. Test c < 1.0 (universality must be >= 1)
	mockH := &MockUhash{Uhash: h, univ: 0.5}
	if _, err := New(mockH, 0.05, 0.01, 0.05); err == nil {
		t.Error("Expected error when universality is < 1.0")
	}

	// Create a valid instance
	gt, err := New(h, 0.1, 0.02, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize: %v", err)
	}

	// 2. Test Update with count == 0
	gt.Update(42, 0)
	if gt.n != 0 {
		t.Errorf("Expected gt.n to be 0, got %d", gt.n)
	}

	// 3. Test negative stream weight and absCount < 0 and absBitVal < 0
	// We can update with negative count (turnstile deletions)
	gt.Update(42, -500)
	if gt.n != -500 {
		t.Errorf("Expected gt.n to be -500, got %d", gt.n)
	}

	// Run Query, which will trigger:
	// - absN < 0 (gt.n < 0 -> absolute conversion)
	// - absCount < 0 (negative bucket counts)
	// - absBitVal < 0 (negative bitcounts)
	candidates := gt.Query()
	if len(candidates) != 1 || candidates[0] != 42 {
		t.Errorf("Expected candidate [42] under negative weight, got %v", candidates)
	}

	// 4. Test threshold < 1
	// Set gt.phi to a negative value so threshold calculation Ceils to <= 0
	gt.phi = -0.5
	gt.Update(100, 10)
	// This will calculate a negative threshold, triggering threshold < 1 => threshold = 1
	_ = gt.Query()

	// 5. Test minConsensus < 1
	// Set gt.d to negative so d/2 + 1 is <= 0
	gt.d = -4
	_ = gt.Query()
}

func TestGroupTestingInvalidParams(t *testing.T) {
	hash := multiplyshift.New2Uni(xorshift.New(42))

	if _, err := New(nil, 0.05, 0.01, 0.05); err == nil {
		t.Error("Expected error for nil hash")
	}

	if _, err := New(hash, 0.0, 0.01, 0.05); err == nil {
		t.Error("Expected error for phi <= 0")
	}

	if _, err := New(hash, 0.6, 0.01, 0.05); err == nil {
		t.Error("Expected error for phi > 0.5")
	}

	if _, err := New(hash, 0.05, 0.0, 0.05); err == nil {
		t.Error("Expected error for epsilon <= 0")
	}

	if _, err := New(hash, 0.05, 0.05, 0.05); err == nil {
		t.Error("Expected error for epsilon >= phi")
	}

	if _, err := New(hash, 0.05, 0.01, 0.0); err == nil {
		t.Error("Expected error for delta <= 0")
	}

	if _, err := New(hash, 0.05, 0.01, 0.6); err == nil {
		t.Error("Expected error for delta > 0.5")
	}
}

func TestGroupTestingBasicCorrectness(t *testing.T) {
	hash := multiplyshift.New2Uni(xorshift.New(1337))

	// Track heavy hitters with phi=0.1 (10%), epsilon=0.02, delta=0.01
	gt, err := New(hash, 0.1, 0.02, 0.01)
	if err != nil {
		t.Fatalf("Failed to initialize GroupTesting: %v", err)
	}

	// Insert elements
	// Item 100: 50 occurrences (50%)
	// Item 200: 30 occurrences (30%)
	// Item 300: 5 occurrences (5%)
	// Item 400: 15 occurrences (15%)
	// Total elements: 100
	for i := 0; i < 50; i++ {
		gt.Update(100, 1)
	}
	for i := 0; i < 30; i++ {
		gt.Update(200, 1)
	}
	for i := 0; i < 5; i++ {
		gt.Update(300, 1)
	}
	for i := 0; i < 15; i++ {
		gt.Update(400, 1)
	}

	if gt.L1() != 100 {
		t.Errorf("Expected L1 to be 100, got %d", gt.L1())
	}

	candidates := gt.Query()

	// Heavy hitters (>= 10%) should be 100, 200, and 400.
	// Item 300 should not be a heavy hitter.
	has100 := false
	has200 := false
	has300 := false
	has400 := false

	for _, item := range candidates {
		switch item {
		case 100:
			has100 = true
		case 200:
			has200 = true
		case 300:
			has300 = true
		case 400:
			has400 = true
		}
	}

	if !has100 {
		t.Error("Expected 100 to be a heavy hitter")
	}
	if !has200 {
		t.Error("Expected 200 to be a heavy hitter")
	}
	if has300 {
		t.Error("Did not expect 300 to be a heavy hitter")
	}
	if !has400 {
		t.Error("Expected 400 to be a heavy hitter")
	}
}

func TestGroupTestingTurnstileDeletions(t *testing.T) {
	hash := multiplyshift.New2Uni(xorshift.New(999))

	// Track heavy hitters with phi=0.2 (20%), epsilon=0.04, delta=0.01
	gt, err := New(hash, 0.2, 0.04, 0.01)
	if err != nil {
		t.Fatalf("Failed to initialize GroupTesting: %v", err)
	}

	// Turnstile stream updates:
	// Insert 1000 items:
	// - Item 9999: 500 arrivals (50%)
	// - Item 8888: 400 arrivals (40%)
	// - Item 7777: 100 arrivals (10%)
	gt.Update(9999, 500)
	gt.Update(8888, 400)
	gt.Update(7777, 100)

	// Symmetrical Deletions (negative updates):
	// Completely delete Item 8888 by issuing -400 count!
	gt.Update(8888, -400)

	// L1 should now be 500 + 100 = 600
	if gt.L1() != 600 {
		t.Errorf("Expected L1 count to be 600, got %d", gt.L1())
	}

	candidates := gt.Query()

	// Under turnstile results:
	// Item 9999 remains heavy (500 / 600 = 83.3% >= 20%).
	// Item 7777 becomes heavy (100 / 600 = 16.6%, which is close but let's check exact query threshold).
	// Item 8888 is completely gone (0% frequency) and MUST NOT be queried.
	has9999 := false
	has8888 := false

	for _, item := range candidates {
		if item == 9999 {
			has9999 = true
		}
		if item == 8888 {
			has8888 = true
		}
	}

	if !has9999 {
		t.Error("Expected surviving item 9999 to be a heavy hitter")
	}
	if has8888 {
		t.Error("Did not expect completely deleted item 8888 to be returned")
	}
}

func TestGroupTestingResetAndSpace(t *testing.T) {
	hash := multiplyshift.New2Uni(xorshift.New(888))

	gt, _ := New(hash, 0.1, 0.02, 0.05)
	gt.Update(12345, 100)

	if gt.L1() != 100 {
		t.Errorf("Expected L1=100, got %d", gt.L1())
	}

	gt.Reset()

	if gt.L1() != 0 {
		t.Errorf("Expected L1 to be 0 after reset, got %d", gt.L1())
	}

	if len(gt.Query()) != 0 {
		t.Error("Expected empty candidates after reset")
	}

	space := gt.Space()
	if space == 0 {
		t.Error("Expected non-zero space memory calculation")
	}
}
