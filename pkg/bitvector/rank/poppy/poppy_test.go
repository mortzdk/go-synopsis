package poppy_test

import (
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/poppy"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestPoppyRank(t *testing.T) {
	bv := wordvector.New(128)
	bv.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)
	r := poppy.New(bv)

	if r.Rank(64) != 64 {
		t.Errorf("Expected 64 ones, got %d", r.Rank(64))
	}
	if r.Space() == 0 {
		t.Errorf("Expected non-zero space")
	}

	// Empty BV
	bvEmpty := wordvector.New(0)
	rEmpty := poppy.New(bvEmpty)
	if rEmpty.Rank(0) != 0 {
		t.Errorf("Expected 0 ones")
	}
}

// TestPoppyMultipleLowerBlocks exercises the L1/L2 interleaved directory across
// several 2048-bit lower blocks (each 4 basic blocks of 512 bits), verifying
// Rank() at every basic-block boundary and at arbitrary offsets within blocks.
func TestPoppyMultipleLowerBlocks(t *testing.T) {
	const size = 5 * poppy.L1Step // 5 lower blocks = 20 basic blocks
	bv := wordvector.New(size)
	r := rand.New(rand.NewSource(7))
	for i := uint64(0); i < size; i += 64 {
		bv.SetUint64(i, 64, r.Uint64())
	}

	rk := poppy.New(bv)
	var want uint64
	for i := uint64(0); i <= size; i++ {
		if i > 0 {
			bit, _ := bv.Uint8(i-1, 1)
			want += uint64(bit)
		}
		if got := rk.Rank(i); got != want {
			t.Fatalf("Rank(%d) = %d, want %d", i, got, want)
		}
	}
}
