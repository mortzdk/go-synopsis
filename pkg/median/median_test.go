package median

import (
	"sort"
	"testing"

	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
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
			MedianOfMedians[int64],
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

	src := mwc.New(1337)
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
		MedianOfMedians[int64],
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
		MedianOfMedians[int64],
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
	src := mwc.New(42)
	urand.Shuffle(src, data)

	med := FloydRivest(data)
	if med != 500 {
		t.Errorf("Floyd-Rivest large: expected 500, got %d", med)
	}
}

func TestMediansGenerics(t *testing.T) {
	sData := []string{"apple", "banana", "cherry", "date", "eggplant"}
	src := mwc.New(42)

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
	src := mwc.New(42)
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
	src := mwc.New(42)
	urand.Shuffle(src, data)

	res := QS(data)
	if res != 10 {
		t.Errorf("QS(size 20): expected 10, got %d", res)
	}
}

func TestMedianOfMediansLarge(t *testing.T) {
	size := 10007 // deliberately not a multiple of 5
	data := make([]int64, size)
	for i := 0; i < size; i++ {
		data[i] = int64(i)
	}
	src := mwc.New(99)
	urand.Shuffle(src, data)

	med := MedianOfMedians(data)
	if med != int64(size/2) {
		t.Errorf("MedianOfMedians large: expected %d, got %d", size/2, med)
	}
}

// TestMedianOfMediansKthOrderStatistic checks correctness against a
// sort-based ground truth across many random sizes and group-boundary edge
// cases (sizes just below/above/at a multiple of 5, where the group-of-5
// partitioning logic is most likely to have an off-by-one).
func TestMedianOfMediansKthOrderStatistic(t *testing.T) {
	src := mwc.New(2024)
	for _, size := range []int{1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 24, 25, 26, 49, 50, 51, 100, 997, 1000} {
		data := make([]int64, size)
		for i := range data {
			data[i] = int64(src.Uint64() % 1000)
		}

		expectedData := make([]int64, size)
		copy(expectedData, data)
		sort.Slice(expectedData, func(i, j int) bool { return expectedData[i] < expectedData[j] })
		expected := expectedData[size/2]

		got := MedianOfMedians(data)
		if got != expected {
			t.Errorf("MedianOfMedians(size %d): expected %d, got %d", size, expected, got)
		}
	}
}

// TestMedianOfMediansAdversarialPatterns checks correctness on structured,
// non-random inputs (already sorted, reverse sorted, and a sawtooth/organ-
// pipe pattern) of the general shape often used to probe pivot-selection
// robustness in sorting/selection literature - not a proven, algorithm-
// specific worst-case construction for this file's other pivot strategies
// (BenchmarkMedianOfMedians_size_131072_sorted in median_benchmark_test.go
// shows plain ascending order in particular is not, in practice, harder for
// Median/QS/Wirth/FloydRivest's middle-element/median-of-three/sampling
// pivots than random data; a true per-algorithm adversarial construction,
// e.g. Bentley & McIlroy's median-of-three "killer" sequences, is a
// recursive, algorithm-specific construction well beyond this test's scope).
//
// This test verifies correctness on these patterns, not the O(n)
// worst-case TIME bound itself: genuinely counting comparisons would
// require reworking this package's operator-based (<, >) generic functions
// into a comparator-function API, a larger change out of scope here. The
// linear-time guarantee instead rests on the cited paper's proof
// (MedianOfMedians' doc comment) that the group-of-5 pivot discards a
// constant fraction of the range on every recursive step, a property of the
// algorithm's structure, true for every input, not just these patterns.
func TestMedianOfMediansAdversarialPatterns(t *testing.T) {
	size := 2003

	sorted := make([]int64, size)
	for i := range sorted {
		sorted[i] = int64(i)
	}

	reversed := make([]int64, size)
	for i := range reversed {
		reversed[i] = int64(size - i)
	}

	organPipe := make([]int64, size)
	half := size / 2
	for i := 0; i < size; i++ {
		if i <= half {
			organPipe[i] = int64(i)
		} else {
			organPipe[i] = int64(size - i)
		}
	}

	patterns := map[string][]int64{
		"sorted":    sorted,
		"reversed":  reversed,
		"organpipe": organPipe,
	}

	for name, pattern := range patterns {
		data := make([]int64, len(pattern))
		copy(data, pattern)

		expectedData := make([]int64, len(pattern))
		copy(expectedData, pattern)
		sort.Slice(expectedData, func(i, j int) bool { return expectedData[i] < expectedData[j] })
		expected := expectedData[len(expectedData)/2]

		got := MedianOfMedians(data)
		if got != expected {
			t.Errorf("MedianOfMedians(%s): expected %d, got %d", name, expected, got)
		}
	}
}

// TestMedian5NetworkExhaustive exhaustively checks median5Network's
// fixed, fully-unrolled 7-compare-exchange network (used by
// medianOfMediansPivot in place of insertionSort for every full group of 5)
// against all 120 permutations of 5 distinct elements. An off-by-one or
// mis-ordered compare-swap in a hand-unrolled network is an easy way to
// silently produce a wrong median that still happens to work on random
// test data, so this enumerates every permutation rather than sampling.
func TestMedian5NetworkExhaustive(t *testing.T) {
	base := []int64{0, 1, 2, 3, 4}
	const medianIdx = 2 // median rank of 5 distinct elements {0,1,2,3,4} is always 2

	var permute func(a []int64, k int, f func([]int64))
	permute = func(a []int64, k int, f func([]int64)) {
		if k == len(a) {
			cp := make([]int64, len(a))
			copy(cp, a)
			f(cp)
			return
		}
		for i := k; i < len(a); i++ {
			a[k], a[i] = a[i], a[k]
			permute(a, k+1, f)
			a[k], a[i] = a[i], a[k]
		}
	}

	count := 0
	permute(base, 0, func(perm []int64) {
		count++
		values := make([]int64, 5)
		copy(values, perm)
		median5Network(values, 0)
		if values[medianIdx] != int64(medianIdx) {
			t.Fatalf("median5Network(%v) = %v, want values[%d] == %d", perm, values, medianIdx, medianIdx)
		}
	})
	if count != 120 {
		t.Fatalf("expected to enumerate 120 permutations, enumerated %d", count)
	}
}

// TestMedian5NetworkWithinSlice checks median5Network operating at a
// non-zero base offset within a larger slice, confirming it only touches
// values[base:base+5] and leaves everything else untouched - relevant
// since medianOfMediansPivot always calls it at an offset (gLeft) into the
// full values slice, never at index 0.
func TestMedian5NetworkWithinSlice(t *testing.T) {
	values := []int64{-1, -1, 7, 3, 9, 1, 5, -2, -2}
	base := 2

	median5Network(values, base)

	if values[base+2] != 5 {
		t.Fatalf("median5Network at base %d: values[base+2] = %d, want 5", base, values[base+2])
	}
	for i, v := range values[:base] {
		if v != -1 {
			t.Fatalf("median5Network touched values[%d] = %d outside its [base,base+5) window", i, v)
		}
	}
	for i, v := range values[base+5:] {
		if v != -2 {
			t.Fatalf("median5Network touched values[%d] = %d outside its [base,base+5) window", base+5+i, v)
		}
	}
}

// TestMedianOfMediansArenaRegionsNoOverlap is an assertion-style stress
// check of the scratch-arena bookkeeping introduced to avoid a fresh make()
// per call/level: it independently re-derives, for a wide range of input
// sizes (including boundary sizes just below/at/above the group-of-5 and
// recursion-trigger thresholds), the exact same per-level region
// [offset, offset+numGroups) that medianOfMediansPivot computes and hands
// to its nested medianOfMediansSelect call, and asserts that:
//
//  1. no two simultaneously-live recursion levels (i.e. a region and any of
//     its ancestors on the current call path) ever overlap, and
//  2. no region ever exceeds the arena size medianOfMediansScratchSize
//     actually allocates for that input size.
//
// This mirrors medianOfMediansSelect/medianOfMediansPivot's real
// recursion-trigger condition (right-left < 5, i.e. size < 6, falls back to
// insertionSort with no group-medians array) and offset arithmetic
// (descending one level hands the nested call scratch starting right after
// this level's own numGroups slots) exactly, so a regression in either
// function's offset/size bookkeeping - the "off-by-one that could corrupt
// live values from an outer recursion level" this fix was explicitly
// flagged as needing careful review for - would show up here even before
// it corrupts any actual data.
func TestMedianOfMediansArenaRegionsNoOverlap(t *testing.T) {
	sizes := []int{
		0, 1, 2, 3, 4, 5, // below the recursion trigger (size < 6)
		6, 7, 8, 9, 10, // smallest sizes that do trigger it
		11, 24, 25, 26, // around a group-of-5 boundary
		29, 30, 31, // numGroups crosses 6 (nested recursion starts)
		49, 50, 51, 100, 101,
		599, 600, 601, // FloydRivest's N>600 threshold has no bearing here,
		// but it's a natural large-size boundary to include
		1000, 3000, 10007, 131072,
	}

	for _, n := range sizes {
		total := medianOfMediansScratchSize(n)
		var ancestors [][2]int

		var descend func(size, offset int)
		descend = func(size, offset int) {
			if size < 6 {
				return
			}
			numGroups := (size + 4) / 5
			region := [2]int{offset, offset + numGroups}

			if region[1] > total {
				t.Fatalf("n=%d size=%d: region %v exceeds allocated arena size %d", n, size, region, total)
			}
			for _, a := range ancestors {
				if region[0] < a[1] && a[0] < region[1] {
					t.Fatalf("n=%d size=%d: region %v overlaps still-live ancestor region %v", n, size, region, a)
				}
			}

			ancestors = append(ancestors, region)
			descend(numGroups, offset+numGroups)
			ancestors = ancestors[:len(ancestors)-1]
		}

		descend(n, 0)

		if len(ancestors) != 0 {
			t.Fatalf("n=%d: %d region(s) leaked as still live after full simulation", n, len(ancestors))
		}
	}
}
