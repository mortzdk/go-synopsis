package interleaved_test

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/interleaved"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"testing"
)

func TestInterleavedRank(t *testing.T) {
	bv := wordvector.New(128)
	bv.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)
	r := interleaved.New(bv)

	if r.Rank(64) != 64 {
		t.Errorf("Expected 64 ones, got %d", r.Rank(64))
	}
	if r.Space() == 0 {
		t.Errorf("Expected non-zero space")
	}

	// Empty BV
	bvEmpty := wordvector.New(0)
	rEmpty := interleaved.New(bvEmpty)
	if rEmpty.Rank(0) != 0 {
		t.Errorf("Expected 0 ones")
	}
}
