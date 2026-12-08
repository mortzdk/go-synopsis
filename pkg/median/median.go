//
// median.go
// Copyright (C) 2017 Morten Houmøller Nygaard <morten@mortz.dk>
//
// Distributed under terms of the MIT license.
//

package median

import (
	"cmp"
	"math"
	"slices"

	"github.com/mortzdk/go-synopsis/pkg/urand"
	"github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
)

// Func is a function type that finds the median value in a slice.
type Func[T cmp.Ordered] func([]T) T

// Median is an algorithm which finds the median value in a slice. This
// is done in expected O(n) time using the Quick Selection algorithm.
func Median[T cmp.Ordered](values []T) T {
	length := len(values)
	if length == 0 {
		var zero T
		return zero
	}

	k := length / 2
	low, high := 0, length-1

	for low < high {
		if high-low < 12 {
			insertionSort(values, low, high)
			return values[k]
		}

		// Use middle as pivot
		pivot := values[(low+high)/2]
		i, j := low, high
		for {
			for values[i] < pivot {
				i++
			}
			for values[j] > pivot {
				j--
			}
			if i >= j {
				break
			}
			values[i], values[j] = values[j], values[i]
			i++
			j--
		}

		if j < k {
			low = j + 1
		} else {
			high = j
		}
	}

	return values[k]
}

// QS is an algorithm which finds the median value in a slice. This
// is done in expected O(n) time using the Quick Selection algorithm.
// Numerical recipes in C, second edition, Cambridge University Press, 1992,
// section 8.5, ISBN 0-521-43108-5
func QS[T cmp.Ordered](values []T) T {
	length := len(values)
	if length == 0 {
		var zero T
		return zero
	}
	var (
		middle, ll, hh int
		low            int = 0
		high           int = length - 1
		medianIdx      int = length / 2
	)

	for {
		if high-low < 12 {
			insertionSort(values, low, high)
			return values[medianIdx]
		}

		middle = (low + high) / 2

		if values[middle] > values[high] {
			values[middle], values[high] = values[high], values[middle]
		}

		if values[low] > values[high] {
			values[low], values[high] = values[high], values[low]
		}

		if values[middle] > values[low] {
			values[middle], values[low] = values[low], values[middle]
		}

		values[middle], values[low+1] = values[low+1], values[middle]

		ll = low + 1
		hh = high

		for {
			ll++
			for values[low] > values[ll] {
				ll++
			}

			hh--
			for values[hh] > values[low] {
				hh--
			}

			if hh < ll {
				break
			}

			values[ll], values[hh] = values[hh], values[ll]
		}

		values[low], values[hh] = values[hh], values[low]

		if hh <= medianIdx {
			low = ll
		}

		if hh >= medianIdx {
			high = hh - 1
		}
	}
}

// Wirth is an algorithm which finds the median value in a slice.
// This is done in expected O(n) time using an algorithm by Wirth.
// Niklaus Wirth, Algorithms + Data structures = Programs (p 84).
func Wirth[T cmp.Ordered](values []T) T {
	length := len(values)
	if length == 0 {
		var zero T
		return zero
	}
	var (
		i, j, l, m int
		k          int = length / 2
	)

	l = 0
	m = length - 1
	for l < m {
		if m-l < 12 {
			insertionSort(values, l, m)
			return values[k]
		}

		x := values[k]
		i = l
		j = m
		for {
			for values[i] < x {
				i++
			}

			for x < values[j] {
				j--
			}

			if i <= j {
				values[i], values[j] = values[j], values[i]
				i++
				j--
			}

			if i > j {
				break
			}
		}

		if j < k {
			l = i
		}

		if k < i {
			m = j
		}
	}

	return values[k]
}

// Sort leverages Go's highly optimized pdqsort.
// For small to medium datasets, this will likely beat your O(n) algorithms.
func Sort[T cmp.Ordered](values []T) T {
	if len(values) == 0 {
		var zero T
		return zero
	}
	slices.Sort(values)
	return values[len(values)/2]
}

// RandomizedQS is an in-place, iterative Quickselect that uses a
// randomized pivot to guarantee expected O(n) time regardless of input patterns.
// It uses a default Xorshift PRNG.
func RandomizedQS[T cmp.Ordered](values []T) T {
	src := xorshift.New(uint64(len(values)) + 42)
	return RandomizedQSWithSource(values, src)
}

// RandomizedQSWithSource is an in-place, iterative Quickselect that uses a
// randomized pivot from the provided urand.Source.
func RandomizedQSWithSource[T cmp.Ordered](values []T, src urand.Source) T {
	length := len(values)
	if length == 0 {
		var zero T
		return zero
	}

	k := length / 2
	low, high := 0, length-1

	for low < high {
		if high-low < 12 {
			insertionSort(values, low, high)
			return values[k]
		}

		// Pivot selection using the source's fast multiply-high reduction
		// instead of a raw modulo.
		pivotIdx := low + urand.Intn(src, high-low+1)

		// Hoare partition
		pivot := values[pivotIdx]
		i, j := low, high
		for {
			for values[i] < pivot {
				i++
			}
			for values[j] > pivot {
				j--
			}
			if i >= j {
				break
			}
			values[i], values[j] = values[j], values[i]
			i++
			j--
		}

		if j < k {
			low = j + 1
		} else {
			high = j
		}
	}

	return values[k]
}

func insertionSort[T cmp.Ordered](values []T, low, high int) {
	for i := low + 1; i <= high; i++ {
		for j := i; j > low && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

// FloydRivest finds the median using the Floyd-Rivest algorithm.
// It achieves expected O(n) time and theoretically minimizes the number
// of comparisons to roughly 1.5n for finding the median.
//
// Grounded in: "Expected Time Bounds for Selection" (Floyd & Rivest, CACM 18(3), 1975).
// The N > 600 sampling threshold and the z/s/sd narrowing formula match the paper's own
// account of its algorithm exactly.
func FloydRivest[T cmp.Ordered](values []T) T {
	length := len(values)
	if length == 0 {
		var zero T
		return zero
	}

	k := length / 2
	floydRivestSelect(values, 0, length-1, k)
	return values[k]
}

// MedianOfMedians finds the median value in a slice using the median-of-
// medians ("PICK") selection algorithm. Unlike every other algorithm in this
// package, it guarantees worst-case O(n) time, not just expected/average-case
// O(n): it partitions around a pivot chosen as the median of the medians of
// consecutive groups of 5 elements, which is provably guaranteed to discard
// at least a constant fraction of the slice on every recursive step,
// regardless of the input's distribution or adversarial ordering.
//
// Grounded in: "Time Bounds for Selection" (Blum, Floyd, Pratt, Rivest,
// Tarjan, JCSS 7(4), pp. 448-461, 1973). The paper's general PICK algorithm
// is parameterized by a column size c, and proves (Sec. 2) that linear-time
// recursion requires c >= 5; this implementation fixes c = 5, the standard
// "groups of 5" presentation of the algorithm. The paper's own column-size-5
// specialization yields their headline worst-case bound of (at most) 5.4305n
// comparisons.
func MedianOfMedians[T cmp.Ordered](values []T) T {
	length := len(values)
	if length == 0 {
		var zero T
		return zero
	}
	k := length / 2

	// Single reusable scratch arena for every level of the recursion below,
	// sized exactly to the total number of group-median slots needed across
	// all levels combined - see medianOfMediansScratchSize's doc comment for
	// why a single upfront allocation suffices instead of a fresh make() per
	// call/level (the previous approach, which showed up as 333 allocs/op at
	// size 131072 in benchmarks, vs 0 allocs/op for every sibling selector in
	// this file at the same size).
	scratch := make([]T, medianOfMediansScratchSize(length))
	medianOfMediansSelect(values, 0, length-1, k, scratch, 0)
	return values[k]
}

// medianOfMediansScratchSize computes the exact total number of group-median
// slots medianOfMediansPivot will need across every recursion level for an
// initial input of n elements, by mirroring medianOfMediansSelect's own
// recursion-trigger condition (right-left >= 5, i.e. size >= 6) level by
// level: level 0 needs ceil(n/5) slots, level 1 needs ceil(ceil(n/5)/5)
// slots, and so on until a level's size drops below 6 and the recursion
// bottoms out into insertionSort without needing a group-medians array at
// all. The series n/5 + n/25 + n/125 + ... converges to (at most) n/4, so
// the total is always a small, O(n), single allocation - this function just
// computes that total exactly instead of relying on the geometric-series
// bound as an (over-)estimate, so the single arena allocated from it has
// exactly as many slots as will ever be indexed, no more and no less.
func medianOfMediansScratchSize(n int) int {
	total := 0
	for n >= 6 {
		g := (n + 4) / 5
		total += g
		n = g
	}
	return total
}

// medianOfMediansSelect partitions values[left:right+1] in place so that
// values[k] holds the element that would occupy index k if the range were
// sorted, using medianOfMediansPivot's guaranteed-good pivot to bound the
// total work across all recursive levels to O(right-left+1).
//
// scratch is the single arena (sized by medianOfMediansScratchSize and
// allocated once by MedianOfMedians) backing every recursion level's group-
// medians array; offset marks the first unused slot of scratch as of this
// call - everything at or after scratch[offset] is free for this call (and
// whatever it calls) to use, and everything before it belongs to an
// outer/ancestor call and must not be touched. This is the standard
// correctness-first presentation of the algorithm (as in e.g. CLRS, which
// uses a small auxiliary slice of at most ceil(n/5) elements per level to
// hold each level's group medians), just backed by one bump-allocated arena
// instead of a fresh make() per level, rather than the more intricate
// in-place, O(1)-extra-space variants described elsewhere in the
// literature.
func medianOfMediansSelect[T cmp.Ordered](values []T, left, right, k int, scratch []T, offset int) {
	for {
		if right-left < 5 {
			insertionSort(values, left, right)
			return
		}

		pivot := medianOfMediansPivot(values, left, right, scratch, offset)

		// Three-way (Dutch national flag) partition around the pivot's
		// value: values[left:lt] < pivot, values[lt:gt+1] == pivot,
		// values[gt+1:right+1] > pivot. A plain two-way Hoare partition (as
		// used by Median/RandomizedQS above, where the pivot is always an
		// in-range index whose uniqueness doesn't matter) can degenerate
		// here: medianOfMediansPivot's chosen value can coincide with the
		// current range's extreme element, and a two-way scan can then
		// converge in a single pass with zero swaps, leaving one side of
		// the split exactly as large as before the call - no progress, and
		// an infinite loop with this function's iterative retry structure.
		// Three-way partitioning sidesteps this: the pivot's own source
		// value is always present in range, so the equal-bucket [lt, gt] is
		// always non-empty, which guarantees lt-1 < right and gt+1 > left -
		// real, bounded progress on every iteration, regardless of
		// duplicates or where the pivot's value falls in the range.
		lt, i, gt := left, left, right
		for i <= gt {
			switch {
			case values[i] < pivot:
				values[lt], values[i] = values[i], values[lt]
				lt++
				i++
			case values[i] > pivot:
				values[gt], values[i] = values[i], values[gt]
				gt--
			default:
				i++
			}
		}

		switch {
		case k < lt:
			right = lt - 1
		case k > gt:
			left = gt + 1
		default:
			// k falls within the equal-to-pivot range: values[k] already
			// holds the correct value.
			return
		}
	}
}

// medianOfMediansPivot returns the median of the medians of consecutive
// groups of 5 elements in values[left:right+1] - BFPRT's pivot choice. By the
// paper's Sec. 2 argument, at least half of the ceil(n/5) group medians are
// <= this pivot, and (barring the last partial group and the group
// containing the pivot itself) each contributes at least 2 more elements
// also <= it, guaranteeing roughly 3n/10 elements on each side - which is
// what bounds the worst-case recursion to T(n) = T(n/5) + T(7n/10) + O(n).
//
// scratch/offset identify this call's slice of the shared arena for its own
// ceil(n/5) group medians (scratch[offset:offset+numGroups]); the recursive
// medianOfMediansSelect call below - which selects the median of medians
// in-place, inside that same slice - is handed scratch/offset+numGroups for
// its own (further nested, strictly smaller) group-medians needs, so the
// two never alias: this level's medians slice stays untouched, holding the
// values this call still needs to read back out of it, for as long as the
// nested call is live.
func medianOfMediansPivot[T cmp.Ordered](values []T, left, right int, scratch []T, offset int) T {
	n := right - left + 1
	numGroups := (n + 4) / 5
	medians := scratch[offset : offset+numGroups : offset+numGroups]

	for g := 0; g < numGroups; g++ {
		gLeft := left + g*5
		gRight := min(gLeft+4, right)
		if gRight-gLeft == 4 {
			// Full group of 5: a fixed, fully-unrolled compare-exchange
			// network (see median5Network) rather than insertionSort's
			// data-dependent loop trip count.
			median5Network(values, gLeft)
		} else {
			// Final, partial group (1-4 elements, only possible for the
			// last group when n mod 5 != 0): insertionSort still handles
			// this, since the fixed network only applies to full groups.
			insertionSort(values, gLeft, gRight)
		}
		medians[g] = values[(gLeft+gRight)/2]
	}

	medianOfMediansSelect(medians, 0, numGroups-1, numGroups/2, scratch, offset+numGroups)
	return medians[numGroups/2]
}

// median5Network computes the median of exactly 5 elements,
// values[base:base+5], via a fixed, fully-unrolled sequence of 7
// compare-exchanges, leaving the median in values[base+2]. Unlike
// insertionSort, this performs the exact same sequence of comparisons for
// every input - no data-dependent loop trip count - which removes the heavy
// branch misprediction insertionSort's variable inner-loop length causes
// here (measured 360709 branch-misses/op for MedianOfMedians vs
// 132442-151386 for this file's other O(n) selectors at the same input
// size). This does not change which element becomes the group's median,
// only how it's computed.
//
// This is the classic Devillard-style "opt_med5" fixed median-of-5 network
// (as used in, e.g., fast median-filter implementations), verified
// exhaustively against all 120 permutations of 5 distinct elements in
// median_test.go.
func median5Network[T cmp.Ordered](values []T, base int) {
	i0, i1, i2, i3, i4 := base, base+1, base+2, base+3, base+4

	if values[i0] > values[i1] {
		values[i0], values[i1] = values[i1], values[i0]
	}
	if values[i3] > values[i4] {
		values[i3], values[i4] = values[i4], values[i3]
	}
	if values[i0] > values[i3] {
		values[i0], values[i3] = values[i3], values[i0]
	}
	if values[i1] > values[i4] {
		values[i1], values[i4] = values[i4], values[i1]
	}
	if values[i1] > values[i2] {
		values[i1], values[i2] = values[i2], values[i1]
	}
	if values[i2] > values[i3] {
		values[i2], values[i3] = values[i3], values[i2]
	}
	if values[i1] > values[i2] {
		values[i1], values[i2] = values[i2], values[i1]
	}
}

func floydRivestSelect[T cmp.Ordered](values []T, left, right, k int) {
	for right > left {
		if right-left < 12 {
			insertionSort(values, left, right)
			return
		}

		if right-left > 600 {
			n := float64(right - left + 1)
			i := float64(k - left + 1)
			z := math.Log(n)
			s := 0.5 * math.Exp(2.0*z/3.0)
			sd := 0.5 * math.Sqrt(z*s*(n-s)/n)
			if i-n/2 < 0 {
				sd = -sd
			}

			newLeft := max(left, int(float64(k)-i*s/n+sd))
			newRight := min(right, int(float64(k)+(n-i)*s/n+sd))
			floydRivestSelect(values, newLeft, newRight, k)
		}

		// Hoare partition with median-of-3 pivot candidate
		pivot := values[k]
		i, j := left, right

		values[left], values[k] = values[k], values[left]
		if values[right] > pivot {
			values[left], values[right] = values[right], values[left]
		}

		for i < j {
			values[i], values[j] = values[j], values[i]
			i++
			j--
			for values[i] < pivot {
				i++
			}
			for values[j] > pivot {
				j--
			}
		}

		if values[left] == pivot {
			values[left], values[j] = values[j], values[left]
		} else {
			j++
			values[j], values[right] = values[right], values[j]
		}

		if j <= k {
			left = j + 1
		}
		if k <= j {
			right = j - 1
		}
	}
}
