//
// select9_threshold_bench_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package bselect9

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

// BenchmarkSelect9ThresholdSweep is the empirical justification for the
// default value of secondaryWordSpanThreshold (see its doc comment). It
// rebuilds the same sparse bitmap for each candidate threshold and reports
// Select's per-call cost and the structure's Space() overhead, so a later
// change to the threshold (or to the secondary-index encoding entirely,
// e.g. the paper's full six-tier scheme) can be compared against these
// numbers on an apples-to-apples basis.
func BenchmarkSelect9ThresholdSweep(b *testing.B) {
	candidates := []uint64{8, 16, 32, 64}

	orig := secondaryWordSpanThreshold
	defer func() { secondaryWordSpanThreshold = orig }()

	const size = uint64(20_000_000)
	// A block of step=512 ones at density d spans roughly 512/(64*d) = 8/d
	// words, so these densities straddle the 8-64 word candidate range
	// (as opposed to the very sparse 0.01%-0.1% tiers used elsewhere, which
	// are so sparse every candidate threshold triggers the secondary index
	// identically and so cannot distinguish between them).
	densities := []float64{0.5, 0.25, 0.15, 0.1}

	for _, density := range densities {
		for _, threshold := range candidates {
			secondaryWordSpanThreshold = threshold

			r := rand.New(rand.NewSource(7))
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

			s := New(bv)

			b.Run(fmt.Sprintf("density=%g/threshold=%d", density, threshold), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					b.StopTimer()
					target := uint64(i%len(ones)) + 1
					b.StartTimer()
					_ = s.Select(target)
				}
				b.ReportMetric(float64(s.Space()), "Space")
				b.ReportMetric(float64(s.secondaryIndexedBlockCount()), "SparseBlocks")
			})
		}
	}
}
