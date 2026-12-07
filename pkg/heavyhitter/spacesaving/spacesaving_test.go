//
// spacesaving_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package spacesaving

import (
	"fmt"
	"testing"
)

func TestSpaceSavingInternalCoverage(t *testing.T) {
	// 1. Test minBucket == nil || minBucket.head == nil safety checks
	s := &SpaceSaving{
		k:       2,
		nodeMap: make(map[string]*Node),
	}
	// Simulate capacity is full but bucketHead is nil
	s.nodeMap["a"] = &Node{item: "a", count: 10}
	s.nodeMap["b"] = &Node{item: "b", count: 20}
	// This should return early without panic or replacement
	s.Update("c", 5)

	// 2. Test removeNodeFromBucket where node.bucket == nil
	node := &Node{item: "orphan", count: 10}
	s.removeNodeFromBucket(node) // should return early safely

	// 3. Test node.prev != nil in removeNodeFromBucket
	ss, err := New(3)
	if err != nil {
		t.Fatalf("New(3) failed: %v", err)
	}
	ss.Update("apple", 10)
	ss.Update("banana", 10) // apple and banana now share the same bucket (value 10)
	// banana has prev = apple. Now update banana to trigger removal of banana with prev != nil
	ss.Update("banana", 5)
}

func TestSpaceSavingBasic(t *testing.T) {
	ss, err := New(3)
	if err != nil || ss == nil {
		t.Fatalf("Expected New to return SpaceSaving instance, got err=%v", err)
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
	ss, err := New(3)
	if err != nil {
		t.Fatalf("New(3) failed: %v", err)
	}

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
	ss, err := New(5)
	if err != nil {
		t.Fatalf("New(5) failed: %v", err)
	}
	ss.Update("a", 10)
	ss.Update("b", 20)

	ss.Reset()

	candidates := ss.Query()
	if len(candidates) != 0 {
		t.Errorf("Expected 0 candidates after Reset, got %d", len(candidates))
	}
}

func TestSpaceSavingLargeStream(t *testing.T) {
	ss, err := New(5)
	if err != nil {
		t.Fatalf("New(5) failed: %v", err)
	}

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

func TestSpaceSavingCoverage(t *testing.T) {
	// Test k <= 0 boundary
	if s, err := New(0); s != nil || err == nil || err.Error() != "k must be positive" {
		t.Errorf("Expected New(0) to return nil, \"k must be positive\", got %v, %v", s, err)
	}
	if s, err := New(-5); s != nil || err == nil || err.Error() != "k must be positive" {
		t.Errorf("Expected New(-5) to return nil, \"k must be positive\", got %v, %v", s, err)
	}

	ss, err := New(3)
	if err != nil || ss == nil {
		t.Fatalf("Expected New(3) to be non-nil, got err=%v", err)
	}

	// Test non-positive update ignored
	ss.Update("a", 0)
	ss.Update("a", -5)
	if ss.L1() != 0 {
		t.Errorf("Expected L1 norm to be 0, got %d", ss.L1())
	}

	// Test L1 matches norm
	ss.Update("a", 10)
	if ss.L1() != 10 {
		t.Errorf("Expected L1 norm to be 10, got %d", ss.L1())
	}
}
