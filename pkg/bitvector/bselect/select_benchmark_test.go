//
// select_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package bselect_test

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/binarysearch"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/broadword"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/clark"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/naivepopcount"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/rrr"
	bselect9 "github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/select9"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/sparse"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
)

// sizes is the bit-length sweep shared by BenchmarkSelectImplementations,
// matching the sweep used elsewhere in this repo (e.g.
// pkg/sampling/solitaire's BenchmarkLargeDistributions) so each select
// index's cost and Space can be compared across N instead of at one fixed
// size. BenchmarkSelect9DensitySweep/BenchmarkSelect9TierComparisonDensitySweep
// below are a deliberately separate, single-size (20M-bit universe) density
// sweep for a specific prior investigation and are not part of this sweep;
// see their own doc comments.
var sizes = []uint64{10000, 100000, 1000000}

func BenchmarkSelectImplementations(b *testing.B) {
	for _, size := range sizes {
		r := rand.New(rand.NewSource(42))
		bv := wordvector.New(size)
		var ones []uint64
		for i := uint64(0); i < size; i++ {
			if r.Float64() < 0.1 {
				bv.SetUint8(i, 1, 1)
				ones = append(ones, i+1)
			}
		}

		implementations := []struct {
			name string
			s    bselect.Select
		}{
			{"RRR", rrr.New(bv)},
			{"Clark", clark.New(bv)},
			{"BinarySearch", binarysearch.New(bv)},
			{"Select9", bselect9.New(bv)},
			{"Sparse", sparse.New(bv)},
			{"NaivePopcount", naivepopcount.New(bv)},
			{"Broadword", broadword.New(bv)},
		}

		for _, impl := range implementations {
			b.Run(fmt.Sprintf("%s/size_%d", impl.name, size), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					b.StopTimer()
					target := uint64(i%len(ones)) + 1
					b.StartTimer()
					_ = impl.s.Select(target)
				}
				b.ReportMetric(float64(impl.s.Space()), "Space")
			})
		}
	}
}

// BenchmarkSelect9DensitySweep is the proof that Select9's secondary index
// (pkg/bitvector/bselect/select9/select9.go) bounds Select's worst-case
// cost independent of bitmap density, rather than scaling roughly linearly
// in 1/density as the pre-existing linear-scan-only implementation did.
//
// It reproduces the density sweep that originally exposed the gap: a large
// bit array (20M bits, big enough that the effect is unambiguous) at
// decreasing one-densities, timing Select directly and reporting both the
// per-call cost and Space() overhead at each density. Re-run this benchmark
// (`go test ./pkg/bitvector/bselect/... -bench BenchmarkSelect9DensitySweep
// -benchtime 20000x -run ^$`) after any future change to the secondary
// index (e.g. swapping in the paper's full six-tier encoding) for an
// apples-to-apples comparison against the numbers recorded for this fix.
func BenchmarkSelect9DensitySweep(b *testing.B) {
	const size = uint64(20_000_000)
	densities := []float64{0.10, 0.01, 0.001, 0.0001}

	for _, density := range densities {
		r := rand.New(rand.NewSource(42))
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

		s := bselect9.New(bv)

		b.Run(fmt.Sprintf("density=%g", density), func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				target := uint64(i%len(ones)) + 1
				b.StartTimer()
				_ = s.Select(target)
			}
			b.ReportMetric(float64(s.Space()), "Space")
			b.ReportMetric(float64(s.Space())/float64(bv.Bytes()), "SpaceOverBitmapBytes")
		})
	}
}

// BenchmarkSelect9TierComparisonDensitySweep is the side-by-side proof for
// comparing Select9's already-merged, simplified two-tier secondary index
// against Select9Six's full six-tier adaptation of the paper's actual
// select9 construction (pkg/bitvector/bselect/select9/select9six.go).
//
// It reuses BenchmarkSelect9DensitySweep's exact structure (same 20M-bit
// universe, same density sweep, same per-call timing and Space()/
// SpaceOverBitmapBytes metrics) but builds both variants from the *same*
// underlying bitmap at each density and benchmarks them as sibling
// sub-benchmarks (.../TwoTier and .../SixTier), so the two numbers at each
// density are directly comparable, not separately-run approximations.
//
// Run with:
//
//	go test ./pkg/bitvector/bselect/... -bench BenchmarkSelect9TierComparisonDensitySweep -benchtime 20000x -run ^$
func BenchmarkSelect9TierComparisonDensitySweep(b *testing.B) {
	const size = uint64(20_000_000)
	densities := []float64{0.10, 0.01, 0.001, 0.0001}

	for _, density := range densities {
		r := rand.New(rand.NewSource(42))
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

		variants := []struct {
			name string
			sel  bselect.Select
		}{
			{"TwoTier", bselect9.New(bv)},
			{"SixTier", bselect9.NewSix(bv)},
		}

		for _, variant := range variants {
			b.Run(fmt.Sprintf("density=%g/%s", density, variant.name), func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					b.StopTimer()
					target := uint64(i%len(ones)) + 1
					b.StartTimer()
					_ = variant.sel.Select(target)
				}
				b.ReportMetric(float64(variant.sel.Space()), "Space")
				b.ReportMetric(float64(variant.sel.Space())/float64(bv.Bytes()), "SpaceOverBitmapBytes")
			})
		}
	}
}
