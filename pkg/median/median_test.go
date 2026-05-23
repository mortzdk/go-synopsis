package median

import (
	"sort"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

type median func([]int64) int64

func TestMedians(t *testing.T) {
	var (
		ms = []median{
			Median[int64],
			Wirth[int64],
			QS[int64],
			Sort[int64],
			RandomizedQS[int64],
			FloydRivest[int64],
		}
		A = []int64{
			8234, 8234, 1, 32, 123, 23, 2, 2, 2, 2, 2, 4, 1, 234, 234, 12, 34, 1234, 1234, 1, 1, 1, 1, 1, 1, 1, 1, 2, 3, 4, 5, 6, 7, 8, 1, 2, 3, 4, 5, 6, 7, 8, 32, 23, 12, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 348392, 34, 32, 1, 9343, 3248, 837,
		}
	)

	// Calculate expected median
	sorted := make([]int64, len(A))
	copy(sorted, A)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	expected := sorted[len(sorted)/2]

	src := xorshift.New(1337)
	for _, m := range ms {
		data := make([]int64, len(A))
		copy(data, A)
		urand.Shuffle(src, data)

		med := m(data)
		if med != expected {
			t.Errorf("for median: expected %d, got %d", expected, med)
		}
	}
}

func TestMediansEmpty(t *testing.T) {
	ms := []median{
		Median[int64],
		Wirth[int64],
		QS[int64],
		Sort[int64],
		RandomizedQS[int64],
		FloydRivest[int64],
	}

	for _, m := range ms {
		res := m([]int64{})
		if res != 0 {
			t.Errorf("Expected 0 for empty slice, got %d", res)
		}
	}
}

func TestMediansSmall(t *testing.T) {
	ms := []median{
		Median[int64],
		Wirth[int64],
		QS[int64],
		Sort[int64],
		RandomizedQS[int64],
		FloydRivest[int64],
	}

	for _, m := range ms {
		if m([]int64{42}) != 42 {
			t.Errorf("Expected 42 for single element")
		}
		res := m([]int64{10, 20})
		if res != 20 {
			t.Errorf("Expected 20 for [10, 20], got %d", res)
		}
	}
}

func TestFloydRivestLarge(t *testing.T) {
	size := 1000
	data := make([]int64, size)
	for i := 0; i < size; i++ {
		data[i] = int64(i)
	}
	src := xorshift.New(42)
	urand.Shuffle(src, data)

	med := FloydRivest(data)
	if med != 500 {
		t.Errorf("Floyd-Rivest large: expected 500, got %d", med)
	}
}

func TestMediansGenerics(t *testing.T) {
	sData := []string{"apple", "banana", "cherry", "date", "eggplant"}
	src := xorshift.New(42)

	data := make([]string, len(sData))
	copy(data, sData)
	urand.Shuffle(src, data)

	med := FloydRivest(data)
	if med != "cherry" {
		t.Errorf("Generic Median (string): expected cherry, got %s", med)
	}

	fData := []float64{1.1, 2.2, 3.3, 4.4, 5.5}
	fCopy := make([]float64, len(fData))
	copy(fCopy, fData)
	urand.Shuffle(src, fCopy)
	fMed := FloydRivest(fCopy)
	if fMed != 3.3 {
		t.Errorf("Generic Median (float64): expected 3.3, got %f", fMed)
	}
}

func TestRandomizedQSWithSource(t *testing.T) {
	data := []int64{5, 2, 9, 1, 7}
	src := xorshift.New(42)
	med := RandomizedQSWithSource(data, src)
	if med != 5 {
		t.Errorf("RandomizedQSWithSource: expected 5, got %d", med)
	}
}

func TestQSAdditional(t *testing.T) {
	data2 := []int64{20, 10}
	if QS(data2) != 20 {
		t.Errorf("QS([20, 10]): expected 20")
	}
	data3 := []int64{30, 10, 20}
	if QS(data3) != 20 {
		t.Errorf("QS([30, 10, 20]): expected 20")
	}
	data3rev := []int64{10, 30, 20}
	if QS(data3rev) != 20 {
		t.Errorf("QS([10, 30, 20]): expected 20")
	}
}

func TestQSMain(t *testing.T) {
	data := make([]int64, 20)
	for i := 0; i < 20; i++ {
		data[i] = int64(i)
	}
	src := xorshift.New(42)
	urand.Shuffle(src, data)
	
	res := QS(data)
	if res != 10 {
		t.Errorf("QS(size 20): expected 10, got %d", res)
	}
}

func benchmarkMedian(b *testing.B, m median, size uint64) {
	data := make([]int64, size)
	for i := 0; i < len(data); i++ {
		data[i] = int64(i)
	}
	
	// Pre-shuffle once to create the input dataset
	src := xorshift.New(1337)
	baseData := make([]int64, size)
	copy(baseData, data)
	urand.Shuffle(src, baseData)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// algorithms are in-place, so we MUST copy the randomized data every time.
		// copy() is much faster than Shuffle().
		copy(data, baseData)
		m(data)
	}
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
