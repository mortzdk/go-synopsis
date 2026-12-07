//
// wah_rankselect_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package wah_test

import (
	"math/rand"
	"sort"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap/wah"
)

// TestWAHBitmap_RankSelectRandomized brute-force checks Rank and Select
// against an independently generated sorted ground truth, across several
// randomized sizes/densities/seeds - unlike the single fixed 4-element
// example in pkg/bitmap/bitmap_test.go's TestBitmap_RankSelect, this can
// catch a bug that only manifests on specific bit patterns (e.g. a literal
// vs. fill-word boundary, or a long run of 0-fill/1-fill words).
func TestWAHBitmap_RankSelectRandomized(t *testing.T) {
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
		b := wah.New()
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
