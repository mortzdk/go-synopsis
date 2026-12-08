package bselect9_test

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/naivepopcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/select9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestSelect9SixSelect(t *testing.T) {
	bv := wordvector.New(128)
	bv.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)
	s := bselect9.NewSix(bv)

	if s.Select(10) != 10 {
		t.Errorf("Expected position 10, got %d", s.Select(10))
	}
	if s.Space() == 0 {
		t.Errorf("Expected non-zero space")
	}

	// Empty BV
	bvEmpty := wordvector.New(0)
	sEmpty := bselect9.NewSix(bvEmpty)
	if sEmpty.Select(1) != 0 {
		t.Errorf("Expected 0 for out of bounds")
	}
}

// TestSelect9SixDensitySweepAgainstReference verifies Select9Six against the
// naive O(N) reference scan (naivepopcount) across a range of bitmap sizes
// and densities, including very sparse ones where tiers 4-6 are expected to
// activate and very dense ones where tiers 1-3 are expected to activate.
// Mirrors TestSelect9DensitySweepAgainstReference (select9_test.go), reusing
// its buildRandomBitvector helper (same test package).
func TestSelect9SixDensitySweepAgainstReference(t *testing.T) {
	sizes := []uint64{1000, 50000, 500000, 2000000}
	densities := []float64{0.5, 0.1, 0.01, 0.001, 0.0001}

	for _, size := range sizes {
		for _, density := range densities {
			bv, ones := buildRandomBitvector(t, int64(size)+int64(density*1e6), size, density)

			s := bselect9.NewSix(bv)
			ref := naivepopcount.New(bv)

			step := 1
			if len(ones) > 2000 {
				step = len(ones) / 2000
			}
			for idx := 0; idx < len(ones); idx += step {
				j := uint64(idx + 1)
				got := s.Select(j)
				want := ref.Select(j)
				if got != want {
					t.Fatalf("size=%d density=%v: Select(%d) = %d, want %d (reference)", size, density, j, got, want)
				}
			}

			if len(ones) > 0 {
				if got, want := s.Select(1), ref.Select(1); got != want {
					t.Fatalf("size=%d density=%v: Select(1) = %d, want %d", size, density, got, want)
				}
				last := uint64(len(ones))
				if got, want := s.Select(last), ref.Select(last); got != want {
					t.Fatalf("size=%d density=%v: Select(%d) = %d, want %d", size, density, last, got, want)
				}
			}
		}
	}
}

// TestSelect9SixEdgeCases mirrors TestSelect9EdgeCases: j=0, j=total, j>total,
// all-zero and all-ones bitmaps.
func TestSelect9SixEdgeCases(t *testing.T) {
	t.Run("j=0", func(t *testing.T) {
		bv, _ := buildRandomBitvector(t, 1, 10000, 0.01)
		s := bselect9.NewSix(bv)
		if got := s.Select(0); got != 0 {
			t.Errorf("Select(0) = %d, want 0", got)
		}
	})

	t.Run("all-zero", func(t *testing.T) {
		bv := wordvector.New(100000)
		s := bselect9.NewSix(bv)
		if got := s.Select(1); got != 0 {
			t.Errorf("Select(1) on all-zero bitmap = %d, want 0", got)
		}
	})

	t.Run("all-ones", func(t *testing.T) {
		size := uint64(100000)
		bv := wordvector.New(size)
		for i := uint64(0); i < size; i++ {
			bv.SetUint8(i, 1, 1)
		}
		s := bselect9.NewSix(bv)
		ref := naivepopcount.New(bv)
		for _, j := range []uint64{1, 2, 511, 512, 513, size / 2, size - 1, size} {
			if got, want := s.Select(j), ref.Select(j); got != want {
				t.Errorf("all-ones: Select(%d) = %d, want %d", j, got, want)
			}
		}
	})

	t.Run("j=total-ones", func(t *testing.T) {
		bv, ones := buildRandomBitvector(t, 2, 500000, 0.001)
		if len(ones) == 0 {
			t.Fatal("test setup produced no ones, adjust density/seed")
		}
		s := bselect9.NewSix(bv)
		total := uint64(len(ones))
		if got, want := s.Select(total), ones[total-1]; got != want {
			t.Errorf("Select(total=%d) = %d, want %d", total, got, want)
		}
	})

	t.Run("j>total-ones", func(t *testing.T) {
		bv, ones := buildRandomBitvector(t, 3, 500000, 0.001)
		s := bselect9.NewSix(bv)
		total := uint64(len(ones))
		if got := s.Select(total + 1); got != 0 {
			t.Errorf("Select(total+1) = %d, want 0 (out of range)", got)
		}
		if got := s.Select(total * 1000); got != 0 {
			t.Errorf("Select(total*1000) = %d, want 0 (out of range)", got)
		}
	})
}
