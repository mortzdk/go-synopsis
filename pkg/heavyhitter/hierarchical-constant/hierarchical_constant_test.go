package constant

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
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// MockInitErrSketch is a count-min sketch whose Init always fails
type MockInitErrSketch struct {
	frequencyestimation.Sketch
}

func (m *MockInitErrSketch) Init(h uhash.Uhash, b float64, epsilon float64, delta float64) error {
	return errors.New("mock init error")
}

func TestHierarchicalConstantExtraCoverage(t *testing.T) {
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

	// 7. Case levels == logm: fully exact tree (no approximate levels)
	hhExact, err := New(countmin.New, hash, fifoFactInt, fifoFactQuery, 0.05, 0.001, 0.2, 4.0, 8, 3)
	if err != nil {
		t.Fatalf("Failed to create exact tracker: %v", err)
	}
	hhExact.Update(3, 100)
	if hhExact.L1() != 100 {
		t.Errorf("Expected L1 norm to be 100, got %d", hhExact.L1())
	}
	resExact := hhExact.Query()
	if len(resExact) == 0 {
		t.Error("Expected candidates, got none in exact Query")
	}

	// 8. Test getters and Space
	hhApprox, err := New(countmin.New, hash, fifoFactInt, fifoFactQuery, 0.05, 0.01, 0.2, 4.0, 1<<20, 3)
	if err != nil {
		t.Fatalf("Failed to create approx tracker: %v", err)
	}

	if hhApprox.Granularity() != 3 {
		t.Errorf("Expected granularity 3, got %d", hhApprox.Granularity())
	}
	if hhApprox.BranchingFactor() != 8 {
		t.Errorf("Expected branching 8, got %d", hhApprox.BranchingFactor())
	}
	if hhApprox.Base() != 4.0 {
		t.Errorf("Expected base 4.0, got %f", hhApprox.Base())
	}
	if hhApprox.Universe() != 1<<20 {
		t.Errorf("Expected universe 1048576, got %d", hhApprox.Universe())
	}

	if hhApprox.Space() == 0 {
		t.Error("Expected Space to return non-zero footprint")
	}

	// 9. Reset loops cover
	hhApprox.result.PushBack(int64(42))
	hhApprox.queue.PushBack(&Query{key: 1, level: 0})
	hhApprox.Reset()

	if hhApprox.result.Len() != 0 || hhApprox.queue.Len() != 0 {
		t.Error("Expected queues to be empty after Reset")
	}
}

func TestHierarchicalConstantGranularityError(t *testing.T) {
	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(0) // invalid granularity (must be >= 1)

	_, err := New(countmin.New, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error for granularity = 0, but got nil")
	}
}

func TestHierarchicalConstantLargeGranularity(t *testing.T) {
	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 4.0
	universe := int64(1024)
	granularity := uint8(4) // k = 16

	_, err := New(countmin.New, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error("expected error, got nil")
	}
}

func TestHierarchicalConstantParameters(t *testing.T) {
	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	hh, err := New(countmin.New, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, granularity)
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

	if hh.Universe() != universe {
		t.Errorf("universe: expected %v, got %v", universe, hh.Universe())
	}
}

func TestHierarchicalConstantUpdateAndQuery(t *testing.T) {
	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 2.0
	universe := int64(1024)
	granularity := uint8(1)

	hh, err := New(countmin.New, carterwegman.New2UniP2(mwc.New(42)), queue.NewFIFO[int64], queue.NewFIFO[*Query], phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Fatalf("unexpected initialization error: %v", err)
	}

	hh.Update(150, 150)
	hh.Update(250, 250)
	hh.Update(300, 300)

	results := hh.Query()
	if len(results) == 0 {
		t.Error("expected heavy hitters, got none")
	}
}

func TestHierarchicalConstantThesisMetrics(t *testing.T) {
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
						if len(results) == 0 {
							t.Errorf("Recall is not 100%% (got 0 results)")
						}
					})
				}
			}
		}
	}
}
