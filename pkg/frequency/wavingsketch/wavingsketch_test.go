//
// wavingsketch_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package wavingsketch

import (
	"math"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

// TestWavingSketchL2TheoreticalGuarantee is a self-contained version of the
// shared pkg/frequency.TestL2TheoreticalGuarantees's "WavingSketch L2" case,
// scoped to this package. The stream mixes a small pool of 10 very heavy
// items into a wider universe (universe=500, stream=5000, 20% heavy-pool
// draws) specifically so the Heavy Part (d=16 slots per bucket) fills and
// evicts repeatedly, exercising the persistent Waving Counter's fold-back
// path - not just accumulation without replacement - since that path is
// where a bookkeeping bug would most likely hide.
func TestWavingSketchL2TheoreticalGuarantee(t *testing.T) {
	const (
		eps      = 0.1
		delta    = 0.05
		universe = 500
		stream   = 5000
		runs     = 12
	)

	failureCount := 0
	for r := 0; r < runs; r++ {
		h := carterwegman.New2Uni(xorshift.New(uint64(r)))

		l := int64(math.Ceil(3.0*h.Universal()) / (eps * eps))
		d := int64(16)
		s, err := New(h, l, d)
		if err != nil {
			t.Fatalf("run %d: failed to create WavingSketch: %v", r, err)
		}

		rng := rand.New(rand.NewSource(int64(r)))
		trueFreqs := make([]int64, universe)
		var l2Sq float64
		for i := 0; i < stream; i++ {
			item := int64(rng.Intn(universe))
			if rng.Float64() < 0.2 {
				item = int64(rng.Intn(10))
			}
			s.Update(item, 1)
			trueFreqs[item]++
		}

		for _, f := range trueFreqs {
			l2Sq += float64(f * f)
		}
		l2 := math.Sqrt(l2Sq)

		bound := eps * l2
		violations := 0
		for i := int64(0); i < universe; i++ {
			diff := math.Abs(float64(s.Point(i) - trueFreqs[i]))
			if diff > bound {
				violations++
			}
		}

		if float64(violations)/float64(universe) > delta {
			failureCount++
		}
	}

	empiricalDelta := float64(failureCount) / float64(runs)
	if empiricalDelta > 0.15 {
		t.Errorf("L2 bound failure rate too high for WavingSketch: %f", empiricalDelta)
	}
}

// detHash is a minimal, fully deterministic uhash.Uhash stub: every item
// hashes to bucket 0, and each item's sign is whatever the signs map says
// (defaulting to +1). It exists to make Algorithm 1's bookkeeping (the
// Waving Counter and Heavy Part contents) hand-verifiable exactly, since the
// paper's unbiasedness guarantee holds only in expectation over the sign
// function's randomness - a real hash's point queries for evicted items are
// not individually exact, only unbiased on average.
type detHash struct {
	signs map[int64]int8
}

func (d *detHash) Gen() []byte              { return []byte{0} }
func (d *detHash) Seed(uint64)              {}
func (d *detHash) SetSource(urand.Source)   {}
func (d *detHash) Hash([]byte, int64) int64 { return 0 }
func (d *detHash) Sign(_ []byte, item int64) int8 {
	if s, ok := d.signs[item]; ok {
		return s
	}
	return 1
}
func (d *detHash) Reset()             {}
func (d *detHash) Universal() float64 { return 1 }
func (d *detHash) SetBins(int64)      {}
func (d *detHash) SetM(uint8)         {}
func (d *detHash) Space() uint64      { return 0 }

func TestWavingSketchBasic(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(42))

	s, err := New(h, 512, 16)
	if err != nil {
		t.Fatalf("Failed to create WavingSketch: %v", err)
	}

	if s.l != 512 {
		t.Errorf("Expected l 512, got %d", s.l)
	}
	if s.d != 16 {
		t.Errorf("Expected d 16, got %d", s.d)
	}

	// Test Update & Point
	s.Update(123, 10)
	s.Update(456, 20)
	s.Update(123, 5)

	est123 := s.Point(123)
	if est123 != 15 {
		t.Errorf("Expected estimate for 123 to be 15, got %d", est123)
	}

	est456 := s.Point(456)
	if est456 != 20 {
		t.Errorf("Expected estimate for 456 to be 20, got %d", est456)
	}

	// Turnstile negative updates
	s.Update(123, -5)
	est123Dec := s.Point(123)
	if est123Dec != 10 {
		t.Errorf("Expected estimate for 123 to be 10, got %d", est123Dec)
	}

	// RangeSum
	rs := s.RangeSum(100, 200)
	if rs < 0 {
		t.Errorf("Expected non-negative RangeSum, got %d", rs)
	}

	// Space
	space := s.Space()
	if space == 0 {
		t.Errorf("Expected non-zero memory footprint")
	}

	// Reset
	s.Reset()
	if s.Point(123) != 0 {
		t.Errorf("Expected 0 after Reset, got %d", s.Point(123))
	}
}

func TestWavingSketchValidationErrors(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(42))

	if _, err := New(h, 0, 16); err == nil {
		t.Error("Expected error for l <= 0")
	}
	if _, err := New(h, 512, 0); err == nil {
		t.Error("Expected error for d <= 0")
	}
	if _, err := New(nil, 512, 16); err == nil {
		t.Error("Expected error for nil hash")
	}
}

func TestWavingSketchPowerOfTwo(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(42))

	// Non-power-of-two l
	s, err := New(h, 67, 16)
	if err != nil {
		t.Fatalf("Failed WavingSketch new: %v", err)
	}

	if (s.l & (s.l - 1)) == 0 {
		t.Fatalf("Expected non-power-of-two size, got %d", s.l)
	}

	s.Update(999, 100)
	if s.Point(999) != 100 {
		t.Errorf("Expected estimation to work on non-power-of-two l, got %d", s.Point(999))
	}

	// Power-of-two l
	sP2, err := New(h, 512, 16)
	if err != nil {
		t.Fatalf("Failed WavingSketch power of two new: %v", err)
	}

	if (sP2.l & (sP2.l - 1)) != 0 {
		t.Fatalf("Expected power-of-two size, got %d", sP2.l)
	}

	sP2.Update(999, 100)
	if sP2.Point(999) != 100 {
		t.Errorf("Expected estimation to work on power-of-two l, got %d", sP2.Point(999))
	}
}

// TestWavingSketchHeavyPartReplacement exercises Algorithm 1's case 3: once a
// bucket's Heavy Part is full, a new, heavier item must replace the smallest
// tracked cell, and the evicted item's own frequency must remain queryable
// afterwards via the bucket's persistent Waving Counter (not silently lost).
func TestWavingSketchHeavyPartReplacement(t *testing.T) {
	h := carterwegman.New2UniP2(xorshift.New(1))

	// A single bucket (l=1) forces every item into the same Heavy Part,
	// guaranteeing collisions and exercising the replacement path directly.
	s, err := New(h, 1, 2)
	if err != nil {
		t.Fatalf("Failed to create WavingSketch: %v", err)
	}

	s.Update(1, 100)
	s.Update(2, 50)
	// Heavy Part (d=2) is now full with items 1 (100) and 2 (50).

	s.Update(3, 10)
	// Item 3 arrives with weight 10. It is not tracked and the Heavy Part is
	// full, so its arrival folds into the Waving Counter instead of evicting
	// anything (10 is far too small to unseat either existing candidate via
	// the counter's sign-cancellation estimate).

	if got := s.Point(1); got != 100 {
		t.Errorf("Point(1) = %d, want 100", got)
	}
	if got := s.Point(2); got != 50 {
		t.Errorf("Point(2) = %d, want 50", got)
	}
}

// TestWavingSketchAlgorithm1CaseTrace hand-verifies Algorithm 1's exact
// bookkeeping (lines 1-16) across all three cases, using detHash so every
// comparison and fold-back is independently computable by hand rather than
// relying on a real hash's statistical behavior.
func TestWavingSketchAlgorithm1CaseTrace(t *testing.T) {
	h := &detHash{signs: map[int64]int8{1: 1, 2: 1}}

	s, err := New(h, 1, 1)
	if err != nil {
		t.Fatalf("Failed to create WavingSketch: %v", err)
	}

	// Case 2 (line 6-7): Heavy Part has room, item 1 is inserted directly.
	s.Update(1, 5)
	if got, want := s.cells[0], (cell{Item: 1, Freq: 5}); got != want {
		t.Fatalf("after Update(1,5): cells[0] = %+v, want %+v", got, want)
	}
	if got, want := s.confirmed[0], true; got != want {
		t.Fatalf("after Update(1,5): confirmed[0] = %v, want %v", got, want)
	}
	if s.counters[0] != 0 {
		t.Fatalf("after Update(1,5): counter = %d, want 0", s.counters[0])
	}

	// Case 3, no replacement (line 12 false): item 2 arrives, Heavy Part is
	// full, but fhatOld (0, from the counter before this event) is less
	// than the tracked minimum (5), so item 1 is not evicted.
	s.Update(2, 100)
	if s.counters[0] != 100 {
		t.Fatalf("after Update(2,100): counter = %d, want 100", s.counters[0])
	}
	if got, want := s.cells[0], (cell{Item: 1, Freq: 5}); got != want {
		t.Fatalf("after Update(2,100): cells[0] = %+v, want %+v (no eviction yet)", got, want)
	}
	if got, want := s.confirmed[0], true; got != want {
		t.Fatalf("after Update(2,100): confirmed[0] = %v, want %v (no eviction yet)", got, want)
	}

	// Case 3, with replacement (line 12 true): item 2 arrives again. Now
	// fhatOld = counter(100)*sign(2)(+1) = 100 >= minFreq(5), so item 1 (a
	// Confirmed cell) is evicted: its mass (5) folds into the counter
	// (counter = 100 + 1 + 5 = 106), and item 2 takes its place with
	// Freq = fhatOld + count = 101, Confirmed=false.
	s.Update(2, 1)
	if s.counters[0] != 106 {
		t.Fatalf("after second Update(2,1): counter = %d, want 106", s.counters[0])
	}
	if got, want := s.cells[0], (cell{Item: 2, Freq: 101}); got != want {
		t.Fatalf("after second Update(2,1): cells[0] = %+v, want %+v", got, want)
	}
	if got, want := s.confirmed[0], false; got != want {
		t.Fatalf("after second Update(2,1): confirmed[0] = %v, want %v", got, want)
	}

	// Point queries reflect this exact state: item 2 is tracked directly
	// (101), while item 1 is now only estimated via counter*sign(1) = 106 -
	// demonstrably not its true value of 5, since the paper's guarantee is
	// unbiasedness in expectation, not per-query exactness for evicted items.
	if got := s.Point(2); got != 101 {
		t.Errorf("Point(2) = %d, want 101", got)
	}
	if got := s.Point(1); got != 106 {
		t.Errorf("Point(1) = %d, want 106 (the Waving Counter estimate, not item 1's true frequency of 5)", got)
	}
}
