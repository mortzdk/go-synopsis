package rrr_test

import (
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/rrr"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestRRRSelect(t *testing.T) {
	bv := wordvector.New(128)
	bv.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)
	s := rrr.New(bv)

	if s.Select(10) != 10 {
		t.Errorf("Expected position 10, got %d", s.Select(10))
	}
	if s.Space() == 0 {
		t.Errorf("Expected non-zero space")
	}

	// Empty BV
	bvEmpty := wordvector.New(0)
	sEmpty := rrr.New(bvEmpty)
	if sEmpty.Select(1) != 0 {
		t.Errorf("Expected 0 for out of bounds")
	}
}

// bruteForceSelect returns the 1-based position of the i-th set bit in bv,
// found by a naive linear scan, used as ground truth independent of the RRR
// (class, offset) encoding entirely.
func bruteForceSelect(bv *wordvector.Wordvector, i uint64) uint64 {
	var count uint64
	for pos := uint64(0); pos < bv.Bits(); pos++ {
		bit, _ := bv.Uint8(pos, 1)
		if bit == 1 {
			count++
			if count == i {
				return pos + 1
			}
		}
	}
	return 0
}

// checkSelectAgainstBruteForce verifies every valid Select(i) query on bv
// against bruteForceSelect, for every 1-based rank up to the total number of
// set bits.
func checkSelectAgainstBruteForce(t *testing.T, name string, bv *wordvector.Wordvector) {
	t.Helper()
	s := rrr.New(bv)

	var total uint64
	for pos := uint64(0); pos < bv.Bits(); pos++ {
		bit, _ := bv.Uint8(pos, 1)
		total += uint64(bit)
	}

	for i := uint64(1); i <= total; i++ {
		want := bruteForceSelect(bv, i)
		got := s.Select(i)
		if got != want {
			t.Errorf("%s: Select(%d) = %d, want %d", name, i, got, want)
		}
	}

	// One past the end must report not-found (0).
	if got := s.Select(total + 1); got != 0 {
		t.Errorf("%s: Select(%d) (out of range) = %d, want 0", name, total+1, got)
	}
}

// TestRRRSelectAdversarialPatterns runs Select end-to-end (through the
// public API, across multiple blocks and super-blocks, i.e. exercising the
// super-block binary search and in-super-block linear scan as well as the
// fused in-block decode+search) against adversarial bit patterns: all-zeros,
// all-ones, a single bit set at every position, alternating patterns, and
// random patterns.
func TestRRRSelectAdversarialPatterns(t *testing.T) {
	// Large enough to span several RRR blocks (BlockSize=15) and at least
	// one super-block boundary (SuperStep=32 blocks).
	const n = 15 * 32 * 3 // 1440 bits, 3 super-blocks worth of blocks

	t.Run("all-zeros", func(t *testing.T) {
		bv := wordvector.New(n)
		checkSelectAgainstBruteForce(t, "all-zeros", bv)
	})

	t.Run("all-ones", func(t *testing.T) {
		bv := wordvector.New(n)
		for i := uint64(0); i < n; i += 64 {
			width := uint64(64)
			if i+width > n {
				width = n - i
			}
			bv.SetUint64(i, width, (uint64(1)<<width)-1)
		}
		checkSelectAgainstBruteForce(t, "all-ones", bv)
	})

	t.Run("single-bit-set-at-every-position", func(t *testing.T) {
		for pos := uint64(0); pos < n; pos++ {
			bv := wordvector.New(n)
			bv.SetUint8(pos, 1, 1)
			s := rrr.New(bv)
			if got := s.Select(1); got != pos+1 {
				t.Fatalf("single-bit at %d: Select(1) = %d, want %d", pos, got, pos+1)
			}
			if got := s.Select(2); got != 0 {
				t.Fatalf("single-bit at %d: Select(2) = %d, want 0", pos, got)
			}
		}
	})

	t.Run("alternating", func(t *testing.T) {
		bv := wordvector.New(n)
		for pos := uint64(0); pos < n; pos += 2 {
			bv.SetUint8(pos, 1, 1)
		}
		checkSelectAgainstBruteForce(t, "alternating", bv)
	})

	t.Run("random", func(t *testing.T) {
		rng := rand.New(rand.NewSource(42))
		for trial := 0; trial < 20; trial++ {
			bv := wordvector.New(n)
			for pos := uint64(0); pos < n; pos++ {
				if rng.Intn(2) == 1 {
					bv.SetUint8(pos, 1, 1)
				}
			}
			checkSelectAgainstBruteForce(t, "random", bv)
		}
	})
}
