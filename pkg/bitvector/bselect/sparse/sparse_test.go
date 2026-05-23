package sparse_test

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/sparse"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"testing"
)

func TestSparseSelect(t *testing.T) {
	bv := wordvector.New(128)
	bv.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)
	s := sparse.New(bv)

	if s.Select(10) != 10 {
		t.Errorf("Expected position 10, got %d", s.Select(10))
	}
	if s.Space() == 0 {
		t.Errorf("Expected non-zero space")
	}

	// Empty BV
	bvEmpty := wordvector.New(0)
	sEmpty := sparse.New(bvEmpty)
	if sEmpty.Select(1) != 0 {
		t.Errorf("Expected 0 for out of bounds")
	}
}
