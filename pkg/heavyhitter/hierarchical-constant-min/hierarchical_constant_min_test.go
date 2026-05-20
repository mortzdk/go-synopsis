package constantmin

import (
	"fmt"
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/sketch"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/uhash/tabulation"
)

func TestHierarchicalConstantMinGranularityError(t *testing.T) {
	hh := New()

	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(0) // invalid granularity (must be >= 1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error for granularity = 0, but got nil")
	}
}

func TestHierarchicalConstantMinLargeGranularity(t *testing.T) {
	hh := New()

	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 4.0
	universe := int64(1024)
	granularity := uint8(2) // k = 4

	err := hh.Init(countmin.New, carterwegman.New2Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Fatalf("unexpected initialization error for granularity = 2: %v", err)
	}

	if hh.Granularity() != 2 {
		t.Errorf("expected granularity 2, got %v", hh.Granularity())
	}

	if hh.BranchingFactor() != 4 {
		t.Errorf("expected branching factor 4, got %v", hh.BranchingFactor())
	}

	// Simple check that updates and queries run successfully
	hh.Update(100, 150)
	hh.Update(200, 200)

	results := hh.Query()
	if len(results) == 0 {
		t.Errorf("expected to find heavy hitter candidates, got none")
	}
}

func TestHierarchicalConstantMinParametersPhiLessThanEpsilon(t *testing.T) {
	hh := New()

	phi := 0.01
	epsilon := 0.05
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error for phi <= epsilon, but got nil")
	}
}

func TestHierarchicalConstantMinParametersTooLargeEpsilon(t *testing.T) {
	hh := New()

	phi := 0.7
	epsilon := 0.6
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error for epsilon > 0.5, but got nil")
	}
}

func TestHierarchicalConstantMinParameters(t *testing.T) {
	hh := New()

	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Fatalf("unexpected initialization error: %v", err)
	}

	if hh.Phi() != phi {
		t.Errorf("phi: expected %v, got %v", phi, hh.Phi())
	}

	if hh.Epsilon() != epsilon {
		t.Errorf("epsilon: expected %v, got %v", epsilon, hh.Epsilon())
	}

	if hh.Delta() != delta {
		t.Errorf("delta: expected %v, got %v", delta, hh.Delta())
	}

	if hh.Base() != base {
		t.Errorf("base: expected %v, got %v", base, hh.Base())
	}

	if hh.Universe() != universe {
		t.Errorf("universe: expected %v, got %v", universe, hh.Universe())
	}

	if hh.Granularity() != granularity {
		t.Errorf("granularity: expected %v, got %v", granularity, hh.Granularity())
	}

	if hh.BranchingFactor() != uint64(1<<granularity) {
		t.Errorf("branching factor: expected %v, got %v", uint64(1<<granularity), hh.BranchingFactor())
	}

	if hh.L1() != 0 {
		t.Errorf("L1: expected 0, got %v", hh.L1())
	}
}

func TestHierarchicalConstantMinUpdateAndQuery(t *testing.T) {
	hh := New()

	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 2.0
	universe := int64(1024) // 10 bits depth = 10 layers
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New2Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Fatalf("unexpected initialization error: %v", err)
	}

	// Total increments (l1) will be 1000
	// Heavy hitters threshold: 10% = 100
	// 500 will have value 50 (5% - not HH)
	// 501 will have value 150 (15% - heavy hitter at leaf)
	// 502 will have value 250 (25% - heavy hitter at leaf)
	// 100 will have value 300 (30% - heavy hitter at leaf)
	// Remaining 250 elements will be distributed value-10 increments to simulate background noise

	hh.Update(50, 50)
	hh.Update(150, 150)
	hh.Update(250, 250)
	hh.Update(300, 300)

	// Add noise
	for i := int64(0); i < 25; i++ {
		hh.Update(i*4, 10)
	}

	if hh.L1() != 1000 {
		t.Errorf("L1: expected 1000, got %v", hh.L1())
	}

	results := hh.Query()

	// 150, 250, and 300 must be returned as heavy hitters since their frequency >= 100
	// 50 should not be returned (frequency 50 < 100 - 20)
	expectedHH := map[int64]bool{
		150: true,
		250: true,
		300: true,
	}

	for _, val := range results {
		if val == 50 {
			t.Errorf("value 50 incorrectly detected as heavy hitter")
		}
		if expectedHH[val] {
			delete(expectedHH, val)
		}
	}

	if len(expectedHH) > 0 {
		t.Errorf("some expected heavy hitters were not detected: %v", expectedHH)
	}
}

func TestHierarchicalConstantMinReset(t *testing.T) {
	hh := New()

	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 2.0
	universe := int64(1024)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New2Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Fatalf("unexpected initialization error: %v", err)
	}

	hh.Update(150, 150)
	hh.Update(250, 250)

	if hh.L1() != 400 {
		t.Errorf("L1: expected 400, got %v", hh.L1())
	}

	hh.Reset()

	if hh.L1() != 0 {
		t.Errorf("L1: expected 0 after reset, got %v", hh.L1())
	}

	results := hh.Query()
	if len(results) != 0 {
		t.Errorf("expected 0 heavy hitters after reset, got %v", results)
	}
}

func TestHierarchicalConstantMinExtensiveParameters(t *testing.T) {
	// Define the test grids (all using base = 4.0 for compatibility with CountMedian and CountMin)
	paramGrids := []struct {
		phi         float64
		epsilon     float64
		delta       float64
		base        float64
		universe    int64
		granularity uint8
	}{
		{phi: 0.10, epsilon: 0.02, delta: 0.1, base: 4.0, universe: 1024, granularity: 1}, // k=2
		{phi: 0.05, epsilon: 0.01, delta: 0.2, base: 4.0, universe: 256, granularity: 2},  // k=4
		{phi: 0.20, epsilon: 0.04, delta: 0.1, base: 4.0, universe: 4096, granularity: 1}, // k=2
		{phi: 0.15, epsilon: 0.03, delta: 0.2, base: 4.0, universe: 512, granularity: 3},  // k=8
		{phi: 0.08, epsilon: 0.02, delta: 0.1, base: 4.0, universe: 1024, granularity: 2}, // k=4
	}

	sketches := []struct {
		name    string
		factory sketch.Factory
	}{
		{"CountMin", countmin.New},
		{"CountMedian", countmedian.New},
	}

	hashes := []struct {
		name string
		gen  func() uhash.Uhash
	}{
		{"CarterWegman", func() uhash.Uhash { return carterwegman.New2Uni() }},
		{"MultiplyShift", func() uhash.Uhash { return multiplyshift.New2Uni() }},
		{"Tabulation", func() uhash.Uhash { return tabulation.New() }},
	}

	for _, g := range paramGrids {
		for _, sk := range sketches {
			for _, hs := range hashes {
				testName := fmt.Sprintf("Grid_phi%.2f_eps%.2f_del%.2f_gran%d_%s_%s",
					g.phi, g.epsilon, g.delta, g.granularity, sk.name, hs.name)

				t.Run(testName, func(t *testing.T) {
					hh := New()
					h := hs.gen()
					h.Seed(1337)

					err := hh.Init(sk.factory, h, queue.NewFIFO, g.phi, g.epsilon, g.delta, g.base, g.universe, g.granularity)
					if err != nil {
						t.Fatalf("Failed to initialize heavy hitter: %v", err)
					}

					// Let N = 5000
					N := 5000

					// heavyKey (must be returned): frequency at least phi * N + 50
					heavyKey := int64(g.universe / 3)
					countHeavy := int64(math.Ceil(g.phi*float64(N))) + 50

					// nonHeavyKey (must NOT be returned): frequency less than (phi - epsilon) * N - 50
					nonHeavyKey := int64(g.universe * 2 / 3)
					countNonHeavy := int64(math.Floor((g.phi-g.epsilon)*float64(N))) - 50
					if countNonHeavy < 0 {
						countNonHeavy = 0
					}

					// Perform insertions
					hh.Update(heavyKey, countHeavy)
					if countNonHeavy > 0 {
						hh.Update(nonHeavyKey, countNonHeavy)
					}

					// Background noise to reach exactly N
					var currentL1 int64 = countHeavy + countNonHeavy
					noiseKey := int64(0)
					for currentL1 < int64(N) {
						if noiseKey == heavyKey || noiseKey == nonHeavyKey {
							noiseKey++
							continue
						}
						hh.Update(noiseKey, 1)
						currentL1++
						noiseKey = (noiseKey + 1) % 50
					}

					if hh.L1() != uint64(N) {
						t.Errorf("expected L1 of %d, got %v", N, hh.L1())
					}

					results := hh.Query()

					foundHeavy := false
					foundNonHeavy := false
					for _, val := range results {
						if val == heavyKey {
							foundHeavy = true
						}
						if val == nonHeavyKey {
							foundNonHeavy = true
						}
					}

					if !foundHeavy {
						t.Errorf("heavy hitter %d (count %d, threshold %f) was not detected", heavyKey, countHeavy, g.phi*float64(N))
					}

					if foundNonHeavy && countNonHeavy < int64(math.Floor((g.phi-g.epsilon)*float64(N))) {
						t.Errorf("non-heavy item %d (count %d, threshold %f, bound %f) was incorrectly detected as heavy hitter",
							nonHeavyKey, countNonHeavy, g.phi*float64(N), (g.phi-g.epsilon)*float64(N))
					}

					// Reset correctness check
					hh.Reset()
					if hh.L1() != 0 {
						t.Errorf("expected L1 = 0 after Reset, got %d", hh.L1())
					}
					if len(hh.Query()) != 0 {
						t.Errorf("expected 0 query results after Reset, got %v", hh.Query())
					}
				})
			}
		}
	}
}

var hhs = make(map[string]*HierarchicalConstantMin)

func benchmarkHierarchicalConstantMinUpdate(b *testing.B, h uhash.Uhash, name string) {
	hh := New().(*HierarchicalConstantMin)
	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 2.0
	universe := int64(1024)
	granularity := uint8(1)

	_ = hh.Init(countmin.New, h, queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)

	for i := 0; b.Loop(); i++ {
		hh.Update(int64(i%1024), 1)
	}

	hhs[name] = hh
}

func benchmarkHierarchicalConstantMinQuery(b *testing.B, name string) {
	hh := hhs[name]
	if hh == nil {
		b.Fatal("heavy hitter not initialized")
	}
	for b.Loop() {
		_ = hh.Query()
	}
}

func BenchmarkHierarchicalConstantMinUpdateCW2Uni(b *testing.B) {
	benchmarkHierarchicalConstantMinUpdate(b, carterwegman.New2Uni(), "CW2Uni")
}

func BenchmarkHierarchicalConstantMinQueryCW2Uni(b *testing.B) {
	benchmarkHierarchicalConstantMinQuery(b, "CW2Uni")
}

func BenchmarkHierarchicalConstantMinUpdateMS2Uni(b *testing.B) {
	benchmarkHierarchicalConstantMinUpdate(b, multiplyshift.New2Uni(), "MS2Uni")
}

func BenchmarkHierarchicalConstantMinQueryMS2Uni(b *testing.B) {
	benchmarkHierarchicalConstantMinQuery(b, "MS2Uni")
}

func BenchmarkHierarchicalConstantMinUpdateTabulation(b *testing.B) {
	benchmarkHierarchicalConstantMinUpdate(b, tabulation.New(), "Tabulation")
}

func BenchmarkHierarchicalConstantMinQueryTabulation(b *testing.B) {
	benchmarkHierarchicalConstantMinQuery(b, "Tabulation")
}
