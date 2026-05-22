//
// spacesaving_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package spacesaving_test

import (
	"fmt"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/spacesaving"
)

func TestSpaceSavingBasic(t *testing.T) {
	ss := spacesaving.New(3)
	if ss == nil {
		t.Fatal("Expected New to return SpaceSaving instance")
	}

	// Insert items
	ss.Update("apple", 10)
	ss.Update("banana", 5)
	ss.Update("orange", 15)

	candidates := ss.Query()
	if len(candidates) != 3 {
		t.Fatalf("Expected 3 candidates, got %d", len(candidates))
	}

	// Verify order descending by count: orange (15), apple (10), banana (5)
	if candidates[0] != "orange" {
		t.Errorf("Expected orange at index 0, got %s", candidates[0])
	}
	if candidates[1] != "apple" {
		t.Errorf("Expected apple at index 1, got %s", candidates[1])
	}
	if candidates[2] != "banana" {
		t.Errorf("Expected banana at index 2, got %s", candidates[2])
	}

	// Verify Space returns non-zero value
	if ss.Space() == 0 {
		t.Error("Expected Space to return non-zero memory footprint")
	}
}

func TestSpaceSavingReplacement(t *testing.T) {
	ss := spacesaving.New(3)

	ss.Update("apple", 10)
	ss.Update("banana", 5)
	ss.Update("orange", 15)

	// Since ss is full, adding "grape" should replace the minimum element ("banana" (5))
	ss.Update("grape", 3)

	candidates := ss.Query()
	if len(candidates) != 3 {
		t.Fatalf("Expected 3 candidates, got %d", len(candidates))
	}

	// The candidate banana must be replaced by grape.
	foundGrape := false
	for _, c := range candidates {
		if c == "banana" {
			t.Error("banana should have been evicted")
		}
		if c == "grape" {
			foundGrape = true
		}
	}
	if !foundGrape {
		t.Error("Expected grape to be found in candidates list")
	}
}

func TestSpaceSavingReset(t *testing.T) {
	ss := spacesaving.New(5)
	ss.Update("a", 10)
	ss.Update("b", 20)

	ss.Reset()

	candidates := ss.Query()
	if len(candidates) != 0 {
		t.Errorf("Expected 0 candidates after Reset, got %d", len(candidates))
	}
}

func TestSpaceSavingLargeStream(t *testing.T) {
	ss := spacesaving.New(5)

	// Stream elements with highly skewed distribution
	for i := 0; i < 1000; i++ {
		ss.Update("heavy1", 10)
		ss.Update("heavy2", 5)
		if i%10 == 0 {
			ss.Update(fmt.Sprintf("rare-%d", i), 1)
		}
	}

	candidates := ss.Query()
	// heavy1 and heavy2 should easily be present and in correct order
	if len(candidates) > 5 {
		t.Errorf("Candidates length %d exceeds tracker capacity 5", len(candidates))
	}

	if candidates[0] != "heavy1" {
		t.Errorf("Expected heavy1 to be top candidate, got %s", candidates[0])
	}
	if candidates[1] != "heavy2" {
		t.Errorf("Expected heavy2 to be second candidate, got %s", candidates[1])
	}
}
