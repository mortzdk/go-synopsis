//
// lossycounting_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package lossycounting

import (
	"fmt"
	"testing"
)

func TestNewValidation(t *testing.T) {
	tests := []struct {
		epsilon float64
		wantErr bool
	}{
		{0.1, false},
		{0.001, false},
		{0.999, false},
		{0.0, true},
		{-0.1, true},
		{1.0, true},
		{1.5, true},
		// epsilon small enough that 1/epsilon overflows int64 when the
		// bucket width is computed, which previously silently produced a
		// negative garbage width (math.MinInt64) instead of an error,
		// permanently disabling the sweep/eviction mechanism.
		{1e-20, true},
		{5e-300, true},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("epsilon_%v", tc.epsilon), func(t *testing.T) {
			lc, err := New(tc.epsilon)
			if tc.wantErr {
				if err == nil {
					t.Error("Expected error but got nil")
				}
				if lc != nil {
					t.Error("Expected nil tracker on error")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
				if lc == nil {
					t.Error("Expected non-nil tracker")
				}
			}
		})
	}
}

func TestLossyCountingBasic(t *testing.T) {
	// epsilon = 0.1 => bucket width w = 10
	lc, err := New(0.1)
	if err != nil {
		t.Fatalf("Failed to create Lossy Counting: %v", err)
	}

	// Insert "apple" with high count
	lc.Update("apple", 15)
	if lc.L1() != 15 {
		t.Errorf("Expected L1 count 15, got %d", lc.L1())
	}

	// Insert "banana"
	lc.Update("banana", 5)
	if lc.L1() != 20 {
		t.Errorf("Expected L1 count 20, got %d", lc.L1())
	}

	candidates := lc.Query()
	// Total elements = 20, apple = 15 (75%), banana = 5 (25%)
	// Both should be returned
	if len(candidates) != 2 {
		t.Fatalf("Expected 2 candidates, got %d", len(candidates))
	}

	// Query should be sorted descending by count
	if candidates[0] != "apple" {
		t.Errorf("Expected apple at index 0, got %s", candidates[0])
	}
	if candidates[1] != "banana" {
		t.Errorf("Expected banana at index 1, got %s", candidates[1])
	}

	// Verify Space footprint is non-zero
	if lc.Space() == 0 {
		t.Error("Expected Space to return non-zero memory footprint")
	}

	// Reset
	lc.Reset()
	if lc.L1() != 0 {
		t.Errorf("Expected L1 count 0 after reset, got %d", lc.L1())
	}
	if len(lc.Query()) != 0 {
		t.Errorf("Expected 0 candidates after reset, got %d", len(lc.Query()))
	}
}

func TestLossyCountingEvictionAndSweep(t *testing.T) {
	// epsilon = 0.1 => w = 10
	lc, err := New(0.1)
	if err != nil {
		t.Fatalf("Failed to create Lossy Counting: %v", err)
	}

	// Insert 9 unique elements with count 1
	for i := 1; i <= 9; i++ {
		lc.Update(fmt.Sprintf("elem%d", i), 1)
	}

	// No sweep should have happened yet since N = 9 < w
	candidates := lc.Query()
	if len(candidates) != 9 {
		t.Fatalf("Expected 9 candidates before boundary cross, got %d", len(candidates))
	}

	// Insert the 10th element to trigger the bucket boundary sweep
	lc.Update("elem10", 1)

	// Since all elem1..elem10 had count = 1 and maxError = 0, they should all be evicted
	// since 1 + 0 <= 1 (bucket index).
	candidates = lc.Query()
	if len(candidates) != 0 {
		t.Errorf("Expected all elements to be evicted, but got %d: %v", len(candidates), candidates)
	}
}

func TestLossyCountingSurvival(t *testing.T) {
	// epsilon = 0.1 => w = 10
	lc, err := New(0.1)
	if err != nil {
		t.Fatalf("Failed to create Lossy Counting: %v", err)
	}

	// elem1 gets updated with count 2 (should survive the sweep)
	lc.Update("elem1", 2)

	// elem2..elem8 get updated with count 1
	for i := 2; i <= 8; i++ {
		lc.Update(fmt.Sprintf("elem%d", i), 1)
	}

	// Triggers sweep at N = 10
	lc.Update("elem9", 1)

	candidates := lc.Query()
	// elem1 should survive (2 + 0 > 1) but others should be evicted (1 + 0 <= 1)
	if len(candidates) != 1 {
		t.Fatalf("Expected only 1 surviving candidate, got %d: %v", len(candidates), candidates)
	}
	if candidates[0] != "elem1" {
		t.Errorf("Expected survivor to be elem1, got %s", candidates[0])
	}
}

func TestLossyCountingWeightedBoundarySweep(t *testing.T) {
	// epsilon = 0.1 => w = 10
	lc, err := New(0.1)
	if err != nil {
		t.Fatalf("Failed to create Lossy Counting: %v", err)
	}

	// Insert "heavy" with weight 15
	// N becomes 15, current bucket = 1.
	lc.Update("heavy", 15)

	// Now insert "new_heavy" with weight 25
	// N becomes 40, previous bucket = 1, current bucket = 4.
	// Since 4 > 1, a sweep is triggered at current bucket = 4.
	// "heavy" has count = 15, maxError = 0. 15 + 0 = 15 > 4 (survives)
	// "new_heavy" has count = 25, maxError = 1. 25 + 1 = 26 > 4 (survives)
	lc.Update("new_heavy", 25)

	candidates := lc.Query()
	if len(candidates) != 2 {
		t.Fatalf("Expected both heavy and new_heavy to survive, got %d", len(candidates))
	}

	// Order should be descending: new_heavy (25), heavy (15)
	if candidates[0] != "new_heavy" {
		t.Errorf("Expected new_heavy at index 0, got %s", candidates[0])
	}
	if candidates[1] != "heavy" {
		t.Errorf("Expected heavy at index 1, got %s", candidates[1])
	}
}

func TestLossyCountingSortingTies(t *testing.T) {
	lc, err := New(0.1)
	if err != nil {
		t.Fatalf("Failed to create Lossy Counting: %v", err)
	}

	// All elements have the exact same count
	lc.Update("banana", 2)
	lc.Update("cherry", 2)
	lc.Update("apple", 2)

	candidates := lc.Query()
	if len(candidates) != 3 {
		t.Fatalf("Expected 3 candidates, got %d", len(candidates))
	}

	// Ties should be broken lexicographically: apple, banana, cherry
	if candidates[0] != "apple" {
		t.Errorf("Expected apple at index 0, got %s", candidates[0])
	}
	if candidates[1] != "banana" {
		t.Errorf("Expected banana at index 1, got %s", candidates[1])
	}
	if candidates[2] != "cherry" {
		t.Errorf("Expected cherry at index 2, got %s", candidates[2])
	}
}

func TestLossyCountingZeroCountUpdate(t *testing.T) {
	lc, err := New(0.1)
	if err != nil {
		t.Fatalf("Failed to create Lossy Counting: %v", err)
	}

	lc.Update("apple", 0)
	lc.Update("banana", -5)

	if lc.L1() != 0 {
		t.Errorf("Expected L1 count to remain 0, got %d", lc.L1())
	}
	if len(lc.Query()) != 0 {
		t.Errorf("Expected 0 candidates, got %d", len(lc.Query()))
	}

	// Track item "apple"
	lc.Update("apple", 5)
	if lc.L1() != 5 {
		t.Errorf("Expected L1 count to be 5, got %d", lc.L1())
	}

	// Update already tracked "apple"
	lc.Update("apple", 10)
	if lc.L1() != 15 {
		t.Errorf("Expected L1 count to be 15, got %d", lc.L1())
	}
}
