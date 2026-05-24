//
// median_benchmark_test.go
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package median

import (
	"testing"
)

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
