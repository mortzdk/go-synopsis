# median

`median` provides a suite of 6 high-performance median-finding and selection algorithms operating on `[]int64` slices in-place. This package serves as a core primitive for streaming sketches (such as the Count-Median Sketch) and general selection tasks.

## The 6 Selection Algorithms

Finding the median of an unsorted slice of size $n$ corresponds to selecting the element at index $k = \lfloor n/2 \rfloor$.

### 1. `Median` (Iterative Quickselect)
- **Mechanics**: Implements standard iterative Quickselect. It partitions the array around a central pivot and recursively narrows the search range to the partition containing index $k$.
- **Complexity**: $O(n)$ expected average-case, $O(n^2)$ worst-case.

### 2. `MedianQS` (Median-of-Three Quickselect)
- **Mechanics**: Derived from *Numerical Recipes in C* (Section 8.5). It optimizes pivot selection by utilizing a median-of-three heuristic (first, middle, last elements) to avoid pathological $O(n^2)$ cases on partially sorted data.
- **Complexity**: $O(n)$ expected average-case, $O(n^2)$ worst-case.

### 3. `MedianWirth` (Niklaus Wirth Selection)
- **Mechanics**: Classical expected $O(n)$ selection algorithm published by Niklaus Wirth in *Algorithms + Data structures = Programs*. It utilizes a tight, elegant nested loop structure with minimal overhead.
- **Complexity**: $O(n)$ expected average-case, $O(n^2)$ worst-case.

### 4. `MedianSort` (pdqsort Wrapper)
- **Mechanics**: Leverages Go's standard library `slices.Sort` (which runs Pattern-Defeating Quicksort under the hood). While sorting runs in $O(n \log n)$ rather than $O(n)$ expected time, pdqsort is highly optimized and often outperforms selection algorithms on small-to-medium arrays due to CPU caching and hardware prefetching.
- **Complexity**: $O(n \log n)$ average and worst-case.

### 5. `MedianRandomizedQS` (Random Pivot Quickselect)
- **Mechanics**: Iterative Quickselect utilizing a randomly sampled pivot index for every partitioning step. Randomization guarantees an expected average-case time complexity of $O(n)$ regardless of the initial input permutation, eliminating worst-case adversarial input vulnerability.
- **Complexity**: $O(n)$ expected average and worst-case (probabilistically guaranteed).

### 6. `MedianFloydRivest` (Floyd-Rivest Selection)
- **Mechanics**: The Floyd-Rivest algorithm uses statistical sampling to partition the slice. For large inputs ($n > 600$), it recursively selects a pivot from a small, representative sample. This minimizes the expected number of comparisons to $1.5n + o(n)$, making it the theoretically fastest selection method for large datasets.
- **Complexity**: $O(n)$ average-case, $O(n^2)$ worst-case.

---

## Complexity & Characteristics Comparison

| Algorithm | Average Time | Worst-case Time | Space | In-Place Mutation | Best Suited For |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **`Median`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | General-purpose |
| **`MedianQS`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | Partially sorted data |
| **`MedianWirth`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | Simple, small slices |
| **`MedianSort`** | $O(n \log n)$ | $O(n \log n)$ | $O(1)$ | Yes | Small datasets ($n < 100$) |
| **`MedianRandomizedQS`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | Adversarial / unknown inputs |
| **`MedianFloydRivest`** | $O(n)$ | $O(n^2)$ | $O(1)$ | Yes | Large datasets ($n > 600$) |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/median"
)

func main() {
	// Note: All median functions mutate the slice in-place
	data := []int64{99, 2, 55, 1, 7, 12, 88}

	// Use Floyd-Rivest for optimal performance
	med := median.MedianFloydRivest(data)

	fmt.Printf("Median: %d\n", med) // Outputs: Median: 12
}
```
