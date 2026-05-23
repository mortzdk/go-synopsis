//
// adapters_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package heavyhitter_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/lossycounting"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/misragries"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sketchtopk"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/spacesaving"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

// Compile-time checks to verify that both Hierarchical and HierarchicalConstant
// natively satisfy the HeavyHitterInteger interface without any wrappers.
var (
	_ heavyhitter.HeavyHitterInteger = (*hierarchical.Hierarchical)(nil)
	_ heavyhitter.HeavyHitterInteger = (*constant.HierarchicalConstant)(nil)
)

func TestDeterministicHeavyHitterIntegerBasic(t *testing.T) {
	// Initialize the flat HeavyHitter trackers
	ss := spacesaving.New(5)
	mg := misragries.New(5)

	hash := multiplyshift.New2Uni(xorshift.New(42))
	sh, err := sketchtopk.NewCountMinHeap(5, hash, 2.0, 0.005, 0.1)
	if err != nil {
		t.Fatalf("Failed to initialize CountMinHeap: %v", err)
	}

	lc, err := lossycounting.New(0.1)
	if err != nil {
		t.Fatalf("Failed to initialize LossyCounting: %v", err)
	}

	trackers := []struct {
		name string
		itk  heavyhitter.HeavyHitterInteger
	}{
		{"SpaceSavingInt", heavyhitter.NewDeterministicHeavyHitterInteger(ss)},
		{"MisraGriesInt", heavyhitter.NewDeterministicHeavyHitterInteger(mg)},
		{"SketchHeapInt", heavyhitter.NewDeterministicHeavyHitterInteger(sh)},
		{"LossyCountingInt", heavyhitter.NewDeterministicHeavyHitterInteger(lc)},
	}

	for _, tc := range trackers {
		t.Run(tc.name, func(t *testing.T) {
			if tc.itk == nil {
				t.Fatal("Expected NewDeterministicHeavyHitterInteger to return a non-nil adapter")
			}

			// Update with integer items
			tc.itk.Update(42, 10)
			tc.itk.Update(999, 5)
			tc.itk.Update(123456789, 15)

			items := tc.itk.Query()
			if len(items) != 3 {
				t.Fatalf("Expected 3 items, got %d", len(items))
			}

			// Verify presence of all three expected heavy elements
			found42 := false
			found999 := false
			found123456789 := false
			for _, item := range items {
				if item == 42 {
					found42 = true
				}
				if item == 999 {
					found999 = true
				}
				if item == 123456789 {
					found123456789 = true
				}
			}
			if !found42 || !found999 || !found123456789 {
				t.Errorf("Expected candidates [42, 999, 123456789] to be returned, got %v", items)
			}

			// Verify Space() works
			if tc.itk.Space() == 0 {
				t.Error("Expected Space to return non-zero memory footprint")
			}

			// Test Reset
			tc.itk.Reset()
			itemsAfterReset := tc.itk.Query()
			if len(itemsAfterReset) != 0 {
				t.Errorf("Expected 0 items after Reset, got %d", len(itemsAfterReset))
			}
		})
	}
}

func TestHierarchicalHeavyHitterIntegerNative(t *testing.T) {
	phi := 0.1
	epsilon := 0.05
	delta := 0.2
	base := 2.0
	universe := int64(1 << 16)
	granularity := uint8(2)

	// Initialize hierarchical heavy hitters directly in constructor
	hhStandard, err := hierarchical.New(countmin.New, carterwegman.New1Uni(xorshift.New(42)), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Fatalf("Failed to initialize standard HHH: %v", err)
	}

	hhConstant, err := constant.New(countmin.New, carterwegman.New1Uni(xorshift.New(42)), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Fatalf("Failed to initialize constant HHH: %v", err)
	}

	// Verify both standard and constant HHH satisfy HeavyHitterInteger natively in active tests
	hhhTrackers := []struct {
		name string
		itk  heavyhitter.HeavyHitterInteger
	}{
		{"HierarchicalStandardNatively", hhStandard},
		{"HierarchicalConstantNatively", hhConstant},
	}

	for _, tc := range hhhTrackers {
		t.Run(tc.name, func(t *testing.T) {
			// Update the tree with heavy elements
			// Total count will be 1000
			tc.itk.Update(100, 500) // 50% frequency (well above threshold)
			tc.itk.Update(200, 100) // 10% frequency (equal to phi, might not pass due to epsilon)
			tc.itk.Update(300, 400) // 40% frequency (above threshold)

			items := tc.itk.Query()
			
			// We expect the very heavy elements (100 and 300) to be returned
			// Verify that the query returned them
			found100 := false
			found300 := false
			for _, item := range items {
				if item == 100 {
					found100 = true
				}
				if item == 300 {
					found300 = true
				}
			}

			if !found100 {
				t.Errorf("Expected 100 to be found as a heavy hitter, but was not. Got: %v", items)
			}
			if !found300 {
				t.Errorf("Expected 300 to be found as a heavy hitter, but was not. Got: %v", items)
			}

			// Verify Space() works
			if tc.itk.Space() == 0 {
				t.Error("Expected Space to return non-zero memory footprint")
			}

			// Test Reset
			tc.itk.Reset()
			itemsAfterReset := tc.itk.Query()
			if len(itemsAfterReset) != 0 {
				t.Errorf("Expected 0 items after Reset, got %d", len(itemsAfterReset))
			}
		})
	}
}

func TestDeterministicHeavyHitterIntegerNilSafety(t *testing.T) {
	if adapter := heavyhitter.NewDeterministicHeavyHitterInteger(nil); adapter != nil {
		t.Error("Expected NewDeterministicHeavyHitterInteger(nil) to return nil")
	}
}
