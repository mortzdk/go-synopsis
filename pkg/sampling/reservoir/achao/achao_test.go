package achao_test

import (
	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/achao"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
	"testing"
)

func TestAChao(t *testing.T) {
	k := 10
	src := mwc.New(42)
	s := achao.New[int](k, src)

	if s == nil {
		t.Fatal("Failed to create A-Chao sampler")
	}

	for i := 0; i < 100; i++ {
		s.Update(i, 1.0) // Uniform weights for basic test
	}

	sample := s.Draw()
	if len(sample) != k {
		t.Errorf("Expected sample size %d, got %d", k, len(sample))
	}

	for _, val := range sample {
		if val < 0 || val >= 100 {
			t.Errorf("Sampled value %d out of stream range [0, 100)", val)
		}
	}

	s.Reset()
	if len(s.Draw()) != 0 {
		t.Error("Reservoir not empty after reset")
	}
}

// TestAChaoWeightProportionalInclusion reproduces a confirmed bug: the
// acceptance test omitted a factor of k (the reservoir size), so instead of
// Chao's (1982) target first-order inclusion probability k*w_i/S, items were
// accepted with probability just w_i/S. For weights [2,2,1] (S=5, k=2), the
// correct per-item inclusion probabilities are [0.8, 0.8, 0.4]; the bug
// produced roughly [0.9, 0.9, 0.2] instead (verified by direct Monte-Carlo
// simulation of both formulas against the paper's own inductive derivation).
func TestAChaoWeightProportionalInclusion(t *testing.T) {
	weights := []float64{2, 2, 1}
	want := []float64{0.8, 0.8, 0.4}
	const trials = 200000
	const tolerance = 0.03

	src := mwc.New(1)
	counts := make([]int, len(weights))
	for trial := 0; trial < trials; trial++ {
		s := achao.New[int](2, src)
		for i, w := range weights {
			s.Update(i, w)
		}
		for _, v := range s.Draw() {
			counts[v]++
		}
	}

	for i, c := range counts {
		got := float64(c) / float64(trials)
		if diff := got - want[i]; diff > tolerance || diff < -tolerance {
			t.Errorf("item %d: empirical inclusion probability %v, want ~%v (+/-%v)", i, got, want[i], tolerance)
		}
	}
}

func TestAChaoEmpty(t *testing.T) {
	src := mwc.New(42)
	if achao.New[int](0, src) != nil {
		t.Error("New with k=0 should return nil")
	}
}

// TestAChaoNonPositiveWeightDiscarded reproduces a permanent-corruption bug:
// Update had no guard against non-positive weight, and a->wsum is a running
// accumulator every future Update depends on. A single negative-weight call
// made wsum negative, after which the acceptance test became true for any
// positive weight, so every subsequent item was accepted with probability 1
// regardless of its actual weight. Each trial below builds a fresh sampler
// (so results are independent, rather than the first accidental acceptance
// making item 7 "sticky" for every later trial) and does a single Update
// with a tiny weight: with the guard in place this accepts only with the
// legitimate, small k*weight/wsum probability; under the corruption bug it
// always accepted (1000/1000).
func TestAChaoNonPositiveWeightDiscarded(t *testing.T) {
	acceptCount := 0
	const trials = 1000
	src := mwc.New(42)
	for i := 0; i < trials; i++ {
		a := achao.New[int](2, src)
		a.Update(1, 1.0)
		a.Update(2, 1.0)

		// Negative and zero weights must be discarded without affecting wsum.
		a.Update(999, -1000.0)
		a.Update(998, 0.0)

		a.Update(7, 0.0001) // tiny weight, should almost never win a slot
		for _, v := range a.Draw() {
			if v == 7 {
				acceptCount++
				break
			}
		}
	}
	if acceptCount > trials/10 {
		t.Errorf("tiny-weight item accepted %d/%d times, want near 0 (wsum corruption regression)", acceptCount, trials)
	}
}
