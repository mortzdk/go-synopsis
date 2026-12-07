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

		// Pivot selection using the source
		pivotIdx := low + int(src.Uint64()%uint64(high-low+1))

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
