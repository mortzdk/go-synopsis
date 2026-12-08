package exactwalkers_test

import (
	"sync"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/exactwalkers"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

// lockedSource wraps a urand.Source with a mutex purely so this test can
// exercise ExactWalkers.Draw() from multiple goroutines on one shared
// instance without also racing on urand.Source itself - that sharing
// requirement is a separate, already-documented limitation (urand.Source
// implementations are not required to be safe for concurrent use), not the
// bug this test targets.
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

func TestExactWalkers(t *testing.T) {
	weights := []uint64{10, 20, 30, 40, 50}
	k := 3
	src := mwc.New(42)
	s := exactwalkers.New(k, weights, src)

	if s == nil {
		t.Fatal("Failed to create ExactWalkers sampler")
	}

	for i := 0; i < 100; i++ {
		samples := s.Draw()
		if len(samples) != k {
			t.Errorf("Expected sample size %d, got %d", k, len(samples))
		}

		// Check uniqueness and bounds
		seen := make(map[uint64]bool)
		for _, val := range samples {
			if val >= uint64(len(weights)) {
				t.Errorf("Sampled value %d out of bounds", val)
			}
			if seen[val] {
				t.Errorf("Duplicate sample %d", val)
			}
			seen[val] = true
		}
	}

	if s.Space() == 0 {
		t.Error("Space returned 0")
	}
}

// TestExactWalkersConcurrentDrawSafe is a regression test: Draw() used to
// reuse an unsynchronized scratch field (bv, a uniqueness bitvector) directly
// as per-call state, so concurrent Draw() calls on one shared instance raced
// and could corrupt each other's uniqueness tracking. Fixed by pooling that
// scratch state via sync.Pool, which is itself safe for concurrent Get/Put.
// The underlying urand.Source is wrapped with a mutex here so the test
// isolates the bv race from that separate, already-documented limitation.
// Run with -race to catch a regression.
func TestExactWalkersConcurrentDrawSafe(t *testing.T) {
	weights := make([]uint64, 64)
	for i := range weights {
		weights[i] = uint64(i + 1)
	}
	src := &lockedSource{src: mwc.New(42)}
	s := exactwalkers.New(16, weights, src)
	if s == nil {
		t.Fatal("Failed to create ExactWalkers sampler")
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

func TestExactWalkersEmpty(t *testing.T) {
	src := mwc.New(42)
	if exactwalkers.New(0, []uint64{1}, src) != nil {
		t.Error("New with k=0 should return nil")
	}
	if exactwalkers.New(1, nil, src) != nil {
		t.Error("New with nil weights should return nil")
	}
	if exactwalkers.New(5, []uint64{10, 20, 30}, src) != nil {
		t.Error("New with k > n should return nil")
	}
}
