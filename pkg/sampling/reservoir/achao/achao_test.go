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

func TestAChaoEmpty(t *testing.T) {
	src := mwc.New(42)
	if achao.New[int](0, src) != nil {
		t.Error("New with k=0 should return nil")
	}
}

// TestAChaoNonPositiveWeightDiscarded reproduces a permanent-corruption bug:
// Update had no guard against non-positive weight, and a->wsum is a running
// accumulator every future Update depends on. A single negative-weight call
// made wsum negative, after which rng.Float64()*wsum <= weight became true
// for any positive weight, so every subsequent item was accepted with
// probability 1 regardless of its actual weight - confirmed via a 1000-trial
// reproduction where a tiny-weight item was accepted 1000/1000 times after
// one negative-weight Update.
func TestAChaoNonPositiveWeightDiscarded(t *testing.T) {
	src := mwc.New(42)
	a := achao.New[int](2, src)

	a.Update(1, 1.0)
	a.Update(2, 1.0)

	// Negative and zero weights must be discarded without affecting wsum.
	a.Update(999, -1000.0)
	a.Update(998, 0.0)

	acceptCount := 0
	const trials = 1000
	for i := 0; i < trials; i++ {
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
