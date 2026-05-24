package fivetable

import (
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
	"testing"
)

func TestFiveTable(t *testing.T) {
	rng := xorshift.New(42)
	weights := []uint64{10, 20, 30, 40}

	// Test New
	ft := New(weights, rng)
	if ft == nil {
		t.Fatal("New returned nil")
	}

	// Test Draw
	for i := 0; i < 100; i++ {
		_ = ft.Draw()
	}

	// Test Space
	if ft.Space() == 0 {
		t.Error("Space returned 0")
	}
}

func TestFiveTable_EmptyWeights(t *testing.T) {
	rng := xorshift.New(42)
	ft := New([]uint64{}, rng)
	if ft != nil {
		t.Error("New with empty weights should return nil")
	}
}

func TestFiveTable_NilWeights(t *testing.T) {
	rng := xorshift.New(42)
	ft := New(nil, rng)
	if ft != nil {
		t.Error("New with nil weights should return nil")
	}
}

func TestFiveTable_ZeroWeights(t *testing.T) {
	rng := xorshift.New(42)
	weights := []uint64{0, 0, 0}
	ft := New(weights, rng)
	if ft != nil {
		t.Error("New with zero weights should return nil")
	}
}
