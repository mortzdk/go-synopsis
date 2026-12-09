//
// bitmap_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package bitmap_test

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/bitmap"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/dense"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/ewah"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/roaring"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/sparse"
	"github.com/mortzdk/go-synopsis/pkg/bitmap/wah"
	"github.com/mortzdk/go-synopsis/pkg/bitvector"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/clark"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/rrr"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/interleaved"
	"github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
	"github.com/mortzdk/go-synopsis/pkg/pmu"
)

// sizes is the population-size sweep shared by every general-purpose
// benchmark below (Add, Contains, Union, Intersection, Rank, Select,
// ForEach), matching the sweep used elsewhere in this repo (e.g.
// pkg/sampling/solitaire's BenchmarkLargeDistributions) so each operation's
// cost and Space can be compared across N instead of at one arbitrary,
// fixed size. BenchmarkUnionLarge/BenchmarkIntersectionLarge below are a
// deliberately separate, single-size (2M-bit universe) demonstration of
// WAH/EWAH's compressed-domain merge behavior and are not part of this
// sweep; see their own doc comments.
var sizes = []uint64{10000, 100000, 1000000}

func newBitmap(name string) bitmap.Bitmap {
	switch name {
	case "Dense":
		return dense.New()
	case "Sparse":
		return sparse.New()
	case "WAH":
		return wah.New()
	case "EWAH":
		return ewah.New()
	case "Roaring":
		return roaring.New()
	default:
		panic("unknown bitmap type: " + name)
	}
}

// BenchmarkAdd benchmarks the performance of inserting items into the
// bitmap, at each size in the sweep. Each sub-benchmark pre-fills the
// bitmap to size items first (untimed), then times b.N further inserts
// starting past that point - this measures Add's cost once the structure
// already holds size items, which is the realistic case for every size but
// the smallest, rather than only ever measuring Add into an empty
// structure. Space is reported for the bitmap as left after the sweep
// point's pre-fill plus whatever the timed loop added.
func BenchmarkAdd(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}

	for _, size := range sizes {
		// Sequential addition
		for _, impl := range implementations {
			b.Run(fmt.Sprintf("N%d/%s/Sequential", size, impl), func(b *testing.B) {
				bm := newBitmap(impl)
				for i := uint64(0); i < size; i++ {
					bm.Add(i)
				}

				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					bm.Add(size + uint64(i))
				}
				b.StopTimer()
				b.ReportMetric(float64(bm.Space()), "Space")
			})
		}

		// Random addition (scattered over a 10x-size universe)
		for _, impl := range implementations {
			b.Run(fmt.Sprintf("N%d/%s/Random", size, impl), func(b *testing.B) {
				bm := newBitmap(impl)
				// Pre-generate random keys to avoid benchmarking rand.Uint64()
				rng := rand.New(rand.NewSource(42))
				universe := size * 10

				prefill := make([]uint64, size)
				for i := range prefill {
					prefill[i] = rng.Uint64() % universe
				}
				for _, k := range prefill {
					bm.Add(k)
				}

				keys := make([]uint64, 100000)
				for i := range keys {
					keys[i] = rng.Uint64() % universe
				}

				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					// Use modulo to loop over pre-generated keys
					bm.Add(keys[i%len(keys)])
				}
				b.StopTimer()
				b.ReportMetric(float64(bm.Space()), "Space")
			})
		}
	}
}

// BenchmarkContains benchmarks point queries on populated bitmaps, at each
// size in the sweep.
func BenchmarkContains(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}

	for _, size := range sizes {
		for _, impl := range implementations {
			bm := newBitmap(impl)
			for i := uint64(0); i < size; i++ {
				if i%2 == 0 {
					bm.Add(i)
				}
			}

			b.Run(fmt.Sprintf("N%d/%s", size, impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					// Query both present and absent elements
					bm.Contains(uint64(i) % (size * 2))
				}
				b.ReportMetric(float64(bm.Space()), "Space")
			})
		}
	}
}

// BenchmarkUnion benchmarks the bitwise Union operation, at each size in
// the sweep.
func BenchmarkUnion(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}

	for _, size := range sizes {
		for _, impl := range implementations {
			bm1 := newBitmap(impl)
			bm2 := newBitmap(impl)
			for i := uint64(0); i < size; i++ {
				if i%2 == 0 {
					bm1.Add(i)
				}
				if i%3 == 0 {
					bm2.Add(i)
				}
			}

			b.Run(fmt.Sprintf("N%d/%s", size, impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					_ = bm1.Union(bm2)
				}
				b.ReportMetric(float64(bm1.Space()), "Space")
			})
		}
	}
}

// fillLargeDist populates bm with either a sparse distribution (built via
// Add, at the given stride - each operand uses a slightly different stride
// so the two inputs are not bit-for-bit identical) or a dense, single-run
// distribution (all n bits set). The dense case is built via Compress on a
// solid all-ones byte buffer rather than n sequential Add calls: Add only
// ever appends literal words (it never promotes a completed all-1 block
// into a fill word - only the bulk Compress path does that detection), so
// building a "long solid run" by looping Add would actually produce one
// literal word per block, defeating the point of this benchmark. Compress
// is the established bulk-encode path (same one Add/Decompress's own round
// trip tests exercise), and its one-time cost here happens during setup,
// outside the timed loop.
func fillLargeDist(bm bitmap.Bitmap, n uint64, stride uint64) {
	if stride == 0 {
		data := make([]byte, (n+7)/8)
		for i := range data {
			data[i] = 0xFF
		}
		switch v := bm.(type) {
		case *wah.WAHBitmap:
			v.Compress(data, n)
		case *ewah.EWAHBitmap:
			v.Compress(data, n)
		default:
			for i := uint64(0); i < n; i++ {
				bm.Add(i)
			}
		}
		return
	}
	for i := uint64(0); i < n; i += stride {
		bm.Add(i)
	}
}

// BenchmarkUnionLarge demonstrates that WAH's and EWAH's compressed-domain
// Union (mergeWAH/mergeEWAH, dispatched automatically when both operands
// share the same concrete type) scales with the number of runs rather than
// the universe size. Unlike BenchmarkUnion above (a sweep over modest,
// moderately dense universes), this uses a fixed 2M-bit universe with very
// sparse and very dense (long clean/fill-run) distributions - exactly the
// shape of input the old decompress-then-recompress Union scaled
// O(universe size) on, and the new fast path instead completes in time
// proportional to the handful of runs each operand actually has. This is a
// distinct, single-size demonstration, not part of the general sizes sweep.
func BenchmarkUnionLarge(b *testing.B) {
	implementations := []string{"WAH", "EWAH"}
	size := uint64(2000000)

	distributions := []struct {
		name   string
		stride uint64 // 0 means "every bit" (one long solid run)
	}{
		{"Sparse", 10007},
		{"Dense", 0},
	}

	for _, impl := range implementations {
		for _, dist := range distributions {
			bm1 := newBitmap(impl)
			bm2 := newBitmap(impl)
			fillLargeDist(bm1, size, dist.stride)
			if dist.stride == 0 {
				fillLargeDist(bm2, size, 0)
			} else {
				fillLargeDist(bm2, size, dist.stride+5003)
			}

			b.Run(fmt.Sprintf("%s/%s", impl, dist.name), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					_ = bm1.Union(bm2)
				}
				b.ReportMetric(float64(bm1.Space()), "Space")
			})
		}
	}
}

// BenchmarkIntersectionLarge is BenchmarkUnionLarge's Intersection
// counterpart; see its doc comment.
func BenchmarkIntersectionLarge(b *testing.B) {
	implementations := []string{"WAH", "EWAH"}
	size := uint64(2000000)

	distributions := []struct {
		name   string
		stride uint64 // 0 means "every bit" (one long solid run)
	}{
		{"Sparse", 10007},
		{"Dense", 0},
	}

	for _, impl := range implementations {
		for _, dist := range distributions {
			bm1 := newBitmap(impl)
			bm2 := newBitmap(impl)
			fillLargeDist(bm1, size, dist.stride)
			if dist.stride == 0 {
				fillLargeDist(bm2, size, 0)
			} else {
				fillLargeDist(bm2, size, dist.stride+5003)
			}

			b.Run(fmt.Sprintf("%s/%s", impl, dist.name), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					_ = bm1.Intersection(bm2)
				}
				b.ReportMetric(float64(bm1.Space()), "Space")
			})
		}
	}
}

// BenchmarkIntersection benchmarks the bitwise Intersection operation, at
// each size in the sweep.
func BenchmarkIntersection(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}

	for _, size := range sizes {
		for _, impl := range implementations {
			bm1 := newBitmap(impl)
			bm2 := newBitmap(impl)
			for i := uint64(0); i < size; i++ {
				if i%2 == 0 {
					bm1.Add(i)
				}
				if i%3 == 0 {
					bm2.Add(i)
				}
			}

			b.Run(fmt.Sprintf("N%d/%s", size, impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					_ = bm1.Intersection(bm2)
				}
				b.ReportMetric(float64(bm1.Space()), "Space")
			})
		}
	}
}

// BenchmarkRank benchmarks the Rank operation (elements <= x), at each size
// in the sweep.
func BenchmarkRank(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}

	for _, size := range sizes {
		for _, impl := range implementations {
			bm := newBitmap(impl)
			for i := uint64(0); i < size; i++ {
				if i%2 == 0 {
					bm.Add(i)
				}
			}
			rs, ok := bm.(bitmap.RankSelectBitmap)
			if !ok {
				b.Skipf("%s does not implement RankSelectBitmap", impl)
			}

			b.Run(fmt.Sprintf("N%d/%s", size, impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					_ = rs.Rank(uint64(i) % (size * 2))
				}
				b.ReportMetric(float64(bm.Space()), "Space")
			})

			// Benchmark best bitvector rank indexes if supported
			if exporter, ok := bm.(interface{ Bitvector() bitvector.Bitvector }); ok {
				bv := exporter.Bitvector()
				r9 := rank9.New(bv)
				b.Run(fmt.Sprintf("N%d/%s/BV_Rank9", size, impl), func(b *testing.B) {
					b.ResetTimer()
					p := pmu.Start()
					defer p.Stop(b)
					for i := 0; i < b.N; i++ {
						_ = r9.Rank(uint64(i) % (size * 2))
					}
					b.ReportMetric(float64(r9.Space()), "Space")
				})

				il := interleaved.New(bv)
				b.Run(fmt.Sprintf("N%d/%s/BV_Interleaved", size, impl), func(b *testing.B) {
					b.ResetTimer()
					p := pmu.Start()
					defer p.Stop(b)
					for i := 0; i < b.N; i++ {
						_ = il.Rank(uint64(i) % (size * 2))
					}
					b.ReportMetric(float64(il.Space()), "Space")
				})
			}
		}
	}
}

// BenchmarkSelect benchmarks the Select operation (k-th smallest element),
// at each size in the sweep.
func BenchmarkSelect(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}

	for _, size := range sizes {
		for _, impl := range implementations {
			bm := newBitmap(impl)
			for i := uint64(0); i < size; i++ {
				if i%2 == 0 {
					bm.Add(i)
				}
			}
			rs, ok := bm.(bitmap.RankSelectBitmap)
			if !ok {
				b.Skipf("%s does not implement RankSelectBitmap", impl)
			}

			card := rs.Cardinality()

			b.Run(fmt.Sprintf("N%d/%s", size, impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					k := uint64(i)%card + 1
					_, _ = rs.Select(k)
				}
				b.ReportMetric(float64(bm.Space()), "Space")
			})

			// Benchmark best bitvector select indexes if supported
			if exporter, ok := bm.(interface{ Bitvector() bitvector.Bitvector }); ok {
				bv := exporter.Bitvector()
				cl := clark.New(bv)
				b.Run(fmt.Sprintf("N%d/%s/BV_Clark", size, impl), func(b *testing.B) {
					b.ResetTimer()
					p := pmu.Start()
					defer p.Stop(b)
					for i := 0; i < b.N; i++ {
						k := uint64(i)%card + 1
						_ = cl.Select(k)
					}
					b.ReportMetric(float64(cl.Space()), "Space")
				})

				rr := rrr.New(bv)
				b.Run(fmt.Sprintf("N%d/%s/BV_RRR", size, impl), func(b *testing.B) {
					b.ResetTimer()
					p := pmu.Start()
					defer p.Stop(b)
					for i := 0; i < b.N; i++ {
						k := uint64(i)%card + 1
						_ = rr.Select(k)
					}
					b.ReportMetric(float64(rr.Space()), "Space")
				})
			}
		}
	}
}

// TestPrintSpaceUsage generates a space usage report for the bitmaps under different distributions.
func TestPrintSpaceUsage(t *testing.T) {
	distributions := []struct {
		name string
		fill func(b bitmap.Bitmap)
	}{
		{
			name: "Dense (Contiguous 10K)",
			fill: func(b bitmap.Bitmap) {
				for i := uint64(0); i < 10000; i++ {
					b.Add(i)
				}
			},
		},
		{
			name: "Sparse Scattered (1K entries over 1M range)",
			fill: func(b bitmap.Bitmap) {
				rng := rand.New(rand.NewSource(42))
				for i := 0; i < 1000; i++ {
					b.Add(rng.Uint64() % 1000000)
				}
			},
		},
		{
			name: "Periodic/Structured (every 10th element up to 100K)",
			fill: func(b bitmap.Bitmap) {
				for i := uint64(0); i < 100000; i += 10 {
					b.Add(i)
				}
			},
		},
	}

	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}

	fmt.Println("\n=======================================================")
	fmt.Println("             BITMAP SPACE USAGE COMPARISON             ")
	fmt.Println("=======================================================")
	for _, dist := range distributions {
		fmt.Printf("Distribution: %s\n", dist.name)
		fmt.Printf("%-15s | %-12s | %-12s\n", "Implementation", "Cardinality", "Space (bytes)")
		fmt.Println("-------------------------------------------------------")
		for _, impl := range implementations {
			bm := newBitmap(impl)
			dist.fill(bm)
			fmt.Printf("%-15s | %-12d | %-12d\n", impl, bm.Cardinality(), bm.Space())
		}
	}
}

// BenchmarkForEach benchmarks the ForEach operation, at each size in the
// sweep.
func BenchmarkForEach(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}

	for _, size := range sizes {
		for _, impl := range implementations {
			bm := newBitmap(impl)
			for i := uint64(0); i < size; i++ {
				if i%2 == 0 {
					bm.Add(i)
				}
			}

			b.Run(fmt.Sprintf("N%d/%s", size, impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					var count uint64
					bm.ForEach(func(x uint64) {
						count++
					})
				}
				b.ReportMetric(float64(bm.Space()), "Space")
			})
		}
	}
}
