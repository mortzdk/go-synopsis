# median

`median` provides a suite of 7 high-performance, generic median-finding and selection algorithms operating on `cmp.Ordered` slices in-place. This package serves as a core primitive for streaming sketches (such as the Count-Median Sketch) and general selection tasks.

## The 7 Selection Algorithms

Finding the median of an unsorted slice of size $n$ corresponds to selecting the element at index $k = \lfloor n/2 \rfloor$. All algorithms use Go generics to support any ordered type.

### 1. `Median` (Iterative Quickselect)
- **Mechanics**: Implements standard iterative Quickselect using a Hoare partition scheme and middle-element pivot selection. It includes a small-array fallback to insertion sort for efficiency.
- **Complexity**: $O(n)$ expected average-case, $O(n^2)$ worst-case.

### 2. `QS` (Median-of-Three Quickselect)
- **Mechanics**: Derived from *Numerical Recipes in C* (Section 8.5). It optimizes pivot selection by utilizing a median-of-three heuristic (first, middle, last elements) to avoid pathological $O(n^2)$ cases and employs a highly optimized Hoare partition loop.
- **Complexity**: $O(n)$ expected average-case, $O(n^2)$ worst-case.

### 3. `Wirth` (Niklaus Wirth Selection)
- **Mechanics**: Classical expected $O(n)$ selection algorithm published by Niklaus Wirth in *Algorithms + Data structures = Programs*. It utilizes a tight, elegant nested loop structure with minimal overhead and small-array optimization.
- **Complexity**: $O(n)$ expected average-case, $O(n^2)$ worst-case.

### 4. `Sort` (pdqsort Wrapper)
- **Mechanics**: Leverages Go's standard library `slices.Sort` (which runs Pattern-Defeating Quicksort under the hood). While sorting runs in $O(n \log n)$ rather than $O(n)$ expected time, pdqsort is highly optimized and often outperforms selection algorithms on small-to-medium arrays due to CPU caching and hardware prefetching.
- **Complexity**: $O(n \log n)$ average and worst-case.

### 5. `RandomizedQS` (Random Pivot Quickselect)
- **Mechanics**: Iterative Quickselect utilizing a randomly sampled pivot (via a fast Xorshift PRNG) for every partitioning step. Randomization guarantees an expected average-case time complexity of $O(n)$ regardless of the initial input permutation.
- **Complexity**: $O(n)$ expected average-case, $O(n^2)$ worst-case; randomizing the pivot defeats adversarial input orderings but does not change the theoretical worst case.

### 6. `FloydRivest` (Floyd-Rivest Selection)
- **Mechanics**: The Floyd-Rivest algorithm uses statistical sampling to partition the slice. For large inputs ($n > 600$), it recursively selects a pivot from a small, representative sample. This minimizes the expected number of comparisons to $1.5n + o(n)$, making it the theoretically fastest selection method for large datasets.
- **Complexity**: $O(n)$ average-case, $O(n^2)$ worst-case.

### 7. `MedianOfMedians` (BFPRT / "PICK")
- **Mechanics**: The only algorithm in this package with a *worst-case*, not just expected/average-case, linear-time guarantee. It chooses its pivot as the median of the medians of consecutive groups of 5 elements, which is provably guaranteed (independent of input order) to exclude at least a constant fraction of the slice from each recursive partitioning step. Partitioning is three-way (values less than, equal to, and greater than the pivot), which both guarantees termination and handles duplicate-heavy data correctly.
- **Complexity**: $O(n)$ worst-case (proven, not probabilistic), at a materially higher constant factor than every other algorithm here (benchmarks show it roughly 3-11x slower in practice, depending on input size and competing algorithm) - use it only when a hard worst-case bound matters more than typical-case speed.

---

## Complexity & Characteristics Comparison

| Algorithm | Average Time | Worst-case Time | Space | In-Place Mutation | Best Suited For |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`Median`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | General-purpose |
| **`QS`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | Partially sorted data |
| **`Wirth`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | Simple, small slices |
| **`Sort`** | $O(n \log n)$ | $O(n \log n)$ | $O(1)$ | Yes | Small datasets ($n < 100$) |
| **`RandomizedQS`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | Adversarial / unknown inputs |
| **`FloydRivest`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | Large datasets ($n > 600$) |
| **`MedianOfMedians`** | $O(n)$ | $O(n)$ | $O(n)$ | Yes | Hard worst-case guarantees |

---

## Parameters

None of the seven algorithms in this package use a `New(...)` constructor — they
are plain generic functions operating directly on a caller-supplied slice. The
parameters worth understanding are:

- **values** (`[]T`): the slice to find the median of. Every algorithm here
  partitions `values` in place rather than copying it, so the slice's original
  order is not preserved after the call returns.
- **src** (`urand.Source`, `RandomizedQSWithSource` only): the source of
  randomness used to pick pivot indices. `RandomizedQS` constructs its own
  `xorshift.New(...)` source internally (seeded from the slice length);
  `RandomizedQSWithSource` instead takes this as an explicit parameter, letting
  you inject your own seeded source (e.g. for reproducible tests) or share one
  `urand.Source` instance across multiple calls instead of paying for a fresh
  generator each time.

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/median"
)

func main() {
	// Works with any ordered type (int, float, string)
	data := []float64{99.5, 2.1, 55.0, 1.3, 7.8, 12.4, 88.9}

	// Use Floyd-Rivest for optimal performance
	med := median.FloydRivest(data)

	fmt.Printf("Median: %f\n", med) // Outputs: Median: 12.400000
}
```
