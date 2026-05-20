//
// hierarchical_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package hierarchical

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

func TestHierarchicalParametersPhiLessThanEpsilon(t *testing.T) {
	hh := New()

	phi := 0.01
	epsilon := 0.05
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error(
			"expected",
			"error",
			"got",
			err,
		)
	}
}

func TestHierarchicalParametersTooLargeEpsilon(t *testing.T) {
	hh := New()

	phi := 0.7
	epsilon := 0.6
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err == nil {
		t.Error(
			"expected",
			"error",
			"got",
			err,
		)
	}
}

func TestHierarchicalParameters(t *testing.T) {
	hh := New()

	phi := 0.05
	epsilon := 0.01
	delta := 0.2
	base := 4.0
	universe := int64(1 << 9)
	granularity := uint8(1)

	err := hh.Init(countmin.New, carterwegman.New1Uni(), queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)
	if err != nil {
		t.Error(
			"expected",
			nil,
			"got",
			err,
		)
		return
	}

	if hh.Phi() != phi {
		t.Error(
			"for",
			"phi",
			"expected",
			phi,
			"got",
			hh.Phi(),
		)
		return
	}

	if hh.Epsilon() != epsilon {
		t.Error(
			"for",
			"epsilon",
			"expected",
			epsilon,
			"got",
			hh.Epsilon(),
		)
		return
	}

	if hh.Delta() != delta {
		t.Error(
			"for",
			"delta",
			"expected",
			delta,
			"got",
			hh.Delta(),
		)
		return
	}

	if hh.Base() != base {
		t.Error(
			"for",
			"base of logarithm",
			"expected",
			base,
			"got",
			hh.Base(),
		)
		return
	}

	if hh.Universe() != universe {
		t.Error(
			"for",
			"universe",
			"expected",
			universe,
			"got",
			hh.Universe(),
		)
		return
	}

	if hh.Granularity() != granularity {
		t.Error(
			"for",
			"granularity",
			"expected",
			granularity,
			"got",
			hh.Granularity(),
		)
		return
	}

	if hh.BranchingFactor() != uint64(1<<granularity) {
		t.Error(
			"for",
			"branching factor",
			"expected",
			uint64(1<<granularity),
			"got",
			hh.BranchingFactor(),
		)
		return
	}

	if hh.L1() != 0 {
		t.Error(
			"for",
			"The L1 Norm",
			"expected",
			0,
			"got",
			hh.L1(),
		)
		return
	}
}

func TestHierarchicalExtensiveParameters(t *testing.T) {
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

var hhs = make(map[string]*Hierarchical)

func benchmarkHierarchicalUpdate(b *testing.B, h uhash.Uhash, name string) {
	hh := New().(*Hierarchical)
	phi := 0.1
	epsilon := 0.02
	delta := 0.1
	base := 4.0
	universe := int64(1024)
	granularity := uint8(1)

	_ = hh.Init(countmin.New, h, queue.NewFIFO, phi, epsilon, delta, base, universe, granularity)

	for i := 0; b.Loop(); i++ {
		hh.Update(int64(i%1024), 1)
	}

	hhs[name] = hh
}

func benchmarkHierarchicalQuery(b *testing.B, name string) {
	hh := hhs[name]
	if hh == nil {
		b.Fatal("heavy hitter not initialized")
	}
	for b.Loop() {
		_ = hh.Query()
	}
}

func BenchmarkHierarchicalUpdateCW2Uni(b *testing.B) {
	benchmarkHierarchicalUpdate(b, carterwegman.New2Uni(), "CW2Uni")
}

func BenchmarkHierarchicalQueryCW2Uni(b *testing.B) {
	benchmarkHierarchicalQuery(b, "CW2Uni")
}

func BenchmarkHierarchicalUpdateMS2Uni(b *testing.B) {
	benchmarkHierarchicalUpdate(b, multiplyshift.New2Uni(), "MS2Uni")
}

func BenchmarkHierarchicalQueryMS2Uni(b *testing.B) {
	benchmarkHierarchicalQuery(b, "MS2Uni")
}

func BenchmarkHierarchicalUpdateTabulation(b *testing.B) {
	benchmarkHierarchicalUpdate(b, tabulation.New(), "Tabulation")
}

func BenchmarkHierarchicalQueryTabulation(b *testing.B) {
	benchmarkHierarchicalQuery(b, "Tabulation")
}
