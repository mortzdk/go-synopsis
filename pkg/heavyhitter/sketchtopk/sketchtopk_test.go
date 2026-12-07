//
// sketchtopk_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package sketchtopk_test

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sketchtopk"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestSketchHeapBasic(t *testing.T) {
	hCM := carterwegman.New2UniP2(mwc.New(42))
	shCM, err := sketchtopk.NewCountMinHeap(3, hCM, 2.0, 0.005, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize CountMinHeap: %v", err)
	}

	hSketch := carterwegman.New2UniP2(mwc.New(42))
	shSketch, err := sketchtopk.NewCountSketchHeap(3, hSketch, 3.0, 0.05, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize CountSketchHeap: %v", err)
	}

	hMed := carterwegman.New2UniP2(mwc.New(42))
	shMed, err := sketchtopk.NewCountMedianHeap(3, hMed, 2.0, 0.005, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize CountMedianHeap: %v", err)
	}

	trackers := []struct {
		name string
		sh   *sketchtopk.SketchHeap
	}{
		{"CountMinHeap", shCM},
		{"CountSketchHeap", shSketch},
		{"CountMedianHeap", shMed},
	}

	for _, tc := range trackers {
		t.Run(tc.name, func(t *testing.T) {
			tc.sh.Update("apple", 10)
			tc.sh.Update("banana", 5)
			tc.sh.Update("orange", 15)

			candidates := tc.sh.Query()
			if len(candidates) != 3 {
				t.Fatalf("Expected 3 candidates, got %d", len(candidates))
			}

			// In a min-heap of capacity 3 tracking apple (10), banana (5), orange (15),
			// the minimum element (banana) must be at the root (index 0).
			if candidates[0] != "banana" {
				t.Errorf("Expected banana at root, got %s", candidates[0])
			}

			// Verify presence of all three
			foundApple := false
			foundBanana := false
			foundOrange := false
			for _, c := range candidates {
				if c == "apple" {
					foundApple = true
				}
				if c == "banana" {
					foundBanana = true
				}
				if c == "orange" {
					foundOrange = true
				}
			}
			if !foundApple || !foundBanana || !foundOrange {
				t.Errorf("Missing expected candidates in query output: %v", candidates)
			}

			if tc.sh.Space() == 0 {
				t.Error("Expected Space to return non-zero footprint")
			}
		})
	}
}

func TestSketchHeapReplacement(t *testing.T) {
	hCM := carterwegman.New2UniP2(mwc.New(42))
	sh, err := sketchtopk.NewCountMinHeap(3, hCM, 2.0, 0.01, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize CountMinHeap: %v", err)
	}

	sh.Update("apple", 100)
	sh.Update("banana", 50)
	sh.Update("orange", 150)

	// Heap is full. Let's insert a small element which should NOT replace banana (50)
	sh.Update("grape", 1)

	candidates := sh.Query()
	for _, c := range candidates {
		if c == "grape" {
			t.Error("grape should not have entered the heap")
		}
	}

	// Now insert a large element which should replace banana (50)
	sh.Update("grape", 80)

	candidates = sh.Query()
	foundBanana := false
	foundGrape := false
	for _, c := range candidates {
		if c == "banana" {
			foundBanana = true
		}
		if c == "grape" {
			foundGrape = true
		}
	}

	if foundBanana {
		t.Error("banana should have been evicted")
	}
	if !foundGrape {
		t.Error("grape should have entered the heap")
	}
}

func TestSketchHeapReset(t *testing.T) {
	hCM := carterwegman.New2UniP2(mwc.New(42))
	sh, err := sketchtopk.NewCountMinHeap(3, hCM, 2.0, 0.01, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize CountMinHeap: %v", err)
	}

	sh.Update("a", 10)
	sh.Update("b", 20)

	sh.Reset()

	candidates := sh.Query()
	if len(candidates) != 0 {
		t.Errorf("Expected 0 candidates after Reset, got %d", len(candidates))
	}
}

func TestSketchHeapCoverage(t *testing.T) {
	hCM := carterwegman.New2UniP2(mwc.New(42))
	sh, err := sketchtopk.NewCountMinHeap(3, hCM, 2.0, 0.01, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize: %v", err)
	}

	// 1. Test New bounds checking
	if s, err := sketchtopk.New(0, countmin.New()); s != nil || err == nil || err.Error() != "k must be positive" {
		t.Errorf("Expected New(0, ...) to return nil, \"k must be positive\", got %v, %v", s, err)
	}
	if s, err := sketchtopk.New(3, nil); s != nil || err == nil || err.Error() != "sketch must not be nil" {
		t.Errorf("Expected New(3, nil) to return nil, \"sketch must not be nil\", got %v, %v", s, err)
	}

	// 2. Test NewCountMinHeap, NewCountSketchHeap and NewCountMedianHeap Init errors
	if _, err := sketchtopk.NewCountMinHeap(3, hCM, 1.0, 0.01, 0.1); err == nil {
		t.Error("Expected error for base < 2 in CountMinHeap")
	}
	if _, err := sketchtopk.NewCountSketchHeap(3, hCM, 1.9, 0.01, 0.1); err == nil {
		t.Error("Expected error for factor <= 2 in CountSketchHeap")
	}
	if _, err := sketchtopk.NewCountMedianHeap(3, hCM, 1.0, 0.01, 0.1); err == nil {
		t.Error("Expected error for base < 2 in CountMedianHeap")
	}

	// 3. Test Update non-positive counts
	sh.Update("a", 0)
	sh.Update("a", -5)
	if sh.L1() != 0 {
		t.Errorf("Expected L1 norm to be 0, got %d", sh.L1())
	}

	// 4. Test L1 matches norm
	sh.Update("a", 10)
	if sh.L1() != 10 {
		t.Errorf("Expected L1 norm to be 10, got %d", sh.L1())
	}
}

func TestSketchHeapZipf(t *testing.T) {
	r := rand.New(rand.NewSource(42))
	zipf := rand.NewZipf(r, 1.2, 2.0, 100)

	hCM := carterwegman.New2UniP2(mwc.New(42))
	shCM, err := sketchtopk.NewCountMinHeap(5, hCM, 2.0, 0.001, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize CountMinHeap: %v", err)
	}

	hSketch := carterwegman.New2UniP2(mwc.New(42))
	shSketch, err := sketchtopk.NewCountSketchHeap(5, hSketch, 3.0, 0.01, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize CountSketchHeap: %v", err)
	}

	hMed := carterwegman.New2UniP2(mwc.New(42))
	shMed, err := sketchtopk.NewCountMedianHeap(5, hMed, 2.0, 0.001, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize CountMedianHeap: %v", err)
	}

	// Track exact frequencies to evaluate recall
	exactCounts := make(map[string]int64)

	for i := 0; i < 5000; i++ {
		val := zipf.Uint64()
		item := fmt.Sprintf("item-%d", val)
		exactCounts[item]++
		shCM.Update(item, 1)
		shSketch.Update(item, 1)
		shMed.Update(item, 1)
	}

	// Find the exact top 5 items
	type exactNode struct {
		item  string
		count int64
	}
	exactList := make([]exactNode, 0, len(exactCounts))
	for k, v := range exactCounts {
		exactList = append(exactList, exactNode{k, v})
	}
	for i := 1; i < len(exactList); i++ {
		key := exactList[i]
		j := i - 1
		for j >= 0 && exactList[j].count < key.count {
			exactList[j+1] = exactList[j]
			j--
		}
		exactList[j+1] = key
	}

	exactTop5 := make(map[string]bool)
	for i := 0; i < 5 && i < len(exactList); i++ {
		exactTop5[exactList[i].item] = true
	}

	// Verify that Count-Min, Count-Sketch and Count-Median identify at least 3 out of 5 top heavy hitters
	verifyTracker := func(name string, query func() []string) {
		candidates := query()
		matchCount := 0
		for _, c := range candidates {
			if exactTop5[c] {
				matchCount++
			}
		}
		if matchCount < 3 {
			t.Errorf("%s: Expected at least 3 top candidates identified under Zipfian stream, got %d", name, matchCount)
		}
	}

	verifyTracker("CountMinHeap", shCM.Query)
	verifyTracker("CountSketchHeap", shSketch.Query)
	verifyTracker("CountMedianHeap", shMed.Query)
}
