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

// BenchmarkAdd benchmarks the performance of inserting items into the bitmap.
func BenchmarkAdd(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}

	// Sequential addition
	for _, impl := range implementations {
		b.Run(fmt.Sprintf("%s/Sequential", impl), func(b *testing.B) {
			bm := newBitmap(impl)
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				bm.Add(uint64(i))
			}
		})
	}

	// Random addition (scattered range up to 10M)
	for _, impl := range implementations {
		b.Run(fmt.Sprintf("%s/Random", impl), func(b *testing.B) {
			bm := newBitmap(impl)
			// Pre-generate random keys to avoid benchmarking rand.Uint64()
			rng := rand.New(rand.NewSource(42))
			keys := make([]uint64, 100000)
			for i := range keys {
				keys[i] = rng.Uint64() % 10000000
			}

			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				// Use modulo to loop over pre-generated keys
				bm.Add(keys[i%len(keys)])
			}
		})
	}
}

// BenchmarkContains benchmarks point queries on populated bitmaps.
func BenchmarkContains(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}
	size := uint64(50000)

	for _, impl := range implementations {
		bm := newBitmap(impl)
		for i := uint64(0); i < size; i++ {
			if i%2 == 0 {
				bm.Add(i)
			}
		}

		b.Run(impl, func(b *testing.B) {
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				// Query both present and absent elements
				bm.Contains(uint64(i) % (size * 2))
			}
		})
	}
}

// BenchmarkUnion benchmarks the bitwise Union operation.
func BenchmarkUnion(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}
	size := uint64(20000)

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

		b.Run(impl, func(b *testing.B) {
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				_ = bm1.Union(bm2)
			}
		})
	}
}

// BenchmarkIntersection benchmarks the bitwise Intersection operation.
func BenchmarkIntersection(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}
	size := uint64(20000)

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

		b.Run(impl, func(b *testing.B) {
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				_ = bm1.Intersection(bm2)
			}
		})
	}
}

// BenchmarkRank benchmarks the Rank operation (elements <= x).
func BenchmarkRank(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}
	size := uint64(50000)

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

		b.Run(impl, func(b *testing.B) {
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				_ = rs.Rank(uint64(i) % (size * 2))
			}
		})

		// Benchmark best bitvector rank indexes if supported
		if exporter, ok := bm.(interface{ Bitvector() bitvector.Bitvector }); ok {
			bv := exporter.Bitvector()
			r9 := rank9.New(bv)
			b.Run(fmt.Sprintf("%s/BV_Rank9", impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					_ = r9.Rank(uint64(i) % (size * 2))
				}
			})

			il := interleaved.New(bv)
			b.Run(fmt.Sprintf("%s/BV_Interleaved", impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					_ = il.Rank(uint64(i) % (size * 2))
				}
			})
		}
	}
}

// BenchmarkSelect benchmarks the Select operation (k-th smallest element).
func BenchmarkSelect(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}
	size := uint64(50000)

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

		b.Run(impl, func(b *testing.B) {
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				k := uint64(i)%card + 1
				_, _ = rs.Select(k)
			}
		})

		// Benchmark best bitvector select indexes if supported
		if exporter, ok := bm.(interface{ Bitvector() bitvector.Bitvector }); ok {
			bv := exporter.Bitvector()
			cl := clark.New(bv)
			b.Run(fmt.Sprintf("%s/BV_Clark", impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					k := uint64(i)%card + 1
					_ = cl.Select(k)
				}
			})

			rr := rrr.New(bv)
			b.Run(fmt.Sprintf("%s/BV_RRR", impl), func(b *testing.B) {
				b.ResetTimer()
				p := pmu.Start()
				defer p.Stop(b)
				for i := 0; i < b.N; i++ {
					k := uint64(i)%card + 1
					_ = rr.Select(k)
				}
			})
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

// BenchmarkForEach benchmarks the ForEach operation.
func BenchmarkForEach(b *testing.B) {
	implementations := []string{"Dense", "Sparse", "WAH", "EWAH", "Roaring"}
	size := uint64(50000)

	for _, impl := range implementations {
		bm := newBitmap(impl)
		for i := uint64(0); i < size; i++ {
			if i%2 == 0 {
				bm.Add(i)
			}
		}

		b.Run(impl, func(b *testing.B) {
			b.ResetTimer()
			p := pmu.Start()
			defer p.Stop(b)
			for i := 0; i < b.N; i++ {
				var count uint64
				bm.ForEach(func(x uint64) {
					count++
				})
			}
		})
	}
}

