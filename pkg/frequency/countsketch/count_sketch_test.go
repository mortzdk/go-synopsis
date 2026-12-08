//
// count_min_sketch_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package countsketch

import (
	"math"
	"sort"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

const RUNS int64 = 1000

func testCountSketchReset(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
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

func testCountSketchVerySimple(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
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

func testCountSketchPoint(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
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

func testCountSketchRangeSum(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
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

func testCountSketchPrecision(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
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

func testCountSketchError(t *testing.T, h uhash.Uhash, k float64, epsilon float64, delta float64, name string) {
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

func TestCountSketchDepth(t *testing.T) {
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

	if cms.Depth() != 13 {
		t.Error(
			"for",
			"d",
			"expected",
			13,
			"got",
			cms.Depth(),
		)
		return
	}
}

func TestCountSketchWidth(t *testing.T) {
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

func TestCountSketchEpsilonAndDelta(t *testing.T) {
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

	if cms.Delta() != 0.0820849986238988 {
		t.Error(
			"for",
			"delta",
			"expected",
			0.0820849986238988,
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

func TestCountSketchReset(t *testing.T) {
	testCountSketchReset(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
}

func TestCountSketchVerySimple(t *testing.T) {
	testCountSketchVerySimple(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
}

func TestCountSketchPoint(t *testing.T) {
	testCountSketchPoint(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
}

func TestCountSketchRangeSum(t *testing.T) {
	testCountSketchRangeSum(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
}

func TestCountSketchPrecision(t *testing.T) {
	testCountSketchPrecision(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
}

func TestCountSketchError(t *testing.T) {
	testCountSketchError(t, carterwegman.New2UniP2(xorshift.New(42)), 4, 0.25, 0.2, "CW2UniP2")
}

func TestCountSketchErrors(t *testing.T) {
	cms := New().(*Sketch)
	h := carterwegman.New2UniP2(xorshift.New(0))

	// Init errors
	if err := cms.Init(h, 2.0, 0.1, 0.1); err == nil {
		t.Error("Init: expected error for k <= 2")
	}
	if err := cms.Init(h, 3.0, 0.6, 0.1); err == nil {
		t.Error("Init: expected error for epsilon > 0.5")
	}
	if err := cms.Init(h, 3.0, 0.1, 0.6); err == nil {
		t.Error("Init: expected error for delta > 0.5")
	}

	// InitFixed errors
	if err := cms.InitFixed(h, 3.0, 0, 10); err == nil {
		t.Error("InitFixed: expected error for width <= 0")
	}
	if err := cms.InitFixed(h, 3.0, 10, 0); err == nil {
		t.Error("InitFixed: expected error for depth <= 0")
	}
	if err := cms.InitFixed(h, 2.0, 10, 10); err == nil {
		t.Error("InitFixed: expected error for k <= 2")
	}

	if err := cms.InitFixed(h, 2.0, 2, 1); err == nil {
		t.Error("InitFixed: expected error for delta > 0.5")
	}
	if err := cms.InitFixed(h, 10.0, 4, 10); err == nil {
		t.Error("InitFixed: expected error for epsilon > 0.5")
	}
}

// TestCountSketchDepthMeetsHoeffdingBound verifies, for k across the full
// valid range (including close to the k>2 boundary, where a prior formula was
// found to under-provision depth), that Init()'s chosen depth d actually
// satisfies the Hoeffding condition the delta guarantee depends on:
// Pr[Binomial(d, 1/k) >= d/2] <= exp(-2*d*(0.5-1/k)^2) <= delta, i.e.
// 2*d*(0.5-1/k)^2 >= ln(1/delta). This is a deterministic algebraic check
// (not a statistical simulation): the prior buggy formula (1/6 - 1/(3k))
// fails it for k close to 2, e.g. k=2.1, delta=0.01 picked d=581, for which
// 2*581*(0.5-1/2.1)^2 = 0.66 < ln(1/0.01) = 4.6 - an under-provisioned,
// unsafe depth.
func TestCountSketchDepthMeetsHoeffdingBound(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(0))

	for _, k := range []float64{2.01, 2.1, 2.5, 3, 4, 10, 100} {
		for _, delta := range []float64{0.1, 0.01, 0.001} {
			cms := New().(*Sketch)
			if err := cms.Init(h, k, 0.1, delta); err != nil {
				t.Fatalf("Init(k=%v, delta=%v) failed: %v", k, delta, err)
			}

			d := float64(cms.Depth())
			gap := 0.5 - (1.0 / k)
			lhs := 2 * d * gap * gap
			rhs := math.Log(1.0 / delta)
			if lhs < rhs {
				t.Errorf("k=%v delta=%v: depth %d does not meet the Hoeffding bound (2*d*gap^2=%f < ln(1/delta)=%f)", k, delta, cms.Depth(), lhs, rhs)
			}
		}
	}
}

func TestCountSketchMethods(t *testing.T) {
	cms := New().(*Sketch)
	h := carterwegman.New2UniP2(xorshift.New(0))
	cms.Init(h, 3.0, 0.1, 0.1)

	if cms.Depth() <= 0 {
		t.Error("Depth: expected > 0")
	}
	if cms.Width() <= 0 {
		t.Error("Width: expected > 0")
	}

	if cms.Base() != math.E {
		t.Errorf("Base: expected %f, got %f", math.E, cms.Base())
	}
	if cms.Epsilon() != 0.1 {
		t.Errorf("Epsilon: expected 0.1, got %f", cms.Epsilon())
	}
	if cms.Delta() != 0.1 {
		t.Errorf("Delta: expected 0.1, got %f", cms.Delta())
	}
	if cms.Space() == 0 {
		t.Error("Space: expected > 0")
	}
}

func TestCountSketchInitErrorsAdditional(t *testing.T) {
	cms := New().(*Sketch)
	h := &MockUhash{U: 0.5}

	if err := cms.Init(h, 3.0, 0.1, 0.1); err == nil {
		t.Error("Init: expected error for c < 1")
	}

	h.U = 1.5
	if err := cms.InitFixed(h, 2.0, 10, 10); err == nil {
		t.Error("InitFixed: expected error for k <= 2")
	}

	if err := cms.InitFixed(h, 2.0, 2, 1); err == nil {
		t.Error("InitFixed: expected error for delta > 0.5")
	}
	if err := cms.InitFixed(h, 10.0, 4, 10); err == nil {
		t.Error("InitFixed: expected error for epsilon > 0.5")
	}
}

// TestCountSketchConcurrentPointSafe is a regression test: Point() used to
// reuse an unsynchronized scratch field (median) directly to stage each row's
// signed value before taking the median, so even concurrent *read-only*
// calls (no concurrent Update at all) raced and could corrupt each other's
// median computation. Fixed by pooling that scratch state via sync.Pool,
// which is itself safe for concurrent Get/Put. Run with -race to catch a
// regression.
func TestCountSketchConcurrentPointSafe(t *testing.T) {
	cms := New()
	err := cms.Init(carterwegman.New2UniP2(xorshift.New(42)), 4, 0.1, 0.1)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	for i := int64(0); i < 200; i++ {
		cms.Update(i, i+1)
	}

	const goroutines = 8
	done := make(chan struct{}, goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for i := int64(0); i < 200; i++ {
				_ = cms.Point(i)
			}
		}()
	}

	for g := 0; g < goroutines; g++ {
		<-done
	}
}

type MockUhash struct {
	U float64
}

func (m *MockUhash) Universal() float64       { return m.U }
func (m *MockUhash) SetBins(int64)            {}
func (m *MockUhash) SetM(uint8)               {}
func (m *MockUhash) Gen() []byte              { return make([]byte, 8) }
func (m *MockUhash) SetSource(urand.Source)   {}
func (m *MockUhash) Seed(uint64)              {}
func (m *MockUhash) Hash([]byte, int64) int64 { return 0 }
func (m *MockUhash) Sign([]byte, int64) int8  { return 1 }
func (m *MockUhash) Reset()                   {}
func (m *MockUhash) Space() uint64            { return 0 }
