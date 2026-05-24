package additive

import (
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
	"testing"
)

func TestAdditive(t *testing.T) {
	rng := xorshift.New(42)
	weights := []uint64{10, 20, 30, 40}
	epsilon := 0.01

	// Test New
	ad := New(weights, epsilon, rng)
	if ad == nil {
		t.Fatal("New returned nil")
	}

	// Test Draw
	for i := 0; i < 100; i++ {
		_ = ad.Draw()
	}

	// Test Space
	if ad.Space() == 0 {
		t.Error("Space returned 0")
	}
}

func TestAdditive_EmptyWeights(t *testing.T) {
	rng := xorshift.New(42)
	ad := New([]uint64{}, 0.01, rng)
	if ad != nil {
		t.Error("New with empty weights should return nil")
	}
}

func TestAdditive_NilWeights(t *testing.T) {
	rng := xorshift.New(42)
	ad := New(nil, 0.01, rng)
	if ad != nil {
		t.Error("New with nil weights should return nil")
	}
}

func TestAdditive_ZeroWeights(t *testing.T) {
	rng := xorshift.New(42)
	weights := []uint64{0, 0, 0}
	ad := New(weights, 0.1, rng)
	if ad != nil {
		t.Error("New with zero weights should return nil")
	}
}
