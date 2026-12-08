//
// select9six_internal_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package bselect9

import (
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/naivepopcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

// tierHistogram returns, for white-box tests, how many blocks were assigned
// to each of the six tiers (indexed by sixTier's own values).
func (s *Select9Six) tierHistogram() [6]int {
	var h [6]int
	for _, t := range s.blockTier {
		h[t]++
	}
	return h
}

// assertSelectMatches cross-checks every j from 1 to total (inclusive),
// plus j=0 and j=total+1, against naivepopcount.
func assertSelectMatches(t *testing.T, s *Select9Six, bv *wordvector.Wordvector, total uint64) {
	t.Helper()
	ref := naivepopcount.New(bv)

	if got := s.Select(0); got != 0 {
		t.Errorf("Select(0) = %d, want 0", got)
	}
	for j := uint64(1); j <= total; j++ {
		if got, want := s.Select(j), ref.Select(j); got != want {
			t.Fatalf("Select(%d) = %d, want %d (reference)", j, got, want)
		}
	}
	if got := s.Select(total + 1); got != 0 {
		t.Errorf("Select(total+1=%d) = %d, want 0", total+1, got)
	}
}

// TestSix_TierScan_SparseTailBlock verifies a tail block whose span is below
// sixSpanScan (8 words) -- i.e. the paper's "s<2" tier, which has no
// secondary data at all and resolves purely via the bounded broadword scan.
func TestSix_TierScan_SparseTailBlock(t *testing.T) {
	size := uint64(400)
	bv := wordvector.New(size)
	var total uint64
	// 100 ones packed into the first 100 bits: span = ceil(100/64) = 2 words,
	// far below sixSpanScan. There are fewer than 512 ones total, so this is
	// a single tail block (no full primary-sampled blocks at all).
	for i := uint64(0); i < 100; i++ {
		bv.SetUint8(i, 1, 1)
		total++
	}

	s := NewSix(bv)
	hist := s.tierHistogram()
	if hist[sixTierScan] == 0 {
		t.Fatalf("expected at least one sixTierScan block, got histogram %v", hist)
	}

	assertSelectMatches(t, s, bv, total)
}

// buildExactSpanBlocks constructs a bitvector made of numBlocks consecutive
// primary blocks, each with exactly step=512 ones spread evenly across
// exactly wordSpan words (spacing = wordSpan*64/step, which must be an
// integer -- true for every tier boundary tested below, since each is a
// multiple of 8 and step=512=8*64).
func buildExactSpanBlocks(t *testing.T, wordSpan, numBlocks uint64) (*wordvector.Wordvector, uint64) {
	t.Helper()
	const step = 512
	blockBits := wordSpan * 64
	if blockBits%step != 0 {
		t.Fatalf("blockBits=%d not evenly divisible by step=%d", blockBits, step)
	}
	spacing := blockBits / step

	size := numBlocks * blockBits
	bv := wordvector.New(size)
	var total uint64
	for b := uint64(0); b < numBlocks; b++ {
		base := b * blockBits
		for k := uint64(0); k < step; k++ {
			pos := base + k*spacing
			bv.SetUint8(pos, 1, 1)
			total++
		}
	}
	return bv, total
}

// TestSix_ExactTierBoundaries constructs, for each of the five tiers reached
// via full (step=512-one) primary blocks, a bitvector whose blocks sit
// exactly on that tier's lower word-span boundary, and verifies both the
// tier assignment and full Select correctness against naivepopcount.
func TestSix_ExactTierBoundaries(t *testing.T) {
	cases := []struct {
		name     string
		wordSpan uint64
		want     sixTier
	}{
		{"tierSmall lower bound (span=8)", 8, sixTierSmall},
		{"tierMedium lower bound (span=64)", 64, sixTierMedium},
		{"tier16 lower bound (span=512)", 512, sixTier16},
		{"tier32 lower bound (span=1024)", 1024, sixTier32},
		{"tier64 lower bound (span=2048)", 2048, sixTier64},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			numBlocks := uint64(3)
			bv, total := buildExactSpanBlocks(t, tc.wordSpan, numBlocks)

			s := NewSix(bv)
			if uint64(len(s.blockTier)) < numBlocks {
				t.Fatalf("expected >= %d blocks, got %d", numBlocks, len(s.blockTier))
			}
			// Block 0 is special-cased: it starts at absolute bit 0 (no
			// preceding sample), so its span is the last sample's position
			// itself ((step-1)*spacing+1 bits), which is strictly less than
			// blockBits by (spacing-1) bits -- occasionally enough to fall
			// into a lower tier than intended for coarser spacings. Blocks
			// 1..numBlocks-1 telescope exactly (each spans precisely
			// blockBits bits from the previous block's last sample), so
			// check those for the exact intended tier.
			for b := uint64(1); b < numBlocks; b++ {
				if s.blockTier[b] != tc.want {
					t.Errorf("block %d: tier = %d, want %d (span=%d words)", b, s.blockTier[b], tc.want, tc.wordSpan)
				}
			}

			assertSelectMatches(t, s, bv, total)
		})
	}
}

// TestSix_AllTiersExercisedAndCorrect sweeps a range of sizes/densities
// (including very sparse and very dense) and verifies both that Select
// matches naivepopcount throughout and that, across the whole sweep, every
// one of the six tiers gets exercised at least once -- not just the
// pre-existing two-tier scheme's dense/sparse split.
func TestSix_AllTiersExercisedAndCorrect(t *testing.T) {
	// size=300 guarantees (regardless of density/placement) a single tail
	// block whose span is at most ceil(300/64)=5 words -- below sixSpanScan
	// -- since the whole bitvector is smaller than one primary step (512),
	// so this is the only way to reliably exercise sixTierScan here (a full
	// 512-one block can never have span<8, by pigeonhole: 512 ones need at
	// least 8 words). density=0.005 (8/density ~= 1600 words) is what lands
	// squarely in tier32's [1024,2048) range; none of the other densities
	// below happen to.
	sizes := []uint64{300, 2000, 50000, 500000, 4000000}
	densities := []float64{0.5, 0.1, 0.01, 0.005, 0.001, 0.0001, 0.00002}

	var combined [6]int
	for _, size := range sizes {
		for _, density := range densities {
			r := rand.New(rand.NewSource(int64(size) + int64(density*1e7)))
			bv := wordvector.New(size)
			var ones []uint64
			for i := uint64(0); i < size; i++ {
				if r.Float64() < density {
					bv.SetUint8(i, 1, 1)
					ones = append(ones, i+1)
				}
			}
			if len(ones) == 0 {
				continue
			}

			s := NewSix(bv)
			ref := naivepopcount.New(bv)

			step := 1
			if len(ones) > 1000 {
				step = len(ones) / 1000
			}
			for idx := 0; idx < len(ones); idx += step {
				j := uint64(idx + 1)
				if got, want := s.Select(j), ref.Select(j); got != want {
					t.Fatalf("size=%d density=%v: Select(%d) = %d, want %d", size, density, j, got, want)
				}
			}
			if got, want := s.Select(1), ref.Select(1); got != want {
				t.Fatalf("size=%d density=%v: Select(1) = %d, want %d", size, density, got, want)
			}
			last := uint64(len(ones))
			if got, want := s.Select(last), ref.Select(last); got != want {
				t.Fatalf("size=%d density=%v: Select(%d) = %d, want %d", size, density, last, got, want)
			}

			hist := s.tierHistogram()
			for i, c := range hist {
				combined[i] += c
			}
		}
	}

	for tier, count := range combined {
		if count == 0 {
			t.Errorf("tier %d was never exercised across the sweep (histogram=%v)", tier, combined)
		}
	}
}

// TestSix_AllZeroAndAllOnes covers the degenerate all-zero and all-ones
// bitmaps, mirroring Select9's own edge-case coverage.
func TestSix_AllZeroAndAllOnes(t *testing.T) {
	t.Run("all-zero", func(t *testing.T) {
		bv := wordvector.New(100000)
		s := NewSix(bv)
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
		s := NewSix(bv)
		ref := naivepopcount.New(bv)
		for _, j := range []uint64{1, 2, 511, 512, 513, size / 2, size - 1, size} {
			if got, want := s.Select(j), ref.Select(j); got != want {
				t.Errorf("all-ones: Select(%d) = %d, want %d", j, got, want)
			}
		}
	})

	t.Run("empty bitvector", func(t *testing.T) {
		bv := wordvector.New(0)
		s := NewSix(bv)
		if got := s.Select(1); got != 0 {
			t.Errorf("Select(1) on empty bitvector = %d, want 0", got)
		}
	})
}
