//
// count-min-sketch.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package countmin

import (
	"math"
	"sort"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sketch"
	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/uhash/clhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/multiplyshift"
	"github.com/mortzdk/go-synopsis/pkg/uhash/pmplus"
	"github.com/mortzdk/go-synopsis/pkg/uhash/poly1305"
	"github.com/mortzdk/go-synopsis/pkg/uhash/tabulation"
	"github.com/mortzdk/go-synopsis/pkg/uhash/zobrist"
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
		universe = j + max + 1

		h.Seed(j)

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

		h.Seed(j + RUNS)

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

	for i := 0; b.Loop(); i++ {
		cms.Update(int64(i), int64(i))
	}

	sketches[name] = cms
}

func benchmarkCountMinSketchUpdateFixed(b *testing.B, h uhash.Uhash, base float64, width int64, depth int64, name string) {
	cms := New()

	cms.InitFixed(h, base, width, depth)

	for i := 0; b.Loop(); i++ {
		cms.Update(int64(i), int64(i))
	}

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

	cms.Init(carterwegman.New1Uni(), 2, 0.25, 0.2)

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

	cms.Init(carterwegman.New1Uni(), 2, 0.25, 0.2)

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
	cms.Init(carterwegman.New2Uni(), 2, 0.25, 0.2)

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

	cms.InitFixed(carterwegman.New1Uni(), 2, 8, 3)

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
	testCountMinSketchReset(t, carterwegman.New1Uni(), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchReset(t, carterwegman.New2Uni(), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchReset(t, carterwegman.New1UniP2(), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchReset(t, carterwegman.New2UniP2(), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchReset(t, multiplyshift.New1Uni(), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchReset(t, multiplyshift.New2Uni(), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchVerySimple(t *testing.T) {
	testCountMinSketchVerySimple(t, carterwegman.New1Uni(), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchVerySimple(t, carterwegman.New2Uni(), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchVerySimple(t, carterwegman.New1UniP2(), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchVerySimple(t, carterwegman.New2UniP2(), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchVerySimple(t, multiplyshift.New1Uni(), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchVerySimple(t, multiplyshift.New2Uni(), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchPoint(t *testing.T) {
	testCountMinSketchPoint(t, carterwegman.New1Uni(), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchPoint(t, carterwegman.New2Uni(), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchPoint(t, carterwegman.New1UniP2(), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchPoint(t, carterwegman.New2UniP2(), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchPoint(t, multiplyshift.New1Uni(), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchPoint(t, multiplyshift.New2Uni(), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchAboveThreshold(t *testing.T) {
	testCountMinSketchAboveThreshold(t, carterwegman.New1Uni(), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchAboveThreshold(t, carterwegman.New2Uni(), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchAboveThreshold(t, carterwegman.New1UniP2(), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchAboveThreshold(t, carterwegman.New2UniP2(), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchAboveThreshold(t, multiplyshift.New1Uni(), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchAboveThreshold(t, multiplyshift.New2Uni(), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchRangeSum(t *testing.T) {
	testCountMinSketchRangeSum(t, carterwegman.New1Uni(), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchRangeSum(t, carterwegman.New2Uni(), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchRangeSum(t, carterwegman.New1UniP2(), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchRangeSum(t, carterwegman.New2UniP2(), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchRangeSum(t, multiplyshift.New1Uni(), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchRangeSum(t, multiplyshift.New2Uni(), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchPrecision(t *testing.T) {
	testCountMinSketchPrecision(t, carterwegman.New1Uni(), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchPrecision(t, carterwegman.New2Uni(), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchPrecision(t, carterwegman.New1UniP2(), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchPrecision(t, carterwegman.New2UniP2(), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchPrecision(t, multiplyshift.New1Uni(), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchPrecision(t, multiplyshift.New2Uni(), 2, 0.25, 0.2, "MS2Uni")
}

func TestCountMinSketchError(t *testing.T) {
	testCountMinSketchError(t, carterwegman.New1Uni(), 2, 0.25, 0.2, "CW1Uni")
	testCountMinSketchError(t, carterwegman.New2Uni(), 2, 0.25, 0.2, "CW2Uni")
	testCountMinSketchError(t, carterwegman.New1UniP2(), 2, 0.25, 0.2, "CW1UniP2")
	testCountMinSketchError(t, carterwegman.New2UniP2(), 2, 0.25, 0.2, "CW2UniP2")
	testCountMinSketchError(t, multiplyshift.New1Uni(), 2, 0.25, 0.2, "MS1Uni")
	testCountMinSketchError(t, multiplyshift.New2Uni(), 2, 0.25, 0.2, "MS2Uni")
}

func BenchmarkCountMinSketchUpdateCW1Uni(b *testing.B) {
	benchmarkCountMinSketchUpdate(b, carterwegman.New1Uni(), 2, 0.000976562, 0.015625000, "CW1Uni")
}

func BenchmarkCountMinSketchUpdateCW2Uni(b *testing.B) {
	benchmarkCountMinSketchUpdate(b, carterwegman.New2Uni(), 2, 0.000976562, 0.015625000, "CW2Uni")
}

func BenchmarkCountMinSketchUpdateCW1UniP2(b *testing.B) {
	benchmarkCountMinSketchUpdate(b, carterwegman.New1UniP2(), 2, 0.000976562, 0.015625000, "CW1UniP2")
}

func BenchmarkCountMinSketchUpdateCW2UniP2(b *testing.B) {
	benchmarkCountMinSketchUpdate(b, carterwegman.New2UniP2(), 2, 0.000976562, 0.015625000, "CW2UniP2")
}

func BenchmarkCountMinSketchUpdateMS1Uni(b *testing.B) {
	benchmarkCountMinSketchUpdate(b, multiplyshift.New1Uni(), 2, 0.000976562, 0.015625000, "MS1Uni")
}

func BenchmarkCountMinSketchUpdateMS2Uni(b *testing.B) {
	benchmarkCountMinSketchUpdate(b, multiplyshift.New2Uni(), 2, 0.000976562, 0.015625000, "MS2Uni")
}

func BenchmarkCountMinSketchUpdateTabulation(b *testing.B) {
	name := "Tabulation"
	benchmarkCountMinSketchUpdate(b, tabulation.New(), 2, 0.000976562, 0.015625000, name)
}

func BenchmarkCountMinSketchUpdateCLHASH(b *testing.B) {
	name := "CLHASH"
	benchmarkCountMinSketchUpdate(b, clhash.New(), 2, 0.000976562, 0.015625000, name)
}

func BenchmarkCountMinSketchUpdateZobrist(b *testing.B) {
	name := "Zobrist"
	benchmarkCountMinSketchUpdate(b, zobrist.New(), 2, 0.000976562, 0.015625000, name)
}

func BenchmarkCountMinSketchUpdatePMPlus(b *testing.B) {
	name := "PMPlus"
	benchmarkCountMinSketchUpdate(b, pmplus.New(), 2, 0.000976562, 0.015625000, name)
}

func BenchmarkCountMinSketchUpdatePoly1305(b *testing.B) {
	name := "Poly1305"
	benchmarkCountMinSketchUpdate(b, poly1305.New(), 2, 0.000976562, 0.015625000, name)
}

func BenchmarkCountMinSketchQueryCW1Uni(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "CW1Uni")
}

func BenchmarkCountMinSketchQueryCW2Uni(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "CW2Uni")
}

func BenchmarkCountMinSketchQueryCW1UniP2(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "CW1UniP2")
}

func BenchmarkCountMinSketchQueryCW2UniP2(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "CW2UniP2")
}

func BenchmarkCountMinSketchQueryMS1Uni(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "MS1Uni")
}

func BenchmarkCountMinSketchQueryMS2Uni(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "MS2Uni")
}

func BenchmarkCountMinSketchQueryTabulation(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "Tabulation")
}

func BenchmarkCountMinSketchQueryCLHASH(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "CLHASH")
}

func BenchmarkCountMinSketchQueryZobrist(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "Zobrist")
}

func BenchmarkCountMinSketchQueryPMPlus(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "PMPlus")
}

func BenchmarkCountMinSketchQueryPoly1305(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "Poly1305")
}

// Fixed-sized benchmarks

func BenchmarkCountMinSketchUpdateCW1UniFixed(b *testing.B) {
	name := "CW1Uni"
	benchmarkCountMinSketchUpdateFixed(b, carterwegman.New1Uni(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdateCW2UniFixed(b *testing.B) {
	name := "CW2Uni"
	benchmarkCountMinSketchUpdateFixed(b, carterwegman.New2Uni(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdateCW1UniP2Fixed(b *testing.B) {
	name := "CW1UniP2"
	benchmarkCountMinSketchUpdateFixed(b, carterwegman.New1UniP2(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdateCW2UniP2Fixed(b *testing.B) {
	name := "CW2UniP2"
	benchmarkCountMinSketchUpdateFixed(b, carterwegman.New2UniP2(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdateMS1UniFixed(b *testing.B) {
	name := "MS1Uni"
	benchmarkCountMinSketchUpdateFixed(b, multiplyshift.New1Uni(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdateMS2UniFixed(b *testing.B) {
	name := "MS2Uni"
	benchmarkCountMinSketchUpdateFixed(b, multiplyshift.New2Uni(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdateTabulationFixed(b *testing.B) {
	name := "Tabulation"
	benchmarkCountMinSketchUpdateFixed(b, tabulation.New(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdateCLHASHFixed(b *testing.B) {
	name := "CLHASH"
	benchmarkCountMinSketchUpdateFixed(b, clhash.New(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdateZobristFixed(b *testing.B) {
	name := "Zobrist"
	benchmarkCountMinSketchUpdateFixed(b, zobrist.New(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdatePMPlusFixed(b *testing.B) {
	name := "PMPlus"
	benchmarkCountMinSketchUpdateFixed(b, pmplus.New(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchUpdatePoly1305Fixed(b *testing.B) {
	name := "Poly1305"
	benchmarkCountMinSketchUpdateFixed(b, poly1305.New(), 2, 1024, 64, name)
}

func BenchmarkCountMinSketchQueryCW1UniFixed(b *testing.B) {
	name := "CW1Uni"
	benchmarkCountMinSketchQuery(b, name)
}

func BenchmarkCountMinSketchQueryCW2UniFixed(b *testing.B) {
	name := "CW2Uni"
	benchmarkCountMinSketchQuery(b, name)
}

func BenchmarkCountMinSketchQueryCW1UniP2Fixed(b *testing.B) {
	name := "CW1UniP2"
	benchmarkCountMinSketchQuery(b, name)
}

func BenchmarkCountMinSketchQueryCW2UniP2Fixed(b *testing.B) {
	name := "CW2UniP2"
	benchmarkCountMinSketchQuery(b, name)
}

func BenchmarkCountMinSketchQueryMS1UniFixed(b *testing.B) {
	name := "MS1Uni"
	benchmarkCountMinSketchQuery(b, name)
}

func BenchmarkCountMinSketchQueryMS2UniFixed(b *testing.B) {
	name := "MS2Uni"
	benchmarkCountMinSketchQuery(b, name)
}

func BenchmarkCountMinSketchQueryTabulationFixed(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "Tabulation")
}

func BenchmarkCountMinSketchQueryCLHASHFixed(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "CLHASH")
}

func BenchmarkCountMinSketchQueryZobristFixed(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "Zobrist")
}

func BenchmarkCountMinSketchQueryPMPlusFixed(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "PMPlus")
}

func BenchmarkCountMinSketchQueryPoly1305Fixed(b *testing.B) {
	benchmarkCountMinSketchQuery(b, "Poly1305")
}
