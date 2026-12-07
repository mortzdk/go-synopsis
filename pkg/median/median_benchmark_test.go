//
// median_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package median

import (
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/pmu"
	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func benchmarkMedian(b *testing.B, m median, size uint64) {
	data := make([]int64, size)
	for i := 0; i < len(data); i++ {
		data[i] = int64(i)
	}

	// Pre-shuffle once to create the input dataset
	src := mwc.New(1337)
	baseData := make([]int64, size)
	copy(baseData, data)
	urand.Shuffle(src, baseData)

	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		b.StopTimer()
		// algorithms are in-place, so we MUST copy the randomized data every time.
		// copy() is much faster than Shuffle().
		copy(data, baseData)
		b.StartTimer()
		m(data)
	}
	p.Stop(b)
}

func BenchmarkMedian_size_1024(b *testing.B) {
	benchmarkMedian(b, Median[int64], 1024)
}

func BenchmarkWirth_size_1024(b *testing.B) {
	benchmarkMedian(b, Wirth[int64], 1024)
}

func BenchmarkQS_size_1024(b *testing.B) {
	benchmarkMedian(b, QS[int64], 1024)
}

func BenchmarkSort_size_1024(b *testing.B) {
	benchmarkMedian(b, Sort[int64], 1024)
}

func BenchmarkMedianRQS_size_1024(b *testing.B) {
	benchmarkMedian(b, RandomizedQS[int64], 1024)
}

func BenchmarkFloydRivest_size_1024(b *testing.B) {
	benchmarkMedian(b, FloydRivest[int64], 1024)
}

func BenchmarkMedianOfMedians_size_1024(b *testing.B) {
	benchmarkMedian(b, MedianOfMedians[int64], 1024)
}

func BenchmarkMedian_size_131072(b *testing.B) {
	benchmarkMedian(b, Median[int64], 1024*128)
}

func BenchmarkWirth_size_131072(b *testing.B) {
	benchmarkMedian(b, Wirth[int64], 1024*128)
}

func BenchmarkQS_size_131072(b *testing.B) {
	benchmarkMedian(b, QS[int64], 1024*128)
}

func BenchmarkSort_size_131072(b *testing.B) {
	benchmarkMedian(b, Sort[int64], 1024*128)
}

func BenchmarkMedianRQS_size_131072(b *testing.B) {
	benchmarkMedian(b, RandomizedQS[int64], 1024*128)
}

func BenchmarkFloydRivest_size_131072(b *testing.B) {
	benchmarkMedian(b, FloydRivest[int64], 1024*128)
}

func BenchmarkMedianOfMedians_size_131072(b *testing.B) {
	benchmarkMedian(b, MedianOfMedians[int64], 1024*128)
}

// benchmarkMedianAdversarial feeds an already-sorted (ascending) dataset
// directly, instead of benchmarkMedian's shuffled one. In practice this
// input is not, by itself, a proven worst case for Median/QS/Wirth/
// FloydRivest's middle-element/median-of-three/sampling pivots (measured:
// they are all faster here than on random data, not slower - a true
// per-algorithm adversarial construction would need to be tailored to each
// pivot strategy individually). This benchmark is kept as a structured,
// reproducible comparison point alongside the random-data benchmarks above,
// not as evidence of a worst-case bound for any specific algorithm;
// MedianOfMedians' O(n) worst-case guarantee rests on the cited paper's
// proof (see its doc comment), not on this benchmark.
func benchmarkMedianAdversarial(b *testing.B, m median, size uint64) {
	baseData := make([]int64, size)
	for i := range baseData {
		baseData[i] = int64(i)
	}
	data := make([]int64, size)

	b.ResetTimer()
	p := pmu.Start()
	for i := 0; b.Loop(); i++ {
		b.StopTimer()
		copy(data, baseData)
		b.StartTimer()
		m(data)
	}
	p.Stop(b)
}

func BenchmarkMedian_size_131072_sorted(b *testing.B) {
	benchmarkMedianAdversarial(b, Median[int64], 1024*128)
}

func BenchmarkQS_size_131072_sorted(b *testing.B) {
	benchmarkMedianAdversarial(b, QS[int64], 1024*128)
}

func BenchmarkWirth_size_131072_sorted(b *testing.B) {
	benchmarkMedianAdversarial(b, Wirth[int64], 1024*128)
}

func BenchmarkFloydRivest_size_131072_sorted(b *testing.B) {
	benchmarkMedianAdversarial(b, FloydRivest[int64], 1024*128)
}

func BenchmarkMedianOfMedians_size_131072_sorted(b *testing.B) {
	benchmarkMedianAdversarial(b, MedianOfMedians[int64], 1024*128)
}
