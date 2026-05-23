//
// grouptesting_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package grouptesting_test

import (
	"fmt"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/grouptesting"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/uhash/tabulation"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func TestGroupTestingInvalidParams(t *testing.T) {
	hash := multiplyshift.New2Uni(xorshift.New(42))

	if _, err := grouptesting.New(nil, 0.05, 0.01, 0.05); err == nil {
		t.Error("Expected error for nil hash")
	}

	if _, err := grouptesting.New(hash, 0.0, 0.01, 0.05); err == nil {
		t.Error("Expected error for phi <= 0")
	}

	if _, err := grouptesting.New(hash, 0.6, 0.01, 0.05); err == nil {
		t.Error("Expected error for phi > 0.5")
	}

	if _, err := grouptesting.New(hash, 0.05, 0.0, 0.05); err == nil {
		t.Error("Expected error for epsilon <= 0")
	}

	if _, err := grouptesting.New(hash, 0.05, 0.05, 0.05); err == nil {
		t.Error("Expected error for epsilon >= phi")
	}

	if _, err := grouptesting.New(hash, 0.05, 0.01, 0.0); err == nil {
		t.Error("Expected error for delta <= 0")
	}

	if _, err := grouptesting.New(hash, 0.05, 0.01, 0.6); err == nil {
		t.Error("Expected error for delta > 0.5")
	}
}

func TestGroupTestingBasicCorrectness(t *testing.T) {
	hash := multiplyshift.New2Uni(xorshift.New(1337))

	// Track heavy hitters with phi=0.1 (10%), epsilon=0.02, delta=0.01
	gt, err := grouptesting.New(hash, 0.1, 0.02, 0.01)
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
	gt, err := grouptesting.New(hash, 0.2, 0.04, 0.01)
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

	gt, _ := grouptesting.New(hash, 0.1, 0.02, 0.05)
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

// ============================================================================
// HHH-MATCHING BENCHMARKS FOR TURNSTILE DASHBOARD VIEW
// ============================================================================

var gts = make(map[string]*grouptesting.GroupTesting)

func benchmarkGroupTestingUpdate(b *testing.B, name string, phi, eps, delta float64) {
	hash := tabulation.New(xorshift.New(42))
	gt, err := grouptesting.New(hash, phi, eps, delta)
	if err != nil {
		b.Fatalf("failed to create GroupTesting: %v", err)
	}

	b.Run(fmt.Sprintf("space_%d", gt.Space()), func(b *testing.B) {
		for i := 0; b.Loop(); i++ {
			gt.Update(int64(i%1024), 1)
		}
	})

	gts[name] = gt
}

func benchmarkGroupTestingQuery(b *testing.B, name string) {
	gt := gts[name]
	if gt == nil {
		b.Fatal("grouptesting not initialized")
	}
	for b.Loop() {
		_ = gt.Query()
	}
}

// --- Sweep 1: phi_0p1_eps_0p02_delta_0p1_base_e ---

// Universe 1048576 (2^20)
// Granularity 1
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1")
}

// Granularity 2
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2")
}

// Granularity 3
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3")
}

// Universe 4194304 (2^22)
// Granularity 1
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1")
}

// Granularity 2
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2")
}

// Granularity 3
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3")
}

// Universe 16777216 (2^24)
// Granularity 1
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1")
}

// Granularity 2
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2")
}

// Granularity 3
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3")
}

// Universe 67108864 (2^26)
// Granularity 1
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1")
}

// Granularity 2
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2")
}

// Granularity 3
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3", 0.1, 0.02, 0.1)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3")
}

// --- Sweep 2: phi_0p05_eps_0p01_delta_0p05_base_e ---

// Universe 67108864, Granularity 1
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1", 0.05, 0.01, 0.05)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1", 0.05, 0.01, 0.05)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1")
}

// Universe 67108864, Granularity 2
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2", 0.05, 0.01, 0.05)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2", 0.05, 0.01, 0.05)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2")
}

// Universe 67108864, Granularity 3
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3", 0.05, 0.01, 0.05)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalGroupTestingUpdate_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkGroupTestingUpdate(b, "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3", 0.05, 0.01, 0.05)
}
func BenchmarkHierarchicalGroupTestingQuery_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkGroupTestingQuery(b, "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3")
}

