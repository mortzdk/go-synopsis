//
// misragries_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package misragries_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/misragries"
)

func TestMisraGriesBasic(t *testing.T) {
	mg := misragries.New(3) // Tracks up to 2 elements (k - 1)
	if mg == nil {
		t.Fatal("Expected New to return MisraGries instance")
	}

	mg.Update("apple", 5)
	mg.Update("banana", 10)

	candidates := mg.Query()
	if len(candidates) != 2 {
		t.Fatalf("Expected 2 candidates, got %d", len(candidates))
	}

	foundBanana := false
	foundApple := false
	for _, c := range candidates {
		if c == "banana" {
			foundBanana = true
		}
		if c == "apple" {
			foundApple = true
		}
	}
	if !foundBanana {
		t.Errorf("Expected banana to be in candidates list")
	}
	if !foundApple {
		t.Errorf("Expected apple to be in candidates list")
	}

	if mg.Space() == 0 {
		t.Error("Expected Space to return non-zero memory footprint")
	}
}

func TestMisraGriesEviction(t *testing.T) {
	mg := misragries.New(3) // Tracks up to 2 items

	mg.Update("apple", 5)
	mg.Update("banana", 3)

	// Adding "orange" with increment 2 should cause all counters to decrement by 2.
	// apple becomes 5 - 2 = 3.
	// banana becomes 3 - 2 = 1.
	// orange is not added directly since tracker was full, but it triggered a decrement.
	mg.Update("orange", 2)

	candidates := mg.Query()
	if len(candidates) != 2 {
		t.Fatalf("Expected 2 candidates remaining, got %d", len(candidates))
	}

	for _, c := range candidates {
		if c == "orange" {
			t.Error("orange should not be added directly if it triggers eviction decrements")
		}
	}

	// Now add "pear" with increment 2.
	// apple becomes 3 - 2 = 1.
	// banana becomes 1 - 2 = -1 (evicted).
	mg.Update("pear", 2)

	candidates = mg.Query()
	foundBanana := false
	for _, c := range candidates {
		if c == "banana" {
			foundBanana = true
		}
	}
	if foundBanana {
		t.Error("banana should have been fully evicted after falling below 0")
	}
}

func TestMisraGriesReset(t *testing.T) {
	mg := misragries.New(4)
	mg.Update("a", 10)
	mg.Update("b", 10)

	mg.Reset()

	candidates := mg.Query()
	if len(candidates) != 0 {
		t.Errorf("Expected 0 candidates after Reset, got %d", len(candidates))
	}
}

func TestMisraGriesCoverage(t *testing.T) {
	// Test k <= 1 boundary returns nil
	if misragries.New(0) != nil {
		t.Error("Expected New(0) to return nil")
	}
	if misragries.New(1) != nil {
		t.Error("Expected New(1) to return nil")
	}

	mg := misragries.New(3)
	if mg == nil {
		t.Fatal("Expected New(3) to be non-nil")
	}

	// Test non-positive counts are ignored
	mg.Update("a", 0)
	mg.Update("a", -5)
	if mg.L1() != 0 {
		t.Errorf("Expected L1 norm to be 0, got %d", mg.L1())
	}

	// Test L1 matches norm
	mg.Update("a", 10)
	if mg.L1() != 10 {
		t.Errorf("Expected L1 norm to be 10, got %d", mg.L1())
	}

	// Update already tracked item
	mg.Update("a", 5)
	if mg.L1() != 15 {
		t.Errorf("Expected L1 norm to be 15, got %d", mg.L1())
	}
}
