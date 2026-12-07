//
// ewah_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package ewah_test

import (
	"bytes"
	"math/rand"
	"sort"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap/ewah"
)

func TestEWAHBitmap_Basic(t *testing.T) {
	b := ewah.New()

	if b.Contains(42) {
		t.Error("New bitmap should not contain 42")
	}

	if !b.Add(42) {
		t.Error("Expected Add(42) to return true")
	}

	if b.Add(42) {
		t.Error("Expected redundant Add(42) to return false")
	}

	if !b.Contains(42) {
		t.Error("Expected Contains(42) to be true")
	}

	if b.Cardinality() != 1 {
		t.Errorf("Expected cardinality 1, got %d", b.Cardinality())
	}

	if !b.Remove(42) {
		t.Error("Expected Remove(42) to return true")
	}

	if b.Contains(42) {
		t.Error("Expected Contains(42) to be false after removal")
	}

	if b.Cardinality() != 0 {
		t.Errorf("Expected cardinality 0, got %d", b.Cardinality())
	}
}

func TestEWAHBitmap_CompressionDecompression(t *testing.T) {
	b := ewah.New()

	b.Add(10)
	b.Add(100)
	b.Add(1000)

	bv := b.Decompress()
	data := bv.Data()
	if len(data) == 0 {
		t.Fatal("Decompressed data should not be empty")
	}

	checkBit := func(x uint64) bool {
		byteIdx := x / 8
		bitIdx := x % 8
		if byteIdx >= uint64(len(data)) {
			return false
		}
		return (data[byteIdx] & (1 << bitIdx)) != 0
	}

	if !checkBit(10) || !checkBit(100) || !checkBit(1000) {
		t.Error("Decompressed byte slice does not have expected bits set")
	}

	b2 := ewah.New()
	b2.Compress(data, 1001)

	if !b2.Contains(10) || !b2.Contains(100) || !b2.Contains(1000) {
		t.Error("Recompressed EWAH does not contain the same bits")
	}

	bv2 := b2.Decompress()
	data2 := bv2.Data()
	if !bytes.Equal(data, data2) {
		t.Error("Decompressed representations differ after compression-decompression cycle")
	}
}

// TestEWAHBitmap_RandomizedAddRemoveContains brute-force checks Add/Remove/
// Contains/Cardinality against an independently maintained ground-truth set
// map, across several randomized sizes/densities/seeds, exercising both the
// append-growing path (ascending x) and the insert/remove-in-the-middle path
// (revisiting earlier x values) that must split/merge marker words.
func TestEWAHBitmap_RandomizedAddRemoveContains(t *testing.T) {
	configs := []struct {
		universe uint64
		ops      int
		seed     int64
	}{
		{500, 2000, 1},
		{5000, 5000, 2},
		{20000, 8000, 3},
		{100, 3000, 4}, // small universe: forces many repeated splits of the same runs
	}

	for _, cfg := range configs {
		r := rand.New(rand.NewSource(cfg.seed))
		b := ewah.New()
		truth := make(map[uint64]bool)

		for op := 0; op < cfg.ops; op++ {
			x := uint64(r.Int63n(int64(cfg.universe)))
			if r.Float64() < 0.5 {
				want := !truth[x]
				got := b.Add(x)
				if got != want {
					t.Fatalf("universe=%d seed=%d op=%d: Add(%d) = %v, want %v", cfg.universe, cfg.seed, op, x, got, want)
				}
				truth[x] = true
			} else {
				want := truth[x]
				got := b.Remove(x)
				if got != want {
					t.Fatalf("universe=%d seed=%d op=%d: Remove(%d) = %v, want %v", cfg.universe, cfg.seed, op, x, got, want)
				}
				delete(truth, x)
			}

			if uint64(len(truth)) != b.Cardinality() {
				t.Fatalf("universe=%d seed=%d op=%d: Cardinality() = %d, want %d", cfg.universe, cfg.seed, op, b.Cardinality(), len(truth))
			}
		}

		for x := uint64(0); x < cfg.universe; x++ {
			if got, want := b.Contains(x), truth[x]; got != want {
				t.Fatalf("universe=%d seed=%d: Contains(%d) = %v, want %v", cfg.universe, cfg.seed, x, got, want)
			}
		}
	}
}

// TestEWAHBitmap_RankSelectRandomized mirrors wah's own
// TestWAHBitmap_RankSelectRandomized: brute-force checks Rank and Select
// against an independently generated sorted ground truth, across several
// randomized sizes/densities/seeds.
func TestEWAHBitmap_RankSelectRandomized(t *testing.T) {
	configs := []struct {
		universe uint64
		density  float64
		seed     int64
	}{
		{500, 0.01, 1},
		{500, 0.3, 2},
		{5000, 0.01, 3},
		{5000, 0.4, 4},
		{20000, 0.5, 5},
	}

	for _, cfg := range configs {
		r := rand.New(rand.NewSource(cfg.seed))
		b := ewah.New()
		var ones []uint64
		for x := uint64(0); x < cfg.universe; x++ {
			if r.Float64() < cfg.density {
				b.Add(x)
				ones = append(ones, x)
			}
		}
		sort.Slice(ones, func(i, j int) bool { return ones[i] < ones[j] })
		card := uint64(len(ones))

		if b.Cardinality() != card {
			t.Fatalf("universe=%d density=%v seed=%d: cardinality mismatch: got %d want %d", cfg.universe, cfg.density, cfg.seed, b.Cardinality(), card)
		}

		expectedRank := func(x uint64) uint64 {
			return uint64(sort.Search(len(ones), func(i int) bool { return ones[i] > x }))
		}

		for x := uint64(0); x <= cfg.universe; x++ {
			if got, want := b.Rank(x), expectedRank(x); got != want {
				t.Fatalf("universe=%d density=%v seed=%d: Rank(%d) got %d want %d", cfg.universe, cfg.density, cfg.seed, x, got, want)
			}
		}

		for k := uint64(1); k <= card; k++ {
			got, err := b.Select(k)
			if err != nil {
				t.Fatalf("universe=%d density=%v seed=%d: Select(%d) unexpected error: %v", cfg.universe, cfg.density, cfg.seed, k, err)
			}
			if want := ones[k-1]; got != want {
				t.Fatalf("universe=%d density=%v seed=%d: Select(%d) got %d want %d", cfg.universe, cfg.density, cfg.seed, k, got, want)
			}
			if rk := b.Rank(got); rk != k {
				t.Fatalf("universe=%d density=%v seed=%d: Rank(Select(%d))=%d, want %d", cfg.universe, cfg.density, cfg.seed, k, rk, k)
			}
		}

		if card > 0 {
			if _, err := b.Select(0); err == nil {
				t.Errorf("universe=%d density=%v seed=%d: Select(0) expected error", cfg.universe, cfg.density, cfg.seed)
			}
			if _, err := b.Select(card + 1); err == nil {
				t.Errorf("universe=%d density=%v seed=%d: Select(%d) expected error", cfg.universe, cfg.density, cfg.seed, card+1)
			}
		}
	}
}

// TestEWAHBitmap_ForEachMatchesContains cross-checks ForEach's enumeration
// against Contains for every position, across a mix of clean-0, clean-1 (via
// Remove inside an all-set range) and dirty-word regions.
func TestEWAHBitmap_ForEachMatchesContains(t *testing.T) {
	b := ewah.New()
	for x := uint64(0); x < 200; x++ {
		b.Add(x)
	}
	// Punch a few holes so some blocks are dirty rather than a clean-1 run.
	for _, x := range []uint64{5, 6, 7, 100, 150, 199} {
		b.Remove(x)
	}
	for x := uint64(300); x < 320; x += 3 {
		b.Add(x)
	}

	seen := make(map[uint64]bool)
	b.ForEach(func(x uint64) { seen[x] = true })

	for x := uint64(0); x < 320; x++ {
		if got, want := seen[x], b.Contains(x); got != want {
			t.Errorf("x=%d: ForEach saw %v, Contains says %v", x, got, want)
		}
	}
	if uint64(len(seen)) != b.Cardinality() {
		t.Errorf("ForEach emitted %d items, Cardinality() = %d", len(seen), b.Cardinality())
	}
}

// TestEWAHBitmap_MarkerFieldOverflow exercises both overflow boundaries the
// grounding paper calls out explicitly: a clean run of exactly 2^16 blocks
// (one more than the 16-bit clean-count field holds, forcing a second marker
// word) and a run of more than 2^15-1 literal/dirty words (forcing a second
// marker for the dirty-count field).
func TestEWAHBitmap_MarkerFieldOverflow(t *testing.T) {
	t.Run("CleanRunOverflow", func(t *testing.T) {
		b := ewah.New()
		// 2^16 + 5 all-zero blocks, then a set bit: forces the clean run to
		// split across at least two marker words.
		const blocks = (1 << 16) + 5
		x := uint64(blocks) * 32
		if !b.Add(x) {
			t.Fatal("Add(x) returned false unexpectedly")
		}
		if !b.Contains(x) {
			t.Error("Contains(x) = false after Add(x)")
		}
		if b.Cardinality() != 1 {
			t.Errorf("Cardinality() = %d, want 1", b.Cardinality())
		}
		// Nothing in the gap should read as set.
		for _, probe := range []uint64{0, x / 2, x - 1} {
			if b.Contains(probe) {
				t.Errorf("Contains(%d) = true, want false (inside the gap)", probe)
			}
		}
	})

	t.Run("DirtyRunOverflow", func(t *testing.T) {
		b := ewah.New()
		const dirtyWords = (1 << 15) + 10 // > maxDirtyCount (32767)
		for w := 0; w < dirtyWords; w++ {
			// Alternate bit within each 32-bit block so every block is a
			// genuine literal/dirty word, never a clean run.
			x := uint64(w)*32 + uint64(w%32)
			b.Add(x)
		}
		if b.Cardinality() != uint64(dirtyWords) {
			t.Errorf("Cardinality() = %d, want %d", b.Cardinality(), dirtyWords)
		}
		for w := 0; w < dirtyWords; w++ {
			x := uint64(w)*32 + uint64(w%32)
			if !b.Contains(x) {
				t.Errorf("Contains(%d) = false, want true (word %d)", x, w)
			}
		}
	})
}

// TestEWAHBitmap_RankMaskAtTopBit regression-tests the bit-mask computation
// in Rank for targetBitIdx=31 (the top bit of a 32-bit word): (1<<32)-1 must
// evaluate to 0xFFFFFFFF under Go's defined "shift count >= width yields 0"
// semantics for unsigned shifts, not panic or silently mask to 0.
func TestEWAHBitmap_RankMaskAtTopBit(t *testing.T) {
	b := ewah.New()
	for i := uint64(0); i < 32; i++ {
		b.Add(i) // fills block 0 entirely: a literal word, all bits set
	}
	if got, want := b.Rank(31), uint64(32); got != want {
		t.Errorf("Rank(31) = %d, want %d (all 32 bits of the word)", got, want)
	}
}
