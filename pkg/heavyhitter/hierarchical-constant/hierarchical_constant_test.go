package constant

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
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func TestHierarchicalConstantGranularityError(t *testing.T) {
	hh := New()

	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(0) // invalid granularity (must be >= 1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(xorshift.New(42)), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error for granularity = 0, but got nil")
	}
}

func TestHierarchicalConstantLargeGranularity(t *testing.T) {
	hh := New()

	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 4.0
	universe := int64(1024)
	granularity := uint8(2) // k = 4

	err := hh.Init(countmin.New, carterwegman.New2Uni(xorshift.New(42)), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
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

func TestHierarchicalConstantParametersPhiLessThanEpsilon(t *testing.T) {
	hh := New()

	phi := 0.01
	epsilon := 0.05
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(xorshift.New(42)), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error for phi <= epsilon, but got nil")
	}
}

func TestHierarchicalConstantParametersTooLargeEpsilon(t *testing.T) {
	hh := New()

	phi := 0.7
	epsilon := 0.6
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(xorshift.New(42)), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error for epsilon > 0.5, but got nil")
	}
}

func TestHierarchicalConstantParameters(t *testing.T) {
	hh := New()

	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(xorshift.New(42)), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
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

func TestHierarchicalConstantUpdateAndQuery(t *testing.T) {
	hh := New()

	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 2.0
	universe := int64(1024) // 10 bits depth = 10 layers
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New2Uni(xorshift.New(42)), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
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

func TestHierarchicalConstantReset(t *testing.T) {
	hh := New()

	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 2.0
	universe := int64(1024)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New2Uni(xorshift.New(42)), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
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

func TestHierarchicalConstantExtensiveParameters(t *testing.T) {
	// Define the test grids (all using base = 4.0 for compatibility with CountMedian and CountMin)
	paramGrids := []struct {
		phi         float64
		epsilon     float64
		delta       float64
		base        float64
		universe    int64
		granularity uint8
	}{
		{phi: 0.10, epsilon: 0.02, delta: 0.1, base: 4.0, universe: 1048576, granularity: 1},    // k=2, large universe (2^20) -> forces sketches!
		{phi: 0.05, epsilon: 0.01, delta: 0.2, base: 4.0, universe: 256, granularity: 2},        // k=4, small universe
		{phi: 0.20, epsilon: 0.04, delta: 0.1, base: 4.0, universe: 16777216, granularity: 1},   // k=2, large universe (2^24) -> forces sketches!
		{phi: 0.15, epsilon: 0.03, delta: 0.2, base: 4.0, universe: 512, granularity: 3},        // k=8, small universe
		{phi: 0.08, epsilon: 0.02, delta: 0.1, base: 4.0, universe: 1048576, granularity: 2},    // k=4, large universe (2^20) -> forces sketches!
		{phi: 0.10, epsilon: 0.02, delta: 0.1, base: math.E, universe: 1048576, granularity: 1}, // k=2, large universe (2^20) -> base e!
		{phi: 0.08, epsilon: 0.02, delta: 0.1, base: math.E, universe: 1048576, granularity: 2}, // k=4, large universe (2^20) -> base e!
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
		{"CarterWegman", func() uhash.Uhash { return carterwegman.New2Uni(xorshift.New(42)) }},
		{"MultiplyShift", func() uhash.Uhash { return multiplyshift.New2Uni(xorshift.New(42)) }},
		{"Tabulation", func() uhash.Uhash { return tabulation.New(xorshift.New(42)) }},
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

func TestHierarchicalConstantThesisMetrics(t *testing.T) {
	// We will verify the heavy hitter algorithm using the exact thesis metrics:
	// 1. Recall must be exactly 100% (1.0).
	// 2. Actual Errors count must be exactly 0 (no element returned with true frequency < (phi - epsilon) * L1).

	// Default parameters similar to thesis but scaled for reliable testing across different skews
	phi := 0.02
	epsilon := 0.004
	delta := 0.05
	base := 4.0
	universe := int64(1048576) // 2^20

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
		{"CarterWegman", func() uhash.Uhash { return carterwegman.New2Uni(xorshift.New(42)) }},
		{"MultiplyShift", func() uhash.Uhash { return multiplyshift.New2Uni(xorshift.New(42)) }},
		{"Tabulation", func() uhash.Uhash { return tabulation.New(xorshift.New(42)) }},
	}

	granularities := []uint8{1, 2, 3}
	alphas := []float64{0.5, 1.0, 1.5, 2.0}

	for _, sk := range sketches {
		for _, hs := range hashes {
			for _, gran := range granularities {
				for _, alpha := range alphas {
					testName := fmt.Sprintf("%s_%s_gran%d_alpha%.1f", sk.name, hs.name, gran, alpha)
					t.Run(testName, func(t *testing.T) {
						hh := New()
						h := hs.gen()
						h.Seed(1337)

						err := hh.Init(sk.factory, h, queue.NewFIFO, phi, epsilon, delta, base, universe, gran)
						if err != nil {
							t.Fatalf("Failed to initialize heavy hitter: %v", err)
						}

						// Generate Zipfian skewed dataset
						// f(i) = floor(10000 / i^alpha) for i = 1 ... 200
						trueFreqs := make(map[int64]int64)
						var totalL1 int64 = 0
						for i := 1; i <= 200; i++ {
							freq := int64(10000.0 / math.Pow(float64(i), alpha))
							if freq == 0 {
								freq = 1
							}
							key := int64(i)
							trueFreqs[key] = freq
							totalL1 += freq
						}

						// Perform the updates to the heavy hitter
						for key, freq := range trueFreqs {
							hh.Update(key, freq)
						}

						if hh.L1() != uint64(totalL1) {
							t.Errorf("expected L1 of %d, got %v", totalL1, hh.L1())
						}

						// Query heavy hitters
						results := hh.Query()

						// Categorize results based on true frequencies
						thresholdHeavy := phi * float64(totalL1)
						thresholdError := (phi - epsilon) * float64(totalL1)

						trueHeavyHitters := make(map[int64]bool)
						for key, freq := range trueFreqs {
							if float64(freq) >= thresholdHeavy {
								trueHeavyHitters[key] = true
							}
						}

						returnedKeys := make(map[int64]bool)
						for _, key := range results {
							returnedKeys[key] = true
						}

						// Compute Recall
						hits := 0
						for th := range trueHeavyHitters {
							if returnedKeys[th] {
								hits++
							}
						}
						recall := 0.0
						if len(trueHeavyHitters) > 0 {
							recall = float64(hits) / float64(len(trueHeavyHitters))
						}

						// Count Actual Errors
						actualErrors := 0
						for _, key := range results {
							freq := trueFreqs[key] // defaults to 0 if key not in trueFreqs
							if float64(freq) < thresholdError {
								actualErrors++
								t.Errorf("Returned key %d has frequency %d, which is strictly below actual error threshold %f", key, freq, thresholdError)
							}
						}

						// Assertions
						if recall < 1.0 {
							t.Errorf("Recall is %f (expected 100%%). Hits: %d, Total True Heavy Hitters: %d", recall, hits, len(trueHeavyHitters))
							t.Logf("True Heavy Hitters expected: %v", trueHeavyHitters)
							t.Logf("Returned heavy hitters: %v", results)
						}

						if actualErrors > 0 {
							t.Errorf("Found %d actual errors (expected 0).", actualErrors)
						}
					})
				}
			}
		}
	}
}

var hhs = make(map[string]*HierarchicalConstant)

func benchmarkHierarchicalConstantUpdate(b *testing.B, sk sketch.Factory, h uhash.Uhash, name string, phi, epsilon, delta, base float64, universe int64, granularity uint8) {
	hh := New().(*HierarchicalConstant)
	_ = hh.Init(sk, h, queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)

	for i := 0; b.Loop(); i++ {
		hh.Update(int64(i%1024), 1)
	}

	hhs[name] = hh
}

func benchmarkHierarchicalConstantQuery(b *testing.B, name string) {
	hh := hhs[name]
	if hh == nil {
		b.Fatal("heavy hitter not initialized")
	}
	for b.Loop() {
		_ = hh.Query()
	}
}

// --- CONSTANT HIERARCHICAL HHH BENCHMARKS ---

// Sweep 1: phi_0p1_eps_0p02_delta_0p1_base_e (unis: 2^20, 2^22, 2^24, 2^26, grans: 1, 2, 3)

// Universe Size 1048576 (2^20)
// Granularity 1
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1", 0.1, 0.02, 0.1, math.E, 1048576, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1", 0.1, 0.02, 0.1, math.E, 1048576, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1", 0.1, 0.02, 0.1, math.E, 1048576, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1", 0.1, 0.02, 0.1, math.E, 1048576, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1", 0.1, 0.02, 0.1, math.E, 1048576, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1", 0.1, 0.02, 0.1, math.E, 1048576, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_1")
}

// Granularity 2
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2", 0.1, 0.02, 0.1, math.E, 1048576, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2", 0.1, 0.02, 0.1, math.E, 1048576, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2", 0.1, 0.02, 0.1, math.E, 1048576, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2", 0.1, 0.02, 0.1, math.E, 1048576, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2", 0.1, 0.02, 0.1, math.E, 1048576, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2", 0.1, 0.02, 0.1, math.E, 1048576, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_2")
}

// Granularity 3
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3", 0.1, 0.02, 0.1, math.E, 1048576, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3", 0.1, 0.02, 0.1, math.E, 1048576, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3", 0.1, 0.02, 0.1, math.E, 1048576, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3", 0.1, 0.02, 0.1, math.E, 1048576, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3", 0.1, 0.02, 0.1, math.E, 1048576, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3", 0.1, 0.02, 0.1, math.E, 1048576, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_1048576_gran_3")
}

// Universe Size 4194304 (2^22)
// Granularity 1
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1", 0.1, 0.02, 0.1, math.E, 4194304, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1", 0.1, 0.02, 0.1, math.E, 4194304, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1", 0.1, 0.02, 0.1, math.E, 4194304, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1", 0.1, 0.02, 0.1, math.E, 4194304, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1", 0.1, 0.02, 0.1, math.E, 4194304, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1", 0.1, 0.02, 0.1, math.E, 4194304, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_1")
}

// Granularity 2
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2", 0.1, 0.02, 0.1, math.E, 4194304, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2", 0.1, 0.02, 0.1, math.E, 4194304, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2", 0.1, 0.02, 0.1, math.E, 4194304, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2", 0.1, 0.02, 0.1, math.E, 4194304, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2", 0.1, 0.02, 0.1, math.E, 4194304, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2", 0.1, 0.02, 0.1, math.E, 4194304, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_2")
}

// Granularity 3
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3", 0.1, 0.02, 0.1, math.E, 4194304, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3", 0.1, 0.02, 0.1, math.E, 4194304, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3", 0.1, 0.02, 0.1, math.E, 4194304, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3", 0.1, 0.02, 0.1, math.E, 4194304, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3", 0.1, 0.02, 0.1, math.E, 4194304, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3", 0.1, 0.02, 0.1, math.E, 4194304, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_4194304_gran_3")
}

// Universe Size 16777216 (2^24)
// Granularity 1
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1", 0.1, 0.02, 0.1, math.E, 16777216, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1", 0.1, 0.02, 0.1, math.E, 16777216, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1", 0.1, 0.02, 0.1, math.E, 16777216, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1", 0.1, 0.02, 0.1, math.E, 16777216, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1", 0.1, 0.02, 0.1, math.E, 16777216, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1", 0.1, 0.02, 0.1, math.E, 16777216, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_1")
}

// Granularity 2
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2", 0.1, 0.02, 0.1, math.E, 16777216, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2", 0.1, 0.02, 0.1, math.E, 16777216, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2", 0.1, 0.02, 0.1, math.E, 16777216, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2", 0.1, 0.02, 0.1, math.E, 16777216, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2", 0.1, 0.02, 0.1, math.E, 16777216, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2", 0.1, 0.02, 0.1, math.E, 16777216, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_2")
}

// Granularity 3
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3", 0.1, 0.02, 0.1, math.E, 16777216, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3", 0.1, 0.02, 0.1, math.E, 16777216, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3", 0.1, 0.02, 0.1, math.E, 16777216, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3", 0.1, 0.02, 0.1, math.E, 16777216, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3", 0.1, 0.02, 0.1, math.E, 16777216, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3", 0.1, 0.02, 0.1, math.E, 16777216, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_16777216_gran_3")
}

// Universe Size 67108864 (2^26)
// Granularity 1
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1", 0.1, 0.02, 0.1, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1", 0.1, 0.02, 0.1, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1", 0.1, 0.02, 0.1, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1", 0.1, 0.02, 0.1, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1", 0.1, 0.02, 0.1, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1", 0.1, 0.02, 0.1, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_1")
}

// Granularity 2
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2", 0.1, 0.02, 0.1, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2", 0.1, 0.02, 0.1, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2", 0.1, 0.02, 0.1, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2", 0.1, 0.02, 0.1, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2", 0.1, 0.02, 0.1, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2", 0.1, 0.02, 0.1, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_2")
}

// Granularity 3
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3", 0.1, 0.02, 0.1, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3", 0.1, 0.02, 0.1, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3", 0.1, 0.02, 0.1, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3", 0.1, 0.02, 0.1, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3", 0.1, 0.02, 0.1, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3", 0.1, 0.02, 0.1, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p1_eps_0p02_delta_0p1_base_e_uni_67108864_gran_3")
}

// Sweep 2: phi_0p05_eps_0p01_delta_0p05_base_e (uni: 2^26, grans: 1, 2, 3)
// Granularity 1
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1", 0.05, 0.01, 0.05, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1", 0.05, 0.01, 0.05, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1", 0.05, 0.01, 0.05, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1", 0.05, 0.01, 0.05, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1", 0.05, 0.01, 0.05, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1", 0.05, 0.01, 0.05, math.E, 67108864, 1)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_1")
}

// Granularity 2
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2", 0.05, 0.01, 0.05, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2", 0.05, 0.01, 0.05, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2", 0.05, 0.01, 0.05, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2", 0.05, 0.01, 0.05, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2", 0.05, 0.01, 0.05, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2", 0.05, 0.01, 0.05, math.E, 67108864, 2)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_2")
}

// Granularity 3
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3", 0.05, 0.01, 0.05, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3", 0.05, 0.01, 0.05, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmin.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3", 0.05, 0.01, 0.05, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmin_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, carterwegman.New2Uni(xorshift.New(42)), "CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3", 0.05, 0.01, 0.05, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "CW2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, multiplyshift.New2Uni(xorshift.New(42)), "MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3", 0.05, 0.01, 0.05, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "MS2Uni_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3")
}
func BenchmarkHierarchicalConstantUpdate_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantUpdate(b, countmedian.New, tabulation.New(xorshift.New(42)), "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3", 0.05, 0.01, 0.05, math.E, 67108864, 3)
}
func BenchmarkHierarchicalConstantQuery_Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3(b *testing.B) {
	benchmarkHierarchicalConstantQuery(b, "Tabulation_sketch_countmedian_phi_0p05_eps_0p01_delta_0p05_base_e_uni_67108864_gran_3")
}
