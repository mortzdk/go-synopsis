//
// rank_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package rank_test

import (
	"fmt"
	"math/rand"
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
	"github.com/mortzdk/go-synopsis/pkg/pmu"
)

// sizes is the bit-length sweep shared by this package's benchmarks,
// matching the sweep used elsewhere in this repo (e.g.
// pkg/sampling/solitaire's BenchmarkLargeDistributions) so each rank
// index's cost and Space can be compared across N instead of at one fixed
// size.
var sizes = []uint64{10000, 100000, 1000000}

func BenchmarkRank(b *testing.B) {
	for _, size := range sizes {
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
			b.Run(fmt.Sprintf("%s/size_%d", impl.name, size), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					b.StopTimer()
					// Random query
					query := uint64(rand.Intn(int(size)))
					b.StartTimer()
					_ = impl.r.Rank(query)
				}
				b.ReportMetric(float64(impl.r.Space()), "Space")
			})
		}
	}
}
