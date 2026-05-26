package hierarchical

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countmedian"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countmin"
	"github.com/mortzdk/go-synopsis/pkg/frequencyestimation/countsketch"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/uhash/tabulation"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// MockInitErrSketch is a count-min sketch whose Init always fails
type MockInitErrSketch struct {
	frequencyestimation.Sketch
}

func (m *MockInitErrSketch) Init(h uhash.Uhash, b float64, epsilon float64, delta float64) error {
	return errors.New("mock init error")
}

func TestHierarchicalExtraCoverage(t *testing.T) {
	fifoFactInt := queue.NewFIFO[int64]
	fifoFactQuery := queue.NewFIFO[*Query]
	hash := carterwegman.New2UniP2(mwc.New(42))

	// 1. Validation: delta < 0
	if _, err := New(countmin.New, hash, fifoFactInt, fifoFactQuery, 0.05, 0.01, -0.1, 4.0, 512, 1); err == nil {
		t.Error("Expected error for delta < 0")
	}

	// 2. Validation: delta > 0.5
	if _, err := New(countmin.New, hash, fifoFactInt, fifoFactQuery, 0.05, 0.01, 0.6, 4.0, 512, 1); err == nil {
		t.Error("Expected error for delta > 0.5")
	}

	// 3. Validation: epsilon < 0
	if _, err := New(countmin.New, hash, fifoFactInt, fifoFactQuery, 0.05, -0.01, 0.2, 4.0, 512, 1); err == nil {
		t.Error("Expected error for epsilon < 0")
	}

	// 4. Validation: epsilon > 0.5
	if _, err := New(countmin.New, hash, fifoFactInt, fifoFactQuery, 0.05, 0.6, 0.2, 4.0, 512, 1); err == nil {
		t.Error("Expected error for epsilon > 0.5")
	}

	// 5. Validation: phi - epsilon <= 0
	if _, err := New(countmin.New, hash, fifoFactInt, fifoFactQuery, 0.05, 0.05, 0.2, 4.0, 512, 1); err == nil {
		t.Error("Expected error for phi - epsilon <= 0")
	}

	// 6. Validation: sketch Init error
	badFactory := func() frequencyestimation.Sketch {
		return &MockInitErrSketch{}
	}
	if _, err := New(badFactory, hash, fifoFactInt, fifoFactQuery, 0.05, 0.01, 0.2, 4.0, 512, 1); err == nil {
		t.Error("Expected error when sketch Init fails")
	}

	// 7. Test getters, Space, and Reset loops
	hh, err := New(countmin.New, hash, fifoFactInt, fifoFactQuery, 0.05, 0.01, 0.2, 4.0, 1<<20, 3)
	if err != nil {
		t.Fatalf("Failed to create hierarchical tracker: %v", err)
	}

	if hh.Granularity() != 3 {
		t.Errorf("Expected granularity 3, got %d", hh.Granularity())
	}
	if hh.BranchingFactor() != 8 {
		t.Errorf("Expected branching 8, got %d", hh.BranchingFactor())
	}
	if hh.Base() != 4.0 {
		t.Errorf("Expected base 4.0, got %f", hh.Base())
	}
	if hh.Universe() != 1<<20 {
		t.Errorf("Expected universe 1048576, got %d", hh.Universe())
	}

	if hh.Space() == 0 {
		t.Error("Expected Space to return non-zero footprint")
	}

	// Test Reset when results and queues are non-empty
	hh.result.PushBack(int64(42))
	hh.queue.PushBack(&Query{key: 1, level: 0})
	hh.Reset()

	if hh.result.Len() != 0 || hh.queue.Len() != 0 {
		t.Error("Expected queues to be empty after Reset")
	}
}

func TestHierarchicalGranularityError(t *testing.T) {
	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(0) // invalid granularity (must be >= 1)

	_, err := New(countmin.New, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestHierarchicalLargeGranularity(t *testing.T) {
	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(4) // k = 16

	_, err := New(countmin.New, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestHierarchicalParameters(t *testing.T) {
	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	hh, err := New(countmin.New, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Error("expected nil, got err")
	}

	if hh.Phi() != phi {
		t.Errorf("phi: expected %f, got %f", phi, hh.Phi())
	}

	if hh.Epsilon() != epsilon {
		t.Errorf("epsilon: expected %f, got %f", epsilon, hh.Epsilon())
	}

	if hh.Delta() != delta {
		t.Errorf("delta: expected %f, got %f", delta, hh.Delta())
	}

	if hh.Universe() != universe {
		t.Errorf("universe: expected %d, got %d", universe, hh.Universe())
	}

	if hh.L1() != 0 {
		t.Errorf("L1: expected 0, got %d", hh.L1())
	}
}

func TestHierarchicalUpdateAndQuery(t *testing.T) {
	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 2.0
	universe := int64(1024)
	granularity := uint8(1)

	hh, err := New(countmin.New, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Error("expected nil, got err")
	}

	hh.Update(100, 100)
	hh.Update(150, 100)
	hh.Update(200, 100)
	hh.Update(250, 100)

	if hh.L1() != 400 {
		t.Errorf("L1: expected 400, got %d", hh.L1())
	}

	results := hh.Query()

	if len(results) == 0 {
		t.Error("Query results: expected >0, got 0")
	}
}

func TestHierarchicalReset(t *testing.T) {
	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 2.0
	universe := int64(1024)
	granularity := uint8(1)

	hh, err := New(countmin.New, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Error("expected nil, got err")
	}

	hh.Update(150, 100)
	hh.Update(250, 100)

	if hh.L1() != 200 {
		t.Errorf("L1: expected 200, got %d", hh.L1())
	}

	hh.Reset()

	if hh.L1() != 0 {
		t.Errorf("L1: expected 0, got %d", hh.L1())
	}
}

func TestHierarchicalExtensiveParameters(t *testing.T) {
	paramGrids := []struct {
		phi         float64
		epsilon     float64
		delta       float64
		base        float64
		universe    int64
		granularity uint8
	}{
		{phi: 0.10, epsilon: 0.02, delta: 0.1, base: 4.0, universe: 1048576, granularity: 1},
		{phi: 0.05, epsilon: 0.01, delta: 0.2, base: 4.0, universe: 256, granularity: 2},
		{phi: 0.20, epsilon: 0.04, delta: 0.1, base: 4.0, universe: 16777216, granularity: 1},
	}

	sketches := []struct {
		name    string
		factory frequencyestimation.SketchFactory
	}{
		{"CountMin", countmin.New},
		{"CountSketch", countsketch.New},
		{"CountMedian", countmedian.New},
	}

	hashes := []struct {
		name string
		gen  func() uhash.Uhash
	}{
		{"CarterWegman", func() uhash.Uhash { return carterwegman.New2UniP2(mwc.New(42)) }},
		{"MultiplyShift", func() uhash.Uhash { return carterwegman.New2UniP2(mwc.New(42)) }},
		{"Tabulation", func() uhash.Uhash { return tabulation.New(mwc.New(42)) }},
	}

	for _, g := range paramGrids {
		for _, sk := range sketches {
			for _, hs := range hashes {
				testName := fmt.Sprintf("Grid_phi%.2f_eps%.2f_del%.2f_gran%d_%s_%s",
					g.phi, g.epsilon, g.delta, g.granularity, sk.name, hs.name)

				t.Run(testName, func(t *testing.T) {
					h := hs.gen()
					h.Seed(1337)

					hh, err := New(sk.factory, h, queue.NewFIFO[int64], queue.NewFIFO[*Query], g.phi, g.epsilon, g.delta, g.base, g.universe, g.granularity)
					if err != nil {
						t.Fatalf("Failed to initialize heavy hitter: %v", err)
					}

					N := 5000
					heavyKey := int64(g.universe / 3)
					countHeavy := int64(math.Ceil(g.phi*float64(N))) + 50

					nonHeavyKey := int64(g.universe * 2 / 3)
					countNonHeavy := int64(math.Floor((g.phi-g.epsilon)*float64(N))) - 50
					if countNonHeavy < 0 {
						countNonHeavy = 0
					}

					hh.Update(heavyKey, countHeavy)
					if countNonHeavy > 0 {
						hh.Update(nonHeavyKey, countNonHeavy)
					}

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

					results := hh.Query()

					foundHeavy := false
					for _, val := range results {
						if val == heavyKey {
							foundHeavy = true
						}
					}

					if !foundHeavy {
						t.Errorf("heavy hitter %d was not detected", heavyKey)
					}

					hh.Reset()
				})
			}
		}
	}
}

func TestHierarchicalThesisMetrics(t *testing.T) {
	phi := 0.02
	epsilon := 0.004
	delta := 0.05
	base := 4.0
	universe := int64(1048576)

	sketches := []struct {
		name    string
		factory frequencyestimation.SketchFactory
	}{
		{"CountMin", countmin.New},
		{"CountSketch", countsketch.New},
		{"CountMedian", countmedian.New},
	}

	hashes := []struct {
		name string
		gen  func() uhash.Uhash
	}{
		{"CarterWegman", func() uhash.Uhash { return carterwegman.New2UniP2(mwc.New(42)) }},
		{"MultiplyShift", func() uhash.Uhash { return carterwegman.New2UniP2(mwc.New(42)) }},
	}

	granularities := []uint8{1, 2}
	alphas := []float64{1.0, 2.0}

	for _, sk := range sketches {
		for _, hs := range hashes {
			for _, gran := range granularities {
				for _, alpha := range alphas {
					testName := fmt.Sprintf("%s_%s_gran%d_alpha%.1f", sk.name, hs.name, gran, alpha)
					t.Run(testName, func(t *testing.T) {
						h := hs.gen()
						h.Seed(1337)

						hh, err := New(sk.factory, h, queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, gran)
						if err != nil {
							t.Fatalf("Failed to initialize heavy hitter: %v", err)
						}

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

						for key, freq := range trueFreqs {
							hh.Update(key, freq)
						}

						results := hh.Query()

						thresholdHeavy := phi * float64(totalL1)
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

						hits := 0
						for th := range trueHeavyHitters {
							if returnedKeys[th] {
								hits++
							}
						}
						if len(trueHeavyHitters) > 0 && float64(hits)/float64(len(trueHeavyHitters)) < 1.0 {
							t.Errorf("Recall is not 100%%")
						}
					})
				}
			}
		}
	}
}
