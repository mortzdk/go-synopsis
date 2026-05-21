//
// median_test.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package median

import (
	"math/rand"
	"testing"
)

type median func([]int64) int64

func testMedianOf1(t *testing.T, m median) {
	var (
		A = [1]int64{
			3543,
		}
	)

	med := m(A[:])
	if med != 3543 {
		t.Error(
			"for",
			"median",
			"expected",
			3543,
			"got",
			med,
		)
		return
	}
}

func testMedianOf2(t *testing.T, m median) {
	var (
		A = [2]int64{
			3543,
			384,
		}
	)

	med := m(A[:])
	if med != 3543 {
		t.Error(
			"for",
			"median",
			"expected",
			3543,
			"got",
			med,
		)
		return
	}
}

func testMedianOf24(t *testing.T, m median) {
	var (
		A = [24]int64{
			3543,
			7932,
			8234,
			48,
			58,
			238,
			732,
			10038,
			78923,
			394,
			39408,
			23482304,
			3924820,
			23498,
			23948203,
			8905,
			904840,
			348392,
			34,
			32,
			1,
			9343,
			3248,
			837,
		}
	)

	shuffle(A[:])

	med := m(A[:])
	if med != 8234 {
		t.Error(
			"for",
			"median",
			"expected",
			8234,
			"got",
			med,
		)
		return
	}
}

func testMedianOf25(t *testing.T, m median) {
	var (
		A = [25]int64{
			3543,
			7932,
			8234,
			48,
			58,
			238,
			732,
			10038,
			78923,
			78,
			394,
			39408,
			23482304,
			3924820,
			23498,
			23948203,
			8905,
			904840,
			348392,
			34,
			32,
			1,
			9343,
			3248,
			837,
		}
	)

	med := m(A[:])
	if med != 7932 {
		t.Error(
			"for",
			"median",
			"expected",
			7932,
			"got",
			med,
		)
		return
	}
}

func shuffle(a []int64) {
	for i := range a {
		j := rand.Intn(i + 1)
		a[i], a[j] = a[j], a[i]
	}
}

func benchmarkMedian(b *testing.B, m median, size uint64) {
	var (
		A = make([]int64, size)
	)

	for i := 0; i < len(A); i++ {
		A[i] = int64(i)
	}

	for b.Loop() {
		b.StopTimer()
		shuffle(A[:])
		b.StartTimer()
		m(A[:])
	}
}

func TestMedianOf1(t *testing.T) {
	testMedianOf1(t, Median)
	testMedianOf1(t, MedianWirth)
	testMedianOf1(t, MedianQS)
	testMedianOf1(t, MedianSort)
	testMedianOf1(t, MedianRandomizedQS)
	testMedianOf1(t, MedianFloydRivest)
}

func TestMedianOf2(t *testing.T) {
	testMedianOf2(t, Median)
	testMedianOf2(t, MedianWirth)
	testMedianOf2(t, MedianQS)
	testMedianOf2(t, MedianSort)
	testMedianOf2(t, MedianRandomizedQS)
	testMedianOf2(t, MedianFloydRivest)
}

func TestMedianOf24(t *testing.T) {
	testMedianOf24(t, Median)
	testMedianOf24(t, MedianWirth)
	testMedianOf24(t, MedianQS)
	testMedianOf24(t, MedianSort)
	testMedianOf24(t, MedianRandomizedQS)
	testMedianOf24(t, MedianFloydRivest)
}

func TestMedianOf25(t *testing.T) {
	testMedianOf25(t, Median)
	testMedianOf25(t, MedianWirth)
	testMedianOf25(t, MedianQS)
	testMedianOf25(t, MedianSort)
	testMedianOf25(t, MedianRandomizedQS)
	testMedianOf25(t, MedianFloydRivest)
}

func TestVerifyMedianAlgorithmsAgainstEachOther(t *testing.T) {
	// Seed rand for reproducibility
	rand.Seed(1337)

	algorithms := []struct {
		name string
		f    MedianFunc
	}{
		{"Median", Median},
		{"MedianQS", MedianQS},
		{"MedianWirth", MedianWirth},
		{"MedianSort", MedianSort},
		{"MedianRandomizedQS", MedianRandomizedQS},
		{"MedianFloydRivest", MedianFloydRivest},
	}

	// 100 trials with varied dataset sizes and random values
	for trial := 0; trial < 100; trial++ {
		// Dataset sizes from 1 to 5000 elements, ensuring we cover both even and odd lengths
		size := rand.Intn(5000) + 1

		original := make([]int64, size)
		for i := 0; i < size; i++ {
			// Cover negative values, zeroes, duplicate values
			original[i] = rand.Int63n(1000000) - 500000
		}

		var medians = make(map[string]int64)

		for _, alg := range algorithms {
			// Clone original slice since the functions mutate in-place
			clone := make([]int64, size)
			copy(clone, original)

			medians[alg.name] = alg.f(clone)
		}

		// pdqsort (MedianSort) acts as our 100% correct correctness baseline
		baseVal := medians["MedianSort"]
		for name, val := range medians {
			if val != baseVal {
				t.Fatalf("Trial %d (size %d): mismatch for %s. Expected %d (from MedianSort), got %d.",
					trial, size, name, baseVal, val)
			}
		}
	}
}

func BenchmarkMedian_size_1024(b *testing.B) {
	benchmarkMedian(b, Median, 1024)
}

func BenchmarkMedianWirth_size_1024(b *testing.B) {
	benchmarkMedian(b, MedianWirth, 1024)
}

func BenchmarkMedianQS_size_1024(b *testing.B) {
	benchmarkMedian(b, MedianQS, 1024)
}

func BenchmarkMedianSort_size_1024(b *testing.B) {
	benchmarkMedian(b, MedianSort, 1024)
}

func BenchmarkMedianRQS_size_1024(b *testing.B) {
	benchmarkMedian(b, MedianRandomizedQS, 1024)
}

func BenchmarkMedianFloydRivest_size_1024(b *testing.B) {
	benchmarkMedian(b, MedianFloydRivest, 1024)
}

func BenchmarkMedian_size_131072(b *testing.B) {
	benchmarkMedian(b, Median, 1024*128)
}

func BenchmarkMedianWirth_size_131072(b *testing.B) {
	benchmarkMedian(b, MedianWirth, 1024*128)
}

func BenchmarkMedianQS_size_131072(b *testing.B) {
	benchmarkMedian(b, MedianQS, 1024*128)
}

func BenchmarkMedianSort_size_131072(b *testing.B) {
	benchmarkMedian(b, MedianSort, 1024*128)
}

func BenchmarkMedianRQS_size_131072(b *testing.B) {
	benchmarkMedian(b, MedianRandomizedQS, 1024*128)
}

func BenchmarkMedianFloydRivest_size_131072(b *testing.B) {
	benchmarkMedian(b, MedianFloydRivest, 1024*128)
}
