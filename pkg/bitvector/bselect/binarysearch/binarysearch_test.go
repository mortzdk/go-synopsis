package binarysearch_test

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/binarysearch"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"testing"
)

func TestBinarysearchSelect(t *testing.T) {
	bv := wordvector.New(128)
	bv.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)
	s := binarysearch.New(bv)

	if s.Select(10) != 10 {
		t.Errorf("Expected position 10, got %d", s.Select(10))
	}

	// Empty BV
	bvEmpty := wordvector.New(0)
	sEmpty := binarysearch.New(bvEmpty)
	if sEmpty.Select(1) != 0 {
		t.Errorf("Expected 0 for out of bounds")
	}
}
