//
// count-min-sketch.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package countmin

import (
	"fmt"
	"math"
	"sort"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sketch"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

const RUNS int64 = 1000

func testCountMinSketchReset(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		rangesum1 int64
		rangesum2 int64
		rangesum3 int64
		A         = [10][2]int64{
			{1, 3543},
			{2, 7932},
			{3, 8234},
			{4, 48},
			{5, 58},
			{6, 238},
			{7, 732},
			{8, 10038},
			{9, 78923},
			{327, 78},
		}
	)
	cms := New()

	cms.Init(h, b, epsilon, delta)

	for i := 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
	}

	rangesum1 = cms.RangeSum(0, 327)

	cms.Reset()

	rangesum2 = cms.RangeSum(0, 327)

	for i := 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
	}

	rangesum3 = cms.RangeSum(0, 327)

	if rangesum1 == rangesum2 {
		t.Error(
			name,
			"expected rangesums to be different",
			"got both were",
			rangesum2,
		)
	}

	if rangesum2 != 0 {
		t.Error(
			name,
			"expected rangesums to be",
			0,
			"got",
			rangesum2,
		)
	}

	if rangesum1 != rangesum3 {
		t.Error(
			name,
			"expected rangesums to be equal",
			"got",
			rangesum1,
			"and",
			rangesum3,
		)
	}

}

func testCountMinSketchVerySimple(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		d, w     int64
		estimate uint64
		sum      uint64 = 42
	)
	cms := New().(*Sketch)

	cms.Init(h, b, epsilon, delta)

	cms.Update(9, int64(sum))

	for d = 0; d < cms.Depth(); d++ {
		estimate = 0

		for w = 0; w < cms.Width(); w++ {
			estimate += cms.matrix[d*cms.Width()+w]
		}

		if estimate != sum {
			t.Error(
				name,
				"expected sum of each row of sketch to be",
				sum,
				"got",
				estimate,
			)
		}
	}

	estimate = uint64(cms.Point(9))

	if estimate != sum {
		t.Error(
			name,
			"for",
			"point query",
			9,
			"expect to be >=",
			sum,
			"got",
			estimate,
		)
	}
}

func testCountMinSketchPoint(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		d, w     int64
		estimate int64
		sum      int64
		A        = [10][2]int64{
			{1, 3543},
			{2, 7932},
			{3, 8234},
			{4, 48},
			{5, 58},
			{6, 238},
			{7, 732},
			{8, 10038},
			{9, 78923},
			{327, 78},
		}
	)
	cms := New().(*Sketch)

	cms.Init(h, b, epsilon, delta)

	for i := 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
		sum += A[i][1]
	}

	for d = 0; d < cms.Depth(); d++ {
		estimate = 0

		for w = 0; w < cms.Width(); w++ {
			estimate += int64(cms.matrix[d*cms.Width()+w])
		}

		if estimate != sum {
			t.Error(
				name,
				"expected sum of each row of sketch to be",
				sum,
				"got",
				estimate,
			)
		}
	}

	for i := 0; i < 10; i++ {
		estimate = cms.Point(A[i][0])

		if estimate < A[i][1] {
			t.Error(
				name,
				"for",
				"point query",
				i,
				"expect to be >=",
				A[i][1],
				"got",
				estimate,
			)
		}
	}
}

func testCountMinSketchAboveThreshold(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		bo        bool
		threshold int64 = 10000
		A               = [10][2]int64{
			{1, 3543},
			{2, 7932},
			{3, 8234},
			{4, 48},
			{5, 58},
			{6, 238},
			{7, 732},
			{8, 10038},
			{9, 78923},
			{327, 78},
		}
	)
	cms := New().(*Sketch)

	cms.Init(h, b, epsilon, delta)

	for i := 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
	}

	for i := 0; i < 10; i++ {
		bo = cms.AboveThreshold(A[i][0], uint64(threshold))

		if A[i][1] > threshold && !bo {
			t.Error(
				name,
				"for",
				"above threshold query",
				i,
				"expect to be",
				true,
				"got",
				bo,
			)
		}
	}
}

func testCountMinSketchRangeSum(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		i        int64
		left     int64 = 0
		right    int64 = 100
		estimate uint64
		rangesum uint64
		A        = [10][2]int64{
			{1, 3543},
			{2, 7932},
			{3, 8234},
			{4, 48},
			{5, 58},
			{6, 238},
			{7, 732},
			{8, 10038},
			{9, 78923},
			{327, 78},
		}
	)
	cms := New()

	cms.Init(h, b, epsilon, delta)

	for i = 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
		if i >= left && i <= right {
			rangesum += uint64(A[i][1])
		}
	}

	estimate = uint64(cms.RangeSum(left, right))

	if estimate < rangesum {
		t.Error(
			name,
			"for",
			"range sum query",
			"expected to be >=",
			rangesum,
			"got",
			estimate,
		)
	}
}

func testCountMinSketchPrecision(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		diff       float64
		max        int64
		j          int64
		i          int64
		estimate   int64
		L1         int64
		errorCount int64
		universe   int64
		A          = [10][2]int64{
			{1, 3543},
			{2, 7932},
			{3, 8234},
			{4, 48},
			{5, 58},
			{6, 238},
			{7, 732},
			{8, 10038},
			{9, 78923},
			{327, 78},
		}
	)
	cms := New()

	for i := 0; i < len(A); i++ {
		if A[i][0] > max {
			max = A[i][0]
		}
		L1 += A[i][1]
	}

	for j = 0; j < RUNS; j++ {
		errorCount = 0
		universe = j + max + 1000

		h.Seed(uint64(j))

		cms.Init(h, b, epsilon, delta)

		for i = 0; i < int64(len(A)); i++ {
			cms.Update(A[i][0], A[i][1])
		}

		for i = 0; i < universe; i++ {
			estimate = cms.Point(i)

			// Switch to account for values in A
			switch i {
			case 1, 2, 3, 4, 5, 6, 7, 8, 9:
				diff = math.Abs(float64(estimate - A[i-1][1]))
			case 327:
				diff = math.Abs(float64(estimate - A[9][1]))
			default:
				diff = float64(estimate)
			}

			if diff > float64(L1)*epsilon {
				errorCount++
			}
		}

		if float64(errorCount)/float64(universe) > delta {
			t.Error(
				name,
				"for run",
				j,
				"epsilon",
				epsilon,
				"delta",
				delta,
				"expected error below or equal delta",
				"got",
				float64(errorCount)/float64(universe),
			)
		}

		cms.Reset()
	}
}

func testCountMinSketchError(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		diffs    []float64
		diff     float64
		j        int64
		i        int64
		estimate int64
		L1       int64
		universe int64
		max      int64
		A        = [10][2]int64{
			{1, 3543},
			{2, 7932},
			{3, 8234},
			{4, 48},
			{5, 58},
			{6, 238},
			{7, 732},
			{8, 10038},
			{9, 78923},
			{327, 78},
		}
	)
	cms := New()

	for i := 0; i < len(A); i++ {
		if A[i][0] > max {
			max = A[i][0]
		}
		L1 += A[i][1]
	}

	for j = 0; j < RUNS; j++ {
		universe = j + max + 1

		diffs = make([]float64, universe)

		h.Seed(uint64(j + RUNS))

		cms.Init(h, b, epsilon, delta)

		for i = 0; i < int64(len(A)); i++ {
			cms.Update(A[i][0], A[i][1])
		}

		for i = 0; i < universe; i++ {
			estimate = cms.Point(i)

			// Switch to account for values in A
			switch i {
			case 1, 2, 3, 4, 5, 6, 7, 8, 9:
				diff = math.Abs(float64(estimate - A[i-1][1]))
			case 327:
				diff = math.Abs(float64(estimate - A[9][1]))
			default:
				diff = float64(estimate)
			}

			diffs[i] = diff
		}

		sort.Float64s(diffs)

		// Check the value of index delta*universe, this should be less than or
		// equal to L1 in order to uphold the guarantee between delta and
		// epsilon
		if diffs[int64(delta*float64(universe))] > float64(L1)*epsilon {
			t.Error(
				name,
				"for run",
				j,
				"epsilon",
				epsilon,
				"delta",
				delta,
				"expected (1-delta) percent of the values to be less than or equal to",
				float64(L1)*epsilon,
				"got",
				diffs[int64(delta*float64(universe))],
			)
		}

		cms.Reset()
	}
}

var sketches map[string]sketch.Sketch = make(map[string]sketch.Sketch)

func benchmarkCountMinSketchUpdate(b *testing.B, h uhash.Uhash, base float64, epsilon float64, delta float64, name string) {
	cms := New()

	cms.Init(h, base, epsilon, delta)

	b.Run(fmt.Sprintf("space_%d", cms.Space()), func(b *testing.B) {
		for i := 0; b.Loop(); i++ {
			cms.Update(int64(i), int64(i))
		}
	})

	sketches[name] = cms
}

func benchmarkCountMinSketchUpdateFixed(b *testing.B, h uhash.Uhash, base float64, width int64, depth int64, name string) {
	cms := New()

	cms.InitFixed(h, base, width, depth)

	b.Run(fmt.Sprintf("space_%d", cms.Space()), func(b *testing.B) {
		for i := 0; b.Loop(); i++ {
			cms.Update(int64(i), int64(i))
		}
	})

	sketches[name] = cms
}

func benchmarkCountMinSketchQuery(b *testing.B, name string) {
	var val int64
	for i := 0; b.Loop(); i++ {
		val += sketches[name].Point(int64(i))
	}
}

func TestCountMinSketchDepth(t *testing.T) {
	cms := New()

	cms.Init(carterwegman.New1Uni(xorshift.New(42)), 2, 0.25, 0.2)

	if cms.Depth() != 3 {
		t.Error(
			"for",
			"d",
			"expected",
			3,
			"got",
			cms.Depth(),
		)
		return
	}
}

func TestCountMinSketchWidth(t *testing.T) {
	cms := New()

	cms.Init(carterwegman.New1Uni(xorshift.New(42)), 2, 0.25, 0.2)

	if cms.Width() != 8 {
		t.Error(
			"for",
			"w",
			"expected",
			8,
			"got",
			cms.Width(),
		)
		return
	}

	cms.Reset()
	cms.Init(carterwegman.New2Uni(xorshift.New(42)), 2, 0.25, 0.2)

	if cms.Width() != 16 {
		t.Error(
			"for",
			"w",
			"expected",
			16,
			"got",
			cms.Width(),
		)
		return
	}
}

func TestCountMinSketchEpsilonAndDelta(t *testing.T) {
	cms := New().(*Sketch)

	cms.InitFixed(carterwegman.New1Uni(xorshift.New(42)), 2, 8, 3)

	if cms.Epsilon() != 0.25*float64(cms.hash.Universal()) {
		t.Error(
			"for",
			"epsilon",
			"expected",
			0.25*float64(cms.hash.Universal()),
			"got",
			cms.Epsilon(),
		)
		return
	}

	if cms.Delta() != 0.125 {
		t.Error(
			"for",
			"delta",
			"expected",
			0.125,
			"got",
			cms.Delta(),
		)
		return
	}

	if cms.Width() != 8 {
		t.Error(
			"for",
			"width",
			"expected",
			8,
			"got",
			cms.Width(),
		)
		return
	}

	if cms.Depth() != 3 {
		t.Error(
			"for",
			"depth",
			"expected",
			3,
			"got",
			cms.Depth(),
		)
		return
	}
}

func TestCountMinSketchReset(t *testing.T) {
	testCountMinSketchReset(t, carterwegman.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchReset(t, carterwegman.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchReset(t, carterwegman.New1UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchReset(t, carterwegman.New2UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchReset(t, multiplyshift.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchReset(t, multiplyshift.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchVerySimple(t *testing.T) {
	testCountMinSketchVerySimple(t, carterwegman.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchVerySimple(t, carterwegman.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchVerySimple(t, carterwegman.New1UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchVerySimple(t, carterwegman.New2UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchVerySimple(t, multiplyshift.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchVerySimple(t, multiplyshift.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchPoint(t *testing.T) {
	testCountMinSketchPoint(t, carterwegman.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchPoint(t, carterwegman.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchPoint(t, carterwegman.New1UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchPoint(t, carterwegman.New2UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchPoint(t, multiplyshift.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchPoint(t, multiplyshift.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchAboveThreshold(t *testing.T) {
	testCountMinSketchAboveThreshold(t, carterwegman.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchAboveThreshold(t, carterwegman.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchAboveThreshold(t, carterwegman.New1UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchAboveThreshold(t, carterwegman.New2UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchAboveThreshold(t, multiplyshift.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchAboveThreshold(t, multiplyshift.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchRangeSum(t *testing.T) {
	testCountMinSketchRangeSum(t, carterwegman.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchRangeSum(t, carterwegman.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchRangeSum(t, carterwegman.New1UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchRangeSum(t, carterwegman.New2UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchRangeSum(t, multiplyshift.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchRangeSum(t, multiplyshift.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchPrecision(t *testing.T) {
	testCountMinSketchPrecision(t, carterwegman.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchPrecision(t, carterwegman.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchPrecision(t, carterwegman.New1UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchPrecision(t, carterwegman.New2UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchPrecision(t, multiplyshift.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchPrecision(t, multiplyshift.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchError(t *testing.T) {
	testCountMinSketchError(t, carterwegman.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchError(t, carterwegman.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchError(t, carterwegman.New1UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchError(t, carterwegman.New2UniP2(xorshift.New(42)), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchError(t, multiplyshift.New1Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchError(t, multiplyshift.New2Uni(xorshift.New(42)), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchErrors(t *testing.T) {
	cms := New().(*Sketch)
	h := multiplyshift.New1Uni(xorshift.New(0))

	// Init errors
	if err := cms.Init(h, 1.5, 0.1, 0.1); err == nil {
		t.Error("Init: expected error for base < 2")
	}
	if err := cms.Init(h, 2.0, 0.6, 0.1); err == nil {
		t.Error("Init: expected error for epsilon > 0.5")
	}
	if err := cms.Init(h, 2.0, 0.1, 0.6); err == nil {
		t.Error("Init: expected error for delta > 0.5")
	}

	// InitFixed errors
	if err := cms.InitFixed(h, 2.0, 0, 10); err == nil {
		t.Error("InitFixed: expected error for width <= 0")
	}
	if err := cms.InitFixed(h, 2.0, 10, 0); err == nil {
		t.Error("InitFixed: expected error for depth <= 0")
	}

	if err := cms.InitFixed(h, 2.0, 2, 1); err == nil {
		t.Error("InitFixed: expected error for delta > 0.5")
	}
	if err := cms.InitFixed(h, 10.0, 4, 10); err == nil {
		t.Error("InitFixed: expected error for epsilon > 0.5")
	}
	if err := cms.InitFixed(h, 1.5, 10, 10); err == nil {
		t.Error("InitFixed: expected error for base < 2")
	}
}

func TestCountMinSketchMethods(t *testing.T) {
	cms := New().(*Sketch)
	h := multiplyshift.New1Uni(xorshift.New(0))
	cms.Init(h, 2.0, 0.1, 0.1)

	if cms.Depth() <= 0 {
		t.Error("Depth: expected > 0")
	}
	if cms.Width() <= 0 {
		t.Error("Width: expected > 0")
	}
	if cms.Epsilon() != 0.1 {
		t.Errorf("Epsilon: expected 0.1, got %f", cms.Epsilon())
	}
	if cms.Delta() != 0.1 {
		t.Errorf("Delta: expected 0.1, got %f", cms.Delta())
	}
	if cms.Base() != 2.0 {
		t.Errorf("Base: expected 2.0, got %f", cms.Base())
	}
	if cms.Space() == 0 {
		t.Error("Space: expected > 0")
	}

	cms.Update(1, 100)
	if !cms.AboveThreshold(1, 50) {
		t.Error("AboveThreshold: expected true")
	}
	if cms.AboveThreshold(1, 150) {
		t.Error("AboveThreshold: expected false")
	}
}
