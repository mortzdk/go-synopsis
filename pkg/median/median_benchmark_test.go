//
// median_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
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
