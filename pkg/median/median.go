//
// median.go
// Copyright (C) 2017 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

package median

import (
	"math"
	"math/rand"
	"slices"
)

// MedianFunc is a function type that finds the median value in a int64 slice.
type MedianFunc func([]int64) int64

// Median is an algorithm which finds the median value in a int64 slice. This
// is done in expected O(n) time using the Quick Selection algorithm.
func Median(values []int64) int64 {
	var (
		r, w, mid int64
		length    int64 = int64(len(values))
		k         int64 = int64(length / 2)
		from      int64 = 0
		to        int64 = length - 1
	)

	for from < to {
		r = from
		w = to
		mid = values[(r+w)/2]

		for r < w {
			if values[r] >= mid {
				values[w], values[r] = values[r], values[w]
				w--
			} else {
				r++
			}
		}

		if values[r] > mid {
			r--
		}

		if k <= r {
			to = r
		} else {
			from = r + 1
		}
	}

	return values[k]
}

// MedianQS is an algorithm which finds the median value in a int64 slice. This
// is done in expected O(n) time using the Quick Selection algorithm.
// Numerical recipes in C, second edition, Cambridge University Press, 1992,
// section 8.5, ISBN 0-521-43108-5
func MedianQS(values []int64) int64 {
	var (
		middle, ll, hh int64
		length         int64 = int64(len(values))
		low            int64 = 0
		high           int64 = length - 1
		median         int64 = int64(length / 2)
	)

	for {
		if high <= low {
			return values[median]
		}

		if high == low+1 {
			if values[low] > values[high] {
				values[low], values[high] = values[high], values[low]
			}
			return values[median]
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

		if hh <= median {
			low = ll
		}

		if hh >= median {
			high = hh - 1
		}
	}
}

// MedianWirth is an algorithm which finds the median value in a int64 slice.
// This is done in expected O(n) time using an algorithm by Wirth.
// Niklaus Wirth, Algorithms + Data structures = Programs (p 84).
func MedianWirth(values []int64) int64 {
	var (
		i, j, l, m, x int64
		length        int64 = int64(len(values))
		k             int64 = int64(length / 2)
	)

	l = 0
	m = length - 1
	for l < m {
		x = values[k]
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

// MedianSort leverages Go's highly optimized pdqsort.
// For small to medium datasets, this will likely beat your O(n) algorithms.
func MedianSort(values []int64) int64 {
	if len(values) == 0 {
		return 0 // Handle appropriately
	}
	slices.Sort(values)
	return values[len(values)/2]
}

// MedianRandomizedQS is an in-place, iterative Quickselect that uses a
// randomized pivot to guarantee expected O(n) time regardless of input patterns.
func MedianRandomizedQS(values []int64) int64 {
	length := len(values)
	if length == 0 {
		return 0
	}

	k := length / 2
	low, high := 0, length-1

	for low < high {
		// Pick a random pivot and move it to the end
		pivotIdx := low + rand.Intn(high-low+1)
		values[pivotIdx], values[high] = values[high], values[pivotIdx]
		pivot := values[high]

		// Partition the array
		i := low
		for j := low; j < high; j++ {
			if values[j] <= pivot {
				values[i], values[j] = values[j], values[i]
				i++
			}
		}
		// Move pivot to its final place
		values[i], values[high] = values[high], values[i]

		// Check if we found the median index
		if i == k {
			return values[k]
		} else if i > k {
			high = i - 1
		} else {
			low = i + 1
		}
	}

	return values[k]
}

// MedianFloydRivest finds the median using the Floyd-Rivest algorithm.
// It achieves expected O(n) time and theoretically minimizes the number
// of comparisons to roughly 1.5n for finding the median.
func MedianFloydRivest(values []int64) int64 {
	length := len(values)
	if length == 0 {
		return 0 // Handle appropriately based on your application's needs
	}

	k := length / 2
	floydRivestSelect(values, 0, length-1, k)
	return values[k]
}

func floydRivestSelect(values []int64, left, right, k int) {
	for right > left {
		// If the partition is large enough, use the statistical sampling method
		// to pick a pivot. 600 is the standard threshold from the original paper.
		if right-left > 600 {
			n := float64(right - left + 1)
			i := float64(k - left + 1)
			z := math.Log(n)

			// Compute the sample size and standard deviation bounds
			s := 0.5 * math.Exp(2.0*z/3.0)
			sd := 0.5 * math.Sqrt(z*s*(n-s)/n)
			if i-n/2 < 0 {
				sd = -sd
			}

			// Calculate new boundaries for the sample
			newLeft := max(left, int(float64(k)-i*s/n+sd))
			newRight := min(right, int(float64(k)+(n-i)*s/n+sd))

			// Recursively select the median of the sample to use as the pivot
			floydRivestSelect(values, newLeft, newRight, k)
		}

		// Standard partitioning step using the chosen pivot (values[k])
		t := values[k]
		i := left
		j := right

		values[left], values[k] = values[k], values[left]
		if values[right] > t {
			values[left], values[right] = values[right], values[left]
		}

		for i < j {
			values[i], values[j] = values[j], values[i]
			i++
			j--

			// Go-specific safety: ensure we don't panic out of bounds
			// even if the math theoretically prevents it.
			for i <= right && values[i] < t {
				i++
			}
			for j >= left && values[j] > t {
				j--
			}
		}

		if values[left] == t {
			values[left], values[j] = values[j], values[left]
		} else {
			j++
			values[j], values[right] = values[right], values[j]
		}

		// Narrow the search boundaries
		if j <= k {
			left = j + 1
		}
		if k <= j {
			right = j - 1
		}
	}
}
