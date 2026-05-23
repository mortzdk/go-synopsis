package naivepopcount_test

import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/naivepopcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"testing"
)

func TestNaivepopcountRank(t *testing.T) {
	bv := wordvector.New(128)
	bv.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)
	r := naivepopcount.New(bv)

	if r.Rank(64) != 64 {
		t.Errorf("Expected 64 ones, got %d", r.Rank(64))
	}

	// Empty BV
	bvEmpty := wordvector.New(0)
	rEmpty := naivepopcount.New(bvEmpty)
	if rEmpty.Rank(0) != 0 {
		t.Errorf("Expected 0 ones")
	}
}
