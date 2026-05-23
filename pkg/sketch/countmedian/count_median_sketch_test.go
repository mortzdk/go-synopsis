//
// count_min_sketch_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package countmedian

import (
	"fmt"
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
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

const RUNS int64 = 1000

func testCountMedianSketchReset(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
	var (
		rangesum1 int64
		rangesum2 int64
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

	err := cms.Init(h, k, epsilon, delta)
	if err != nil {
		t.Error(
			name,
			"expected",
			nil,
			"got",
			err,
		)
		return
	}

	for i := 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
	}

	rangesum1 = cms.RangeSum(0, 327)

	cms.Reset()

	rangesum2 = cms.RangeSum(0, 327)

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
}

func testCountMedianSketchVerySimple(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
	var (
		d, w     int64
		estimate int64
		sum      int64 = 42
	)
	cms := New()

	err := cms.Init(h, k, epsilon, delta)
	if err != nil {
		t.Error(
			name,
			"expected",
			nil,
			"got",
			err,
		)
		return
	}

	cms.Update(9, int64(sum))

	cmsImpl := cms.(*Sketch)
	for d = 0; d < cmsImpl.Depth(); d++ {
		var rowEstimate int64 = 0

		for w = 0; w < cmsImpl.Width(); w++ {
			rowEstimate += cmsImpl.matrix[d*cmsImpl.Width()+w]
		}

		if math.Abs(float64(rowEstimate)) != float64(sum) {
			t.Error(
				name,
				"expected absolute sum of each row of sketch to be",
				sum,
				"got",
				rowEstimate,
			)
		}
	}

	estimate = cms.Point(9)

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

func testCountMedianSketchPoint(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
	var (
		estimate int64
		sum      int64
		L2       int64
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

	err := cms.Init(h, k, epsilon, delta)
	if err != nil {
		t.Error(
			name,
			"expected",
			nil,
			"got",
			err,
		)
		return
	}

	for i := 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
		sum += A[i][1]
		L2 += A[i][1] * A[i][1]
	}
	L2 = int64(math.Sqrt(float64(L2)))

	for i := 0; i < 10; i++ {
		estimate = cms.Point(A[i][0])

		if estimate+L2 < A[i][1] {
			t.Error(
				name,
				"for",
				"point query",
				i,
				"expect to be >=",
				A[i][1],
				"got",
				estimate+L2,
			)
		}
	}
}

func testCountMedianSketchRangeSum(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
	var (
		i        int64
		left     int64 = 0
		right    int64 = 100
		estimate int64
		rangesum int64
		L2       int64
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

	err := cms.Init(h, k, epsilon, delta)
	if err != nil {
		t.Error(
			name,
			"expected",
			nil,
			"got",
			err,
		)
		return
	}

	for i = 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
		if i >= left && i <= right {
			rangesum += A[i][1]
		}
		L2 += A[i][1] * A[i][1]
	}
	L2 = int64(math.Sqrt(float64(L2)))

	estimate = cms.RangeSum(left, right)

	if estimate+((right-left)*L2) < rangesum {
		t.Error(
			name,
			"for",
			"range sum query",
			"expected to be >=",
			rangesum,
			"got",
			estimate+((right-left)*L2),
		)
	}
}

func testCountMedianSketchPrecision(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
	var (
		diff        float64
		max         int64
		j           int64
		i           int64
		estimate    int64
		L1          int64
		L2          int64
		errorCount1 int64
		errorCount2 int64
		universe    int64
		A           = [10][2]int64{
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
		L2 += A[i][1] * A[i][1]
	}
	L2 = int64(math.Sqrt(float64(L2)))

	for j = 0; j < RUNS; j++ {
		errorCount1 = 0
		errorCount2 = 0
		universe = j + max + 1

		h.Seed(uint64(j))

		err := cms.Init(h, k, epsilon, delta)
		if err != nil {
			t.Error(
				name,
				"expected",
				nil,
				"got",
				err,
			)
			return
		}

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

			if diff > float64(L1)*math.Sqrt(epsilon) {
				errorCount1++
			}

			if diff > float64(L2)*epsilon {
				errorCount2++
			}
		}

		if float64(errorCount1)/float64(universe) > delta {
			t.Error(
				name,
				"for run",
				j,
				"epsilon",
				math.Sqrt(epsilon),
				"delta",
				delta,
				"expected L1 error below or equal delta",
				"got",
				float64(errorCount1)/float64(universe),
			)
		}

		if float64(errorCount2)/float64(universe) > delta {
			t.Error(
				name,
				"for run",
				j,
				"epsilon",
				epsilon,
				"delta",
				delta,
				"expected L2 error below or equal delta",
				"got",
				float64(errorCount2)/float64(universe),
			)
		}

		cms.Reset()
	}
}

func testCountMedianSketchError(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
	var (
		diffs    []float64
		diff     float64
		j        int64
		i        int64
		estimate int64
		L1       int64
		L2       int64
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
		L2 += A[i][1] * A[i][1]
	}
	L2 = int64(math.Sqrt(float64(L2)))

	for j = 0; j < RUNS; j++ {
		universe = j + max + 1

		diffs = make([]float64, universe)

		h.Seed(uint64(j + RUNS))

		err := cms.Init(h, k, epsilon, delta)
		if err != nil {
			t.Error(
				name,
				"expected",
				nil,
				"got",
				err,
			)
			return
		}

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
		if diffs[int64(delta*float64(universe))] > float64(L1)*math.Sqrt(epsilon) {
			t.Error(
				name,
				"for run",
				j,
				"epsilon",
				epsilon,
				"delta",
				delta,
				"expected (1-delta) percent of the values to be less than or equal to",
				float64(L1)*math.Sqrt(epsilon),
				"got",
				diffs[int64(delta*float64(universe))],
			)
		}

		if diffs[int64(delta*float64(universe))] > float64(L2)*epsilon {
			t.Error(
				name,
				"for run",
				j,
				"epsilon",
				epsilon,
				"delta",
				delta,
				"expected (1-delta) percent of the values to be less than or equal to",
				float64(L2)*epsilon,
				"got",
				diffs[int64(delta*float64(universe))],
			)
		}

		cms.Reset()
	}
}

var sketches map[string]sketch.Sketch = make(map[string]sketch.Sketch)

func benchmarkCountMedianSketchUpdate(b *testing.B, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
	cms := New()

	err := cms.Init(h, k, epsilon, delta)
	if err != nil {
		return
	}

	b.Run(fmt.Sprintf("space_%d", cms.Space()), func(b *testing.B) {
		for i := 0; b.Loop(); i++ {
			cms.Update(int64(i), int64(i))
		}
	})

	sketches[name] = cms
}

func benchmarkCountMedianSketchUpdateFixed(b *testing.B, h uhash.Uhash, k float64, width int64, depth int64, name string) {
	cms := New()

	err := cms.InitFixed(h, k, width, depth)
	if err != nil {
		return
	}

	b.Run(fmt.Sprintf("space_%d", cms.Space()), func(b *testing.B) {
		for i := 0; b.Loop(); i++ {
			cms.Update(int64(i), int64(i))
		}
	})

	sketches[name] = cms
}

func benchmarkCountMedianSketchQuery(b *testing.B, name string) {
	var val int64
	for i := 0; i < b.N; i++ {
		val += sketches[name].Point(int64(i))
	}
}

func TestCountMedianSketchDepth(t *testing.T) {
	cms := New()

	err := cms.Init(carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2)
	if err != nil {
		t.Error(
			"expected",
			nil,
			"got",
			err,
		)
		return
	}

	if cms.Depth() != 20 {
		t.Error(
			"for",
			"d",
			"expected",
			20,
			"got",
			cms.Depth(),
		)
		return
	}
}

func TestCountMedianSketchWidth(t *testing.T) {
	cms := New()

	err := cms.Init(carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2)
	if err != nil {
		t.Error(
			"expected",
			nil,
			"got",
			err,
		)
		return
	}

	if cms.Width() != 64 {
		t.Error(
			"for",
			"w",
			"expected",
			64,
			"got",
			cms.Width(),
		)
		return
	}
}

func TestCountMedianSketchEpsilonAndDelta(t *testing.T) {
	cms := New()

	err := cms.InitFixed(carterwegman.New1Uni(xorshift.New(42)), 4, 64, 20)
	if err != nil {
		t.Error(
			"expected",
			nil,
			"got",
			err,
		)
		return
	}

	if cms.Epsilon() != 0.25 {
		t.Error(
			"for",
			"epsilon",
			"expected",
			0.25,
			"got",
			cms.Epsilon(),
		)
		return
	}

	//0.18887560283756186
	if cms.Delta() != 0.18887560283756186 {
		t.Error(
			"for",
			"delta",
			"expected",
			0.18887560283756183,
			"got",
			cms.Delta(),
		)
		return
	}

	if cms.Width() != 64 {
		t.Error(
			"for",
			"width",
			"expected",
			64,
			"got",
			cms.Width(),
		)
		return
	}

	if cms.Depth() != 20 {
		t.Error(
			"for",
			"depth",
			"expected",
			20,
			"got",
			cms.Depth(),
		)
		return
	}
}

func TestCountMedianSketchReset(t *testing.T) {
	testCountMedianSketchReset(t, carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW1Uni")
	testCountMedianSketchReset(t, carterwegman.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW2Uni")
	testCountMedianSketchReset(t, carterwegman.New1UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW1UniP2")
	testCountMedianSketchReset(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
	testCountMedianSketchReset(t, multiplyshift.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS1Uni")
	testCountMedianSketchReset(t, multiplyshift.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS2Uni")
	testCountMedianSketchReset(t, pmplus.New(xorshift.New(42)), 4, 0.25, 0.2, "PMPlus")
	testCountMedianSketchReset(t, poly1305.New(xorshift.New(42)), 4, 0.25, 0.2, "Poly1305")
	testCountMedianSketchReset(t, tabulation.New(xorshift.New(42)), 4, 0.25, 0.2, "Tabulation")
	testCountMedianSketchReset(t, clhash.New(xorshift.New(42)), 4, 0.25, 0.2, "CLHASH")
	testCountMedianSketchReset(t, zobrist.New(xorshift.New(42)), 4, 0.25, 0.2, "Zobrist")
}

func TestCountMedianSketchVerySimple(t *testing.T) {
	testCountMedianSketchVerySimple(t, carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW1Uni")
	testCountMedianSketchVerySimple(t, carterwegman.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW2Uni")
	testCountMedianSketchVerySimple(t, carterwegman.New1UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW1UniP2")
	testCountMedianSketchVerySimple(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
	testCountMedianSketchVerySimple(t, multiplyshift.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS1Uni")
	testCountMedianSketchVerySimple(t, multiplyshift.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS2Uni")
	testCountMedianSketchVerySimple(t, pmplus.New(xorshift.New(42)), 4, 0.25, 0.2, "PMPlus")
	testCountMedianSketchVerySimple(t, poly1305.New(xorshift.New(42)), 4, 0.25, 0.2, "Poly1305")
	testCountMedianSketchVerySimple(t, tabulation.New(xorshift.New(42)), 4, 0.25, 0.2, "Tabulation")
	testCountMedianSketchVerySimple(t, clhash.New(xorshift.New(42)), 4, 0.25, 0.2, "CLHASH")
	testCountMedianSketchVerySimple(t, zobrist.New(xorshift.New(42)), 4, 0.25, 0.2, "Zobrist")
}

func TestCountMedianSketchPoint(t *testing.T) {
	testCountMedianSketchPoint(t, carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW1Uni")
	testCountMedianSketchPoint(t, carterwegman.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW2Uni")
	testCountMedianSketchPoint(t, carterwegman.New1UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW1UniP2")
	testCountMedianSketchPoint(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
	testCountMedianSketchPoint(t, multiplyshift.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS1Uni")
	testCountMedianSketchPoint(t, multiplyshift.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS2Uni")
	testCountMedianSketchPoint(t, pmplus.New(xorshift.New(42)), 4, 0.25, 0.2, "PMPlus")
	testCountMedianSketchPoint(t, poly1305.New(xorshift.New(42)), 4, 0.25, 0.2, "Poly1305")
	testCountMedianSketchPoint(t, tabulation.New(xorshift.New(42)), 4, 0.25, 0.2, "Tabulation")
	testCountMedianSketchPoint(t, clhash.New(xorshift.New(42)), 4, 0.25, 0.2, "CLHASH")
	testCountMedianSketchPoint(t, zobrist.New(xorshift.New(42)), 4, 0.25, 0.2, "Zobrist")
}

func TestCountMedianSketchRangeSum(t *testing.T) {
	testCountMedianSketchRangeSum(t, carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW1Uni")
	testCountMedianSketchRangeSum(t, carterwegman.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW2Uni")
	testCountMedianSketchRangeSum(t, carterwegman.New1UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW1UniP2")
	testCountMedianSketchRangeSum(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
	testCountMedianSketchRangeSum(t, multiplyshift.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS1Uni")
	testCountMedianSketchRangeSum(t, multiplyshift.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS2Uni")
	testCountMedianSketchRangeSum(t, pmplus.New(xorshift.New(42)), 4, 0.25, 0.2, "PMPlus")
	testCountMedianSketchRangeSum(t, poly1305.New(xorshift.New(42)), 4, 0.25, 0.2, "Poly1305")
	testCountMedianSketchRangeSum(t, tabulation.New(xorshift.New(42)), 4, 0.25, 0.2, "Tabulation")
	testCountMedianSketchRangeSum(t, clhash.New(xorshift.New(42)), 4, 0.25, 0.2, "CLHASH")
	testCountMedianSketchRangeSum(t, zobrist.New(xorshift.New(42)), 4, 0.25, 0.2, "Zobrist")
}

func TestCountMedianSketchPrecision(t *testing.T) {
	testCountMedianSketchPrecision(t, carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW1Uni")
	testCountMedianSketchPrecision(t, carterwegman.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW2Uni")
	testCountMedianSketchPrecision(t, carterwegman.New1UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW1UniP2")
	testCountMedianSketchPrecision(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
	testCountMedianSketchPrecision(t, multiplyshift.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS1Uni")
	testCountMedianSketchPrecision(t, multiplyshift.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS2Uni")
	testCountMedianSketchPrecision(t, pmplus.New(xorshift.New(42)), 4, 0.25, 0.2, "PMPlus")
	testCountMedianSketchPrecision(t, poly1305.New(xorshift.New(42)), 4, 0.25, 0.2, "Poly1305")
	testCountMedianSketchPrecision(t, tabulation.New(xorshift.New(42)), 4, 0.25, 0.2, "Tabulation")
	testCountMedianSketchPrecision(t, clhash.New(xorshift.New(42)), 4, 0.25, 0.2, "CLHASH")
	testCountMedianSketchPrecision(t, zobrist.New(xorshift.New(42)), 4, 0.25, 0.2, "Zobrist")
}

func TestCountMedianSketchError(t *testing.T) {
	testCountMedianSketchError(t, carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW1Uni")
	testCountMedianSketchError(t, carterwegman.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "CW2Uni")
	testCountMedianSketchError(t, carterwegman.New1UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW1UniP2")
	testCountMedianSketchError(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
	testCountMedianSketchError(t, multiplyshift.New1Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS1Uni")
	testCountMedianSketchError(t, multiplyshift.New2Uni(xorshift.New(42)), 4, 0.25, 0.2, "MS2Uni")
	testCountMedianSketchError(t, pmplus.New(xorshift.New(42)), 4, 0.25, 0.2, "PMPlus")
	testCountMedianSketchError(t, poly1305.New(xorshift.New(42)), 4, 0.25, 0.2, "Poly1305")
	testCountMedianSketchError(t, tabulation.New(xorshift.New(42)), 4, 0.25, 0.2, "Tabulation")
	testCountMedianSketchError(t, clhash.New(xorshift.New(42)), 4, 0.25, 0.2, "CLHASH")
	testCountMedianSketchError(t, zobrist.New(xorshift.New(42)), 4, 0.25, 0.2, "Zobrist")
}

func BenchmarkCountMedianSketchUpdate_CW1Uni_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchUpdate(b, carterwegman.New1Uni(xorshift.New(42)), 4, 0.03125, 0.015625000, "CW1Uni_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchUpdate_CW1UniP2_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchUpdate(b, carterwegman.New1UniP2(xorshift.New(42)), 4, 0.03125, 0.015625000, "CW1UniP2_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchUpdate_MS1Uni_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchUpdate(b, multiplyshift.New1Uni(xorshift.New(42)), 4, 0.03125, 0.015625000, "MS1Uni_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchUpdate_MS2Uni_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchUpdate(b, multiplyshift.New2Uni(xorshift.New(42)), 4, 0.03125, 0.015625000, "MS2Uni_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchUpdate_Tabulation_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchUpdate(b, tabulation.New(xorshift.New(42)), 4, 0.03125, 0.015625000, "Tabulation_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchUpdate_CLHASH_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchUpdate(b, clhash.New(xorshift.New(42)), 4, 0.03125, 0.015625000, "CLHASH_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchUpdate_Zobrist_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchUpdate(b, zobrist.New(xorshift.New(42)), 4, 0.03125, 0.015625000, "Zobrist_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchUpdate_PMPlus_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchUpdate(b, pmplus.New(xorshift.New(42)), 4, 0.03125, 0.015625000, "PMPlus_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchUpdate_Poly1305_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchUpdate(b, poly1305.New(xorshift.New(42)), 4, 0.03125, 0.015625000, "Poly1305_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchQuery_CW1Uni_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "CW1Uni_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchQuery_CW1UniP2_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "CW1UniP2_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchQuery_MS1Uni_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "MS1Uni_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchQuery_MS2Uni_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "MS2Uni_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchQuery_Tabulation_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "Tabulation_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchQuery_CLHASH_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "CLHASH_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchQuery_Zobrist_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "Zobrist_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchQuery_PMPlus_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "PMPlus_k_4_eps_0p03125_delta_0p015625")
}

func BenchmarkCountMedianSketchQuery_Poly1305_k_4_eps_0p03125_delta_0p015625(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "Poly1305_k_4_eps_0p03125_delta_0p015625")
}

// Fixed-sized benchmarks

func BenchmarkCountMedianSketchUpdateFixed_CW1Uni_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchUpdateFixed(b, carterwegman.New1Uni(xorshift.New(42)), 4, 1024, 64, "CW1Uni_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchUpdateFixed_CW1UniP2_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchUpdateFixed(b, carterwegman.New1UniP2(xorshift.New(42)), 4, 1024, 64, "CW1UniP2_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchUpdateFixed_MS1Uni_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchUpdateFixed(b, multiplyshift.New1Uni(xorshift.New(42)), 4, 1024, 64, "MS1Uni_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchUpdateFixed_Tabulation_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchUpdateFixed(b, tabulation.New(xorshift.New(42)), 4, 1024, 64, "Tabulation_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchUpdateFixed_CLHASH_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchUpdateFixed(b, clhash.New(xorshift.New(42)), 4, 1024, 64, "CLHASH_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchUpdateFixed_Zobrist_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchUpdateFixed(b, zobrist.New(xorshift.New(42)), 4, 1024, 64, "Zobrist_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchUpdateFixed_PMPlus_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchUpdateFixed(b, pmplus.New(xorshift.New(42)), 4, 1024, 64, "PMPlus_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchUpdateFixed_Poly1305_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchUpdateFixed(b, poly1305.New(xorshift.New(42)), 4, 1024, 64, "Poly1305_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchQueryFixed_CW1Uni_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "CW1Uni_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchQueryFixed_CW1UniP2_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "CW1UniP2_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchQueryFixed_MS1Uni_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "MS1Uni_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchQueryFixed_Tabulation_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "Tabulation_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchQueryFixed_CLHASH_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "CLHASH_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchQueryFixed_Zobrist_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "Zobrist_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchQueryFixed_PMPlus_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "PMPlus_k_4_width_1024_depth_64")
}

func BenchmarkCountMedianSketchQueryFixed_Poly1305_k_4_width_1024_depth_64(b *testing.B) {
	benchmarkCountMedianSketchQuery(b, "Poly1305_k_4_width_1024_depth_64")
}
