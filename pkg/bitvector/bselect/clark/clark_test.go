package clark_test

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/clark"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"testing"
)

func TestClarkSelect(t *testing.T) {
	bv := wordvector.New(128)
	bv.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)
	s := clark.New(bv)

	if s.Select(10) != 10 {
		t.Errorf("Expected position 10, got %d", s.Select(10))
	}
	if s.Space() == 0 {
		t.Errorf("Expected non-zero space")
	}

	// Empty BV
	bvEmpty := wordvector.New(0)
	sEmpty := clark.New(bvEmpty)
	if sEmpty.Select(1) != 0 {
		t.Errorf("Expected 0 for out of bounds")
	}
}

// TestClarkSpaceNoSetBits reproduces a nil-interface panic: New() leaves
// isSparse at its zero value (a nil bitvector.Bitvector interface) when the
// input bitvector has zero set bits, and Space() unconditionally calls
// isSparse.Space(), panicking on that nil interface.
func TestClarkSpaceNoSetBits(t *testing.T) {
	bv := wordvector.New(128) // non-zero length, but all bits unset
	s := clark.New(bv)

	if s.Space() == 0 {
		t.Errorf("Expected non-zero space")
	}
	if s.Select(1) != 0 {
		t.Errorf("Expected 0 for Select on a bitvector with no set bits")
	}
}
