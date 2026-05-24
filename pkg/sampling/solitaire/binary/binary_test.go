package binary

import (
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
	"testing"
)

func TestBinary(t *testing.T) {
	rng := xorshift.New(42)
	weights := []uint64{10, 20, 30, 40}

	// Test New
	b := New(weights, rng)
	if b == nil {
		t.Fatal("New returned nil")
	}

	// Test Draw
	for i := 0; i < 100; i++ {
		_ = b.Draw()
	}

	// Test Space
	if b.Space() == 0 {
		t.Error("Space returned 0")
	}
}

func TestBinary_EmptyWeights(t *testing.T) {
	rng := xorshift.New(42)
	b := New([]uint64{}, rng)
	if b != nil {
		t.Error("New with empty weights should return nil")
	}
}

func TestBinary_NilWeights(t *testing.T) {
	rng := xorshift.New(42)
	b := New(nil, rng)
	if b != nil {
		t.Error("New with nil weights should return nil")
	}
}

func TestBinary_ZeroWeights(t *testing.T) {
	rng := xorshift.New(42)
	weights := []uint64{0, 0, 0}
	b := New(weights, rng)
	if b != nil {
		t.Error("New with zero weights should return nil")
	}
}
