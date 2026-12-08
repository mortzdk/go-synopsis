//
// count_median_sketch_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package countmedian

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

func testCountMedianSketchReset(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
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

	err := cms.Init(h, b, epsilon, delta)
	if err != nil {
		t.Error(name, "expected nil error, got", err)
		return
	}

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
		t.Error(name, "expected rangesums to be different, got both were", rangesum2)
	}

	if rangesum2 != 0 {
		t.Error(name, "expected rangesums to be 0, got", rangesum2)
	}

	if rangesum1 != rangesum3 {
		t.Error(name, "expected rangesums to be equal, got", rangesum1, "and", rangesum3)
	}
}

func testCountMedianSketchVerySimple(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		d, w     int64
		estimate int64
		sum      int64 = 42
	)
	cms := New().(*Sketch)

	err := cms.Init(h, b, epsilon, delta)
	if err != nil {
		t.Error(name, "expected nil error, got", err)
		return
	}

	cms.Update(9, sum)

	for d = 0; d < cms.Depth(); d++ {
		var rowEstimate uint64 = 0
		for w = 0; w < cms.Width(); w++ {
			rowEstimate += cms.matrix[d*cms.Width()+w]
		}
		if rowEstimate != uint64(sum) {
			t.Error(name, "expected sum of row to be", sum, "got", rowEstimate)
		}
	}

	estimate = cms.Point(9)
	if estimate != sum {
		t.Error(name, "expected point query to be", sum, "got", estimate)
	}
}

func testCountMedianSketchPoint(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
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
	cms := New()

	err := cms.Init(h, b, epsilon, delta)
	if err != nil {
		t.Error(name, "expected nil error, got", err)
		return
	}

	for i := 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
		sum += A[i][1]
	}

	for i := 0; i < 10; i++ {
		estimate = cms.Point(A[i][0])
		if estimate < A[i][1] {
			t.Error(name, "expected point query to be >= true count", A[i][1], "got", estimate)
		}
		if float64(estimate) > float64(A[i][1])+(epsilon*float64(sum)) {
			// Probabilistic bound could fail but highly unlikely with this seed
			t.Log(name, "warning: point query exceeded epsilon bound: got", estimate, "expected <=", float64(A[i][1])+(epsilon*float64(sum)))
		}
	}
}

func testCountMedianSketchRangeSum(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		i        int64
		left     int64 = 0
		right    int64 = 100
		estimate int64
		rangesum int64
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

	err := cms.Init(h, b, epsilon, delta)
	if err != nil {
		t.Error(name, "expected nil error, got", err)
		return
	}

	for i = 0; i < 10; i++ {
		cms.Update(A[i][0], A[i][1])
		if A[i][0] >= left && A[i][0] <= right {
			rangesum += A[i][1]
		}
	}

	estimate = cms.RangeSum(left, right)
	if estimate < rangesum {
		t.Error(name, "expected range sum query to be >= true sum", rangesum, "got", estimate)
	}
}

func testCountMedianSketchPrecision(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		diff       float64
		max        int64
		j          int64
		i          int64
		estimate   int64
		sum        int64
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
		sum += A[i][1]
	}

	for j = 0; j < RUNS; j++ {
		errorCount = 0
		universe = j + max + 1

		h.Seed(uint64(j))

		err := cms.Init(h, b, epsilon, delta)
		if err != nil {
			t.Error(name, "expected nil error, got", err)
			return
		}

		for i = 0; i < int64(len(A)); i++ {
			cms.Update(A[i][0], A[i][1])
		}

		for i = 0; i < universe; i++ {
			estimate = cms.Point(i)

			switch i {
			case 1, 2, 3, 4, 5, 6, 7, 8, 9:
				diff = float64(estimate - A[i-1][1])
			case 327:
				diff = float64(estimate - A[9][1])
			default:
				diff = float64(estimate)
			}

			if diff > (epsilon * float64(sum)) {
				errorCount++
			}
		}

		if float64(errorCount)/float64(universe) > delta {
			t.Error(
				name,
				"for run", j,
				"expected error below or equal delta", delta,
				"got", float64(errorCount)/float64(universe),
			)
		}

		cms.Reset()
	}
}

func testCountMedianSketchError(t *testing.T, h uhash.Uhash, b float64, epsilon float64, delta float64, name string) {
	var (
		diffs    []float64
		diff     float64
		j        int64
		i        int64
		estimate int64
		sum      int64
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
		sum += A[i][1]
	}

	for j = 0; j < RUNS; j++ {
		universe = j + max + 1
		diffs = make([]float64, universe)

		h.Seed(uint64(j + RUNS))

		err := cms.Init(h, b, epsilon, delta)
		if err != nil {
			t.Error(name, "expected nil error, got", err)
			return
		}

		for i = 0; i < int64(len(A)); i++ {
			cms.Update(A[i][0], A[i][1])
		}

		for i = 0; i < universe; i++ {
			estimate = cms.Point(i)

			switch i {
			case 1, 2, 3, 4, 5, 6, 7, 8, 9:
				diff = float64(estimate - A[i-1][1])
			case 327:
				diff = float64(estimate - A[9][1])
			default:
				diff = float64(estimate)
			}

			diffs[i] = diff
		}

		sort.Float64s(diffs)

		if diffs[int64(delta*float64(universe))] > (epsilon * float64(sum)) {
			t.Error(
				name,
				"for run", j,
				"expected (1-delta) percent to be <= epsilon*sum", epsilon*float64(sum),
				"got", diffs[int64(delta*float64(universe))],
			)
		}

		cms.Reset()
	}
}

func TestCountMedianSketchDepth(t *testing.T) {
	cms := New()
	err := cms.Init(carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2)
	if err != nil {
		t.Error("expected nil error, got", err)
		return
	}

	// gap = 0.5-1/4 = 0.25; ceil(ln(5) / (2*0.25^2)) = ceil(12.875) = 13
	if cms.Depth() != 13 {
		t.Error("expected depth 13, got", cms.Depth())
	}
}

func TestCountMedianSketchWidth(t *testing.T) {
	cms := New()
	err := cms.Init(carterwegman.New1Uni(xorshift.New(42)), 4, 0.25, 0.2)
	if err != nil {
		t.Error("expected nil error, got", err)
		return
	}

	// ceil(4 * 1 / 0.25) = 16
	if cms.Width() != 16 {
		t.Error("expected width 16, got", cms.Width())
	}
}

func TestCountMedianSketchEpsilonAndDelta(t *testing.T) {
	cms := New()
	err := cms.InitFixed(carterwegman.New1Uni(xorshift.New(42)), 4, 16, 13)
	if err != nil {
		t.Error("expected nil error, got", err)
		return
	}

	if cms.Epsilon() != 0.25 {
		t.Error("expected epsilon 0.25, got", cms.Epsilon())
	}

	// gap = 0.25; exp(-2*13*0.25^2) = exp(-1.625) = 0.19691167520419406
	const wantDelta = 0.19691167520419406
	if math.Abs(cms.Delta()-wantDelta) > 1e-9 {
		t.Error("expected delta", wantDelta, "got", cms.Delta())
	}
}

func TestCountMedianSketchReset(t *testing.T) {
	testCountMedianSketchReset(t, carterwegman.New2UniP2(xorshift.New(42)), 3, 0.25, 0.2, "CW2UniP2")
}

func TestCountMedianSketchVerySimple(t *testing.T) {
	testCountMedianSketchVerySimple(t, carterwegman.New2UniP2(xorshift.New(42)), 3, 0.25, 0.2, "CW2UniP2")
}

func TestCountMedianSketchPoint(t *testing.T) {
	testCountMedianSketchPoint(t, carterwegman.New2UniP2(xorshift.New(42)), 3, 0.25, 0.2, "CW2UniP2")
}

func TestCountMedianSketchRangeSum(t *testing.T) {
	testCountMedianSketchRangeSum(t, carterwegman.New2UniP2(xorshift.New(42)), 3, 0.25, 0.2, "CW2UniP2")
}

func TestCountMedianSketchPrecision(t *testing.T) {
	testCountMedianSketchPrecision(t, carterwegman.New2UniP2(xorshift.New(42)), 3, 0.25, 0.2, "CW2UniP2")
}

func TestCountMedianSketchError(t *testing.T) {
	testCountMedianSketchError(t, carterwegman.New2UniP2(xorshift.New(42)), 3, 0.25, 0.2, "CW2UniP2")
}

func TestCountMedianSketchErrors(t *testing.T) {
	cms := New().(*Sketch)
	h := carterwegman.New2UniP2(xorshift.New(0))

	// Init errors
	if err := cms.Init(h, 1.9, 0.1, 0.1); err == nil {
		t.Error("expected error for base <= 2")
	}
	// Exactly 2 is also invalid: the Hoeffding majority-vote depth formula
	// requires 1/base < 0.5 strictly.
	if err := cms.Init(h, 2.0, 0.1, 0.1); err == nil {
		t.Error("expected error for base == 2")
	}
	if err := cms.Init(h, 3.0, 0.6, 0.1); err == nil {
		t.Error("expected error for epsilon > 0.5")
	}
	if err := cms.Init(h, 3.0, 0.1, 0.6); err == nil {
		t.Error("expected error for delta > 0.5")
	}

	// InitFixed errors
	if err := cms.InitFixed(h, 3.0, 0, 10); err == nil {
		t.Error("expected error for width <= 0")
	}
	if err := cms.InitFixed(h, 3.0, 10, 0); err == nil {
		t.Error("expected error for depth <= 0")
	}
	if err := cms.InitFixed(h, 1.9, 10, 10); err == nil {
		t.Error("expected error for base <= 2")
	}
	if err := cms.InitFixed(h, 2.0, 10, 10); err == nil {
		t.Error("expected error for base == 2")
	}
	if err := cms.InitFixed(h, 3.0, 10, 10); err == nil {
		t.Error("expected error for delta > 0.5")
	}
	if err := cms.InitFixed(h, 10.0, 4, 10); err == nil {
		t.Error("expected error for epsilon > 0.5")
	}
}

func TestCountMedianSketchMethods(t *testing.T) {
	cms := New().(*Sketch)
	h := carterwegman.New2UniP2(xorshift.New(0))
	cms.Init(h, 3.0, 0.1, 0.1)

	if cms.Depth() <= 0 {
		t.Error("expected depth > 0")
	}
	if cms.Width() <= 0 {
		t.Error("expected width > 0")
	}
	if cms.Base() != 3.0 {
		t.Errorf("expected base 3.0, got %f", cms.Base())
	}
	if cms.Epsilon() != 0.1 {
		t.Errorf("expected epsilon 0.1, got %f", cms.Epsilon())
	}
	if cms.Delta() != 0.1 {
		t.Errorf("expected delta 0.1, got %f", cms.Delta())
	}
	if cms.Space() == 0 {
		t.Error("expected space > 0")
	}
}

func TestCountMedianSketchInitErrorsAdditional(t *testing.T) {
	cms := New().(*Sketch)
	h := &MockUhash{U: 0.5}

	if err := cms.Init(h, 2.0, 0.1, 0.1); err == nil {
		t.Error("expected error for c < 1")
	}
}

// TestCountMedianSketchDepthMeetsHoeffdingBound guards against reintroducing
// the fixed bug: Point takes the MEDIAN of the rows, so a depth formula sized
// for a MIN estimator (Count-Min's AND-of-all-rows d=ceil(log_b(1/delta)))
// silently under-provisions depth for the majority-vote failure event. This
// checks the chosen depth algebraically satisfies the Hoeffding bound that
// actually governs a median combiner: 2*d*gap^2 >= ln(1/delta), where
// gap = 0.5 - 1/base.
func TestCountMedianSketchDepthMeetsHoeffdingBound(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(0))

	for _, b := range []float64{2.01, 2.1, 2.5, 3, 4, 10, 100} {
		for _, delta := range []float64{0.1, 0.01, 0.001} {
			cms := New().(*Sketch)
			if err := cms.Init(h, b, 0.1, delta); err != nil {
				t.Fatalf("Init(b=%v, delta=%v) failed: %v", b, delta, err)
			}

			d := float64(cms.Depth())
			gap := 0.5 - (1.0 / b)
			lhs := 2 * d * gap * gap
			rhs := math.Log(1.0 / delta)
			if lhs < rhs {
				t.Errorf("b=%v delta=%v: depth %d does not meet the Hoeffding bound (2*d*gap^2=%f < ln(1/delta)=%f)", b, delta, cms.Depth(), lhs, rhs)
			}
		}
	}
}

// TestCountMedianSketchConcurrentPointSafe is a regression test: Point() used
// to reuse an unsynchronized scratch field (median) directly to stage each
// row's value before taking the median, so even concurrent *read-only* calls
// (no concurrent Update at all) raced and could corrupt each other's median
// computation. Fixed by pooling that scratch state via sync.Pool, which is
// itself safe for concurrent Get/Put. Run with -race to catch a regression.
func TestCountMedianSketchConcurrentPointSafe(t *testing.T) {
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
