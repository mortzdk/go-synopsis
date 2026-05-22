//
// rank_factory_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package rank

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestRankFactories(t *testing.T) {
	bv := wordvector.New(64)
	bv.SetUint8(10, 1, 1) // Bit 10 is set (1-based index 11)

	factories := []struct {
		name string
		f    Factory
	}{
		{"Classic", NewClassic},
		{"EF", NewEF},
		{"Interleaved", NewInterleaved},
		{"NaivePopcount", NewNaivePopcount},
		{"Popcount", NewPopcount},
		{"Poppy", NewPoppy},
		{"Rank9", NewRank9},
		{"RRR", NewRRR},
	}

	for _, f := range factories {
		t.Run(f.name, func(t *testing.T) {
			r := f.f(bv)
			if r == nil {
				t.Fatalf("%s factory returned nil", f.name)
			}

			// Rank(10) should be 0 (bits 0..9 are zero)
			if got := r.Rank(10); got != 0 {
				t.Errorf("%s: Rank(10) expected 0, got %d", f.name, got)
			}

			// Rank(11) should be 1 (bit 10 is set)
			if got := r.Rank(11); got != 1 {
				t.Errorf("%s: Rank(11) expected 1, got %d", f.name, got)
			}

			// Space should be non-zero for most implementations, but at least shouldn't panic
			_ = r.Space()
		})
	}
}
