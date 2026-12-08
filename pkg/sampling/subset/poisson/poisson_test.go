package poisson_test

import (
	"sync"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/subset/poisson"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// lockedSource wraps a urand.Source with a mutex purely so a test can
// exercise Poisson.Draw() from multiple goroutines on one shared instance
// without also racing on urand.Source itself - that sharing requirement is
// a separate, already-documented limitation (urand.Source implementations
// are not required to be safe for concurrent use), not the bug this test
// targets.
type lockedSource struct {
	mu  sync.Mutex
	src urand.Source
}

func (l *lockedSource) Uint64() uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.src.Uint64()
}

func (l *lockedSource) Float64() float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.src.Float64()
}

func (l *lockedSource) Seed(seed uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.src.Seed(seed)
}

func TestPoisson(t *testing.T) {
	weights := []float64{0.1, 0.5, 0.9, 0.2, 0.8}
	src := mwc.New(42)
	s := poisson.New(weights, src)

	if s == nil {
		t.Fatal("Failed to create Poisson sampler")
	}

	for i := 0; i < 100; i++ {
		samples := s.Draw()
		// Ensure valid bounds
		for _, val := range samples {
			if val >= uint64(len(weights)) {
				t.Errorf("Sampled value %d out of bounds", val)
			}
		}
	}

	if s.Space() == 0 {
		t.Error("Space returned 0")
	}
}

// TestPoissonConcurrentDrawSafe is a regression test: Draw() used to reuse
// an unsynchronized scratch field (bv, a uniqueness bitvector) directly as
// per-call state, so concurrent Draw() calls on one shared instance raced
// and could corrupt each other's uniqueness tracking. Fixed by pooling that
// scratch state via sync.Pool, which is itself safe for concurrent Get/Put.
// Weights are small (0.05) and n is large enough that the random count S
// stays well under nonCertainN, so Draw() exercises the alias-method path
// (and thus the pooled bv) rather than the linear-Bernoulli-trial fallback.
// The underlying urand.Source is wrapped with a mutex here so the test
// isolates the bv race from that separate, already-documented limitation.
// Run with -race to catch a regression.
func TestPoissonConcurrentDrawSafe(t *testing.T) {
	const n = 1000
	weights := make([]float64, n)
	for i := range weights {
		weights[i] = 0.05
	}
	src := &lockedSource{src: mwc.New(42)}
	s := poisson.New(weights, src)
	if s == nil {
		t.Fatal("Failed to create Poisson sampler")
	}

	const goroutines = 8
	done := make(chan struct{}, goroutines)
	for g := 0; g < goroutines; g++ {
		go func() {
			defer func() { done <- struct{}{} }()
			for i := 0; i < 50; i++ {
				samples := s.Draw()
				seen := make(map[uint64]bool, len(samples))
				for _, v := range samples {
					if v >= uint64(n) {
						t.Errorf("sampled value %d out of bounds", v)
					}
					if seen[v] {
						t.Errorf("duplicate sample %d within a single Draw()", v)
					}
					seen[v] = true
				}
			}
		}()
	}

	for g := 0; g < goroutines; g++ {
		<-done
	}
}

func TestPoissonEmpty(t *testing.T) {
	src := mwc.New(42)
	if poisson.New(nil, src) != nil {
		t.Error("New with empty weights should return nil")
	}
}

// TestPoissonTinyWeightsNoPanic reproduces a nil-pointer panic: when every
// weight is small enough that scaling to uint64 (for the alias method)
// underflows to 0, walkers.New returns nil even though lambda (computed from
// the original float64 weights) is still positive. Draw must fall back to
// linear Bernoulli trials in that case instead of dereferencing the nil
// *walkers.Walkers.
func TestPoissonTinyWeightsNoPanic(t *testing.T) {
	const n = 100000
	weights := make([]float64, n)
	for i := range weights {
		weights[i] = 5e-10
	}

	src := mwc.New(42)
	s := poisson.New(weights, src)
	if s == nil {
		t.Fatal("Failed to create Poisson sampler")
	}

	for i := 0; i < 500000; i++ {
		samples := s.Draw()
		for _, val := range samples {
			if val >= uint64(n) {
				t.Errorf("Sampled value %d out of bounds", val)
			}
		}
	}
}
