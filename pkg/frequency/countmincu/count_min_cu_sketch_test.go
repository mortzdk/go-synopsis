//
// count_min_cu_sketch_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package countmincu

import (
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

func TestCountMinCUSketchVerySimple(t *testing.T) {
	cms := New()
	h := carterwegman.New2UniP2(xorshift.New(42))
	if err := cms.Init(h, 2, 0.25, 0.2); err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}

	cms.Update(1, 5)
	cms.Update(1, 3)

	if got := cms.Point(1); got < 8 {
		t.Errorf("Point(1) = %d, want >= 8 (true count, Count-Min never underestimates)", got)
	}
}

func TestCountMinCUSketchPoint(t *testing.T) {
	cms := New()
	h := carterwegman.New2UniP2(xorshift.New(42))
	if err := cms.Init(h, 2, 0.1, 0.1); err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}

	for i := int64(0); i < 100; i++ {
		cms.Update(i, i+1)
	}
	for i := int64(0); i < 100; i++ {
		if got := cms.Point(i); got < i+1 {
			t.Errorf("Point(%d) = %d, want >= %d", i, got, i+1)
		}
	}
}

func TestCountMinCUSketchAboveThreshold(t *testing.T) {
	cms := New().(*Sketch)
	h := carterwegman.New2UniP2(xorshift.New(42))
	if err := cms.Init(h, 2, 0.25, 0.2); err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}

	cms.Update(1, 100)
	if !cms.AboveThreshold(1, 50) {
		t.Error("AboveThreshold(1, 50): expected true")
	}
	if cms.AboveThreshold(1, 150) {
		t.Error("AboveThreshold(1, 150): expected false")
	}
}

func TestCountMinCUSketchRangeSum(t *testing.T) {
	cms := New()
	h := carterwegman.New2UniP2(xorshift.New(42))
	if err := cms.Init(h, 2, 0.1, 0.1); err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}

	A := [10][2]int64{
		{1, 3543}, {2, 7932}, {3, 8234}, {4, 48}, {5, 58},
		{6, 238}, {7, 732}, {8, 10038}, {9, 78923}, {327, 78},
	}
	var trueSum int64
	for _, a := range A {
		cms.Update(a[0], a[1])
		trueSum += a[1]
	}

	if got := cms.RangeSum(0, 327); got < trueSum {
		t.Errorf("RangeSum(0, 327) = %d, want >= %d", got, trueSum)
	}
}

func TestCountMinCUSketchReset(t *testing.T) {
	cms := New()
	h := carterwegman.New2UniP2(xorshift.New(42))
	if err := cms.Init(h, 2, 0.25, 0.2); err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}

	cms.Update(1, 1000)
	if cms.Point(1) == 0 {
		t.Fatal("expected a non-zero estimate before Reset")
	}

	cms.Reset()
	if got := cms.Point(1); got != 0 {
		t.Errorf("Point(1) after Reset = %d, want 0", got)
	}
}

func TestCountMinCUSketchNegativeCountIsNoOp(t *testing.T) {
	// Cash-Register model only: Conservative Update has no sound inverse for
	// decrements, so count <= 0 must be a silent no-op, matching the flat
	// Cash-Register trackers (spacesaving, misragries, lossycounting).
	cms := New()
	h := carterwegman.New2UniP2(xorshift.New(42))
	if err := cms.Init(h, 2, 0.1, 0.1); err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}

	cms.Update(1, 50)
	before := cms.Point(1)

	cms.Update(1, 0)
	cms.Update(1, -10)
	cms.Update(1, math.MinInt64)

	if after := cms.Point(1); after != before {
		t.Errorf("Point(1) after non-positive Update calls = %d, want unchanged %d", after, before)
	}
}

func TestCountMinCUSketchErrors(t *testing.T) {
	cms := New().(*Sketch)
	h := carterwegman.New2UniP2(xorshift.New(0))

	if err := cms.Init(h, 1.5, 0.1, 0.1); err == nil {
		t.Error("Init: expected error for base < 2")
	}
	if err := cms.Init(h, 2.0, 0.6, 0.1); err == nil {
		t.Error("Init: expected error for epsilon > 0.5")
	}
	if err := cms.Init(h, 2.0, 0.1, 0.6); err == nil {
		t.Error("Init: expected error for delta > 0.5")
	}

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

func TestCountMinCUSketchMethods(t *testing.T) {
	cms := New().(*Sketch)
	h := carterwegman.New2UniP2(xorshift.New(0))
	if err := cms.Init(h, 2.0, 0.1, 0.1); err != nil {
		t.Fatalf("Init: unexpected error: %v", err)
	}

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
}

// TestCountMinCUSketchDimensionsMatchPlainCountMin verifies Conservative
// Update is sized identically to plain Count-Min for the same (base,
// epsilon, delta) - it is purely an Update-rule change, not a resizing.
func TestCountMinCUSketchDimensionsMatchPlainCountMin(t *testing.T) {
	cu := New().(*Sketch)
	cm := countmin.New()

	hCU := carterwegman.New2UniP2(xorshift.New(1))
	hCM := carterwegman.New2UniP2(xorshift.New(1))

	if err := cu.Init(hCU, math.E, 0.02, 0.05); err != nil {
		t.Fatalf("CU Init: unexpected error: %v", err)
	}
	if err := cm.Init(hCM, math.E, 0.02, 0.05); err != nil {
		t.Fatalf("CM Init: unexpected error: %v", err)
	}

	if cu.Width() != cm.Width() {
		t.Errorf("width mismatch: CU=%d CM=%d", cu.Width(), cm.Width())
	}
	if cu.Depth() != cm.Depth() {
		t.Errorf("depth mismatch: CU=%d CM=%d", cu.Depth(), cm.Depth())
	}
}

// TestCountMinCUNeverWorseThanCountMin is the defining falsifiable claim
// that justifies Conservative Update's existence: on the same stream, with
// the same hash function/seed and the same dimensions, CMS-CU's
// overestimation error must never exceed plain Count-Min's, for every item,
// on every trial. Conservative Update only ever raises fewer or equal
// counters than plain Count-Min's unconditional per-row increment, so every
// counter (and therefore every Point estimate) in CMS-CU is provably <= the
// corresponding one in plain Count-Min, for identical hash seeds and inputs.
func TestCountMinCUNeverWorseThanCountMin(t *testing.T) {
	const (
		trials   = 30
		universe = 500
		stream   = 20000
	)

	strictlyBetterSeen := false

	for trial := 0; trial < trials; trial++ {
		seed := uint64(trial + 1)

		cu := New()
		cm := countmin.New()
		if err := cu.Init(carterwegman.New2UniP2(xorshift.New(seed)), math.E, 0.05, 0.1); err != nil {
			t.Fatalf("trial %d: CU Init: unexpected error: %v", trial, err)
		}
		if err := cm.Init(carterwegman.New2UniP2(xorshift.New(seed)), math.E, 0.05, 0.1); err != nil {
			t.Fatalf("trial %d: CM Init: unexpected error: %v", trial, err)
		}

		rng := rand.New(rand.NewSource(int64(trial)))
		zipf := rand.NewZipf(rng, 1.1, 1.0, universe-1)
		trueFreqs := make([]int64, universe)

		for i := 0; i < stream; i++ {
			item := int64(zipf.Uint64())
			cu.Update(item, 1)
			cm.Update(item, 1)
			trueFreqs[item]++
		}

		for item := int64(0); item < universe; item++ {
			cuEst := cu.Point(item)
			cmEst := cm.Point(item)
			if cuEst > cmEst {
				t.Errorf("trial %d, item %d: CU estimate %d > CM estimate %d (CU must never overestimate more than CM)", trial, item, cuEst, cmEst)
			}
			if cuEst < trueFreqs[item] {
				t.Errorf("trial %d, item %d: CU estimate %d < true frequency %d (Count-Min family must never underestimate)", trial, item, cuEst, trueFreqs[item])
			}
			if cuEst < cmEst {
				strictlyBetterSeen = true
			}
		}
	}

	if !strictlyBetterSeen {
		t.Error("expected at least one item, across all trials, where CU's estimate was strictly better than plain Count-Min's - if this never happens, the test stream/parameters aren't exercising collisions and the comparison is vacuous")
	}
}
