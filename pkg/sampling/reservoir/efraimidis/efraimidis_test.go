package efraimidis_test

import (
	"math"
	"math/rand"
	"sort"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/sampling/reservoir/efraimidis"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func TestEfraimidis(t *testing.T) {
	weights := []float64{0.1, 0.5, 0.9, 0.2, 0.8}
	src := mwc.New(42)
	s := efraimidis.New(3, weights, src)

	if s == nil {
		t.Fatal("Failed to create Efraimidis sampler")
	}

	for i := 0; i < 100; i++ {
		samples := s.Draw()
		if len(samples) != 3 {
			t.Errorf("Expected sample size 3, got %d", len(samples))
		}

		// Ensure uniqueness and valid bounds
		seen := make(map[uint64]bool)
		for _, val := range samples {
			if val >= uint64(len(weights)) {
				t.Errorf("Sampled value %d out of bounds", val)
			}
			if seen[val] {
				t.Errorf("Duplicate sampled value %d", val)
			}
			seen[val] = true
		}
	}

	if s.Space() == 0 {
		t.Error("Space returned 0")
	}
}

// referenceTopK is a slow, independent reference implementation of the
// Efraimidis & Spirakis 2006 exponential-key selection: it computes a key
// for every one of the n weights (consuming the rng in exactly the same
// order and count as efraimidis.Efraimidis.Draw) and then fully sorts all n
// keys, taking the top k by descending key. It exists purely to validate
// that the production heap-based (O(n log k)) selection in efraimidis.go
// picks the identical top-k set, in the identical order, as a full sort.
func referenceTopK(weights []float64, k int, rng urand.Source) []uint64 {
	type keyedIndex struct {
		index uint64
		key   float64
	}

	keys := make([]keyedIndex, len(weights))
	for i, w := range weights {
		if w <= 0.0 {
			keys[i] = keyedIndex{index: uint64(i), key: -math.MaxFloat64}
			continue
		}
		u := rng.Float64()
		for u == 0.0 {
			u = rng.Float64()
		}
		keys[i] = keyedIndex{index: uint64(i), key: math.Log(u) / w}
	}

	sort.Slice(keys, func(a, b int) bool { return keys[a].key > keys[b].key })

	out := make([]uint64, k)
	for i := 0; i < k; i++ {
		out[i] = keys[i].index
	}
	return out
}

func TestEfraimidisHeapMatchesReferenceSort(t *testing.T) {
	seeds := []uint64{1, 2, 3, 42, 12345}
	sizes := []int{1, 2, 5, 20, 137, 500}
	ks := []int{1, 3, 10}

	for _, seed := range seeds {
		for _, n := range sizes {
			for _, k := range ks {
				if k > n {
					continue
				}

				// Strictly positive weights avoid key ties, whose
				// tie-break order is implementation-defined for both the
				// reference (unstable) sort and the heap and would make
				// this comparison meaningless.
				gen := rand.New(rand.NewSource(int64(seed)*7919 + int64(n)*13 + int64(k)))
				weights := make([]float64, n)
				for i := range weights {
					weights[i] = gen.Float64() + 0.01
				}

				want := referenceTopK(weights, k, mwc.New(seed))

				s := efraimidis.New(k, weights, mwc.New(seed))
				if s == nil {
					t.Fatalf("New returned nil for n=%d k=%d", n, k)
				}
				got := s.Draw()

				if len(got) != len(want) {
					t.Fatalf("seed=%d n=%d k=%d: got %d samples, want %d", seed, n, k, len(got), len(want))
				}
				for i := range got {
					if got[i] != want[i] {
						t.Fatalf("seed=%d n=%d k=%d: mismatch at position %d: got %v, want %v", seed, n, k, i, got, want)
					}
				}
			}
		}
	}
}

func TestEfraimidisEmpty(t *testing.T) {
	src := mwc.New(42)
	if efraimidis.New(3, nil, src) != nil {
		t.Error("New with empty weights should return nil")
	}
	if efraimidis.New(0, []float64{1.0}, src) != nil {
		t.Error("New with k <= 0 should return nil")
	}
	if efraimidis.New(2, []float64{1.0}, src) != nil {
		t.Error("New with k > n should return nil")
	}
}
