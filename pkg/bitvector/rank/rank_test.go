//
// rank_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package rank_test

import (
	"math/rand"
	"strconv"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/classic"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/ef"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/interleaved"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/naivepopcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/popcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/poppy"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rrr"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

func TestRankImplementations(t *testing.T) {
	sizes := []uint64{64, 128, 1024, 4096, 10000}

	for _, size := range sizes {
		// Create a random bitvector
		bv := wordvector.New(size)
		r := rand.New(rand.NewSource(42))
		for i := uint64(0); i < size; i += 64 {
			width := uint64(64)
			if i+width > size {
				width = size - i
			}
			val := r.Uint64()
			if width < 64 {
				val &= (uint64(1) << width) - 1
			}
			_, _ = bv.SetUint64(i, width, val)
		}

		implementations := []struct {
			name string
			r    rank.Rank
		}{
			{"NaivePopcount", naivepopcount.New(bv)},
			{"Classic", classic.New(bv)},
			{"Popcount", popcount.New(bv)},
			{"Rank9", rank9.New(bv)},
			{"RRR", rrr.New(bv)},
			{"Interleaved", interleaved.New(bv)},
			{"Poppy", poppy.New(bv)},
			{"EF", ef.New(bv)},
		}

		for _, impl := range implementations {
			t.Run(impl.name+"_"+string(rune(size)), func(t *testing.T) {
				for i := uint64(0); i <= size; i++ {
					expected, _ := bv.OnesInRange(0, i)
					got := impl.r.Rank(i)
					if got != expected {
						t.Errorf("%s: size %d, Rank(%d) expected %d, got %d", impl.name, size, i, expected, got)
					}
				}
			})
		}
	}
}

func BenchmarkRank(b *testing.B) {
	size := uint64(1000000)
	bv := wordvector.New(size)
	r := rand.New(rand.NewSource(42))
	for i := uint64(0); i < size; i += 64 {
		_, _ = bv.SetUint64(i, 64, r.Uint64())
	}

	implementations := []struct {
		name string
		r    rank.Rank
	}{
		{"NaivePopcount", naivepopcount.New(bv)},
		{"Classic", classic.New(bv)},
		{"Popcount", popcount.New(bv)},
		{"Rank9", rank9.New(bv)},
		{"RRR", rrr.New(bv)},
		{"Interleaved", interleaved.New(bv)},
		{"Poppy", poppy.New(bv)},
		{"EF", ef.New(bv)},
	}

	for _, impl := range implementations {
		space := impl.r.Space()
		b.Run(impl.name+"/space_"+strconv.FormatUint(space, 10), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// Random query
				query := uint64(rand.Intn(int(size)))
				_ = impl.r.Rank(query)
			}
		})
	}
}
