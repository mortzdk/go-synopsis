# Lossy Counting

`lossycounting` implements the classic **Lossy Counting** streaming heavy hitters algorithm. Originally proposed by Gurmeet Singh Manku and Rajeev Motwani in their seminal 2002 paper *"Approximate frequency counts over data streams"*, it identifies heavy hitters and approximate frequency counts over massive data streams using sub-linear space under provable mathematical bounds.

## Mathematical & Algorithmic Background

Lossy Counting operates by conceptually dividing the incoming stream into virtual **buckets** of width:
$$w = \left\lceil \frac{1}{\epsilon} \right\rceil$$

Where $\epsilon \in (0, 1)$ is the user-defined maximum frequency error tolerance. The stream is processed bucket-by-bucket, tracking items inside an associative array of tracked entries $(e, f, \Delta)$ where:
- $e$ is the item key.
- $f$ is the estimated frequency of the item since it started being tracked.
- $\Delta$ is the maximum possible frequency error (under-estimation) of the item prior to it being tracked.

### Stream Update & Eviction Sweep
For an incoming item $x$ with count $c$:
1. **Total Weight Tracking**: The total stream weight $N$ ($L_1$ norm) is advanced: $N \leftarrow N + c$.
2. **Hit**: If $x$ is already tracked, its count is incremented:
   $$f_x \leftarrow f_x + c$$
3. **Miss (New Tracked Element)**: If $x$ is not tracked, it is inserted into the structure with:
   $$f_x = c$$
   $$\Delta_x = \lfloor (N - c) / w \rfloor$$
   *(Where $\Delta_x$ corresponds to the index of the bucket in which $x$ arrived, representing the maximum number of occurrences $x$ could have had in the stream prior to tracking.)*

4. **Bucket Transition Sweep**: Eviction cleanups are triggered whenever the total stream weight $N$ crosses one or more bucket boundaries (i.e. $\lfloor N/w \rfloor > \lfloor (N-c)/w \rfloor$). During a sweep at bucket index $b = \lfloor N/w \rfloor$, any tracked entry $(e, f, \Delta)$ is immediately pruned (evicted) from the tracker if it does not satisfy the survival constraint:
   $$f + \Delta > b$$

### Guarantees & Error Bounds
For a stream of total weight $N$ and error parameter $\epsilon$, Lossy Counting guarantees:
- **No False Negatives**: Every item whose true frequency $f_x$ exceeds the threshold $\phi N$ (where $\phi > \epsilon$) is guaranteed to be present in the query set.
- **Frequency Error Bounds**: The estimated frequency $\hat{f}_x$ of any candidate item $x$ returned by the tracker satisfies:
  $$f_x - \epsilon N \le \hat{f}_x \le f_x$$
- **Low Space Footprint**: For random streams, the space consumed is at most $O(\frac{1}{\epsilon} \log(\epsilon N))$ entries.

---

## Complexity Analysis

Using a hash map for the associative array, the complexity bounds are:

| Operation | Time Complexity (Average) | Time Complexity (Worst-Case) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **Update** | $O(1)$ | $O(\text{unique})$ | $O(\frac{1}{\epsilon} \log(\epsilon N))$ |
| **Query** | $O(U \log U)$ | $O(U \log U)$ | $O(U)$ |
| **Reset** | $O(1)$ | $O(1)$ | $O(U)$ |

*Note: The worst-case update occurs when a bucket boundary is crossed, triggering an eviction sweep that iterates over all currently tracked entries $U$. In practice, this sweep happens extremely infrequently (once every $w = \lceil 1/\epsilon \rceil$ stream increments) and amortizes to $O(1)$ overhead.*

---

## Stream Model Compatibility

Lossy Counting is designed strictly for the **Cash Register Model** (positive updates only: $c > 0$). It does not support deletion or negative weights (the **Turnstile Model**) since decreasing frequency violates the bucket-boundary sweep guarantees and can prevent pruning or break mathematical error bounds.

---

## Parameters

`New(epsilon float64) (*LossyCounting, error)`

- **epsilon** (`float64`, strictly in `(0, 1)`): the maximum frequency error tolerance. It directly sets the virtual bucket width `w = ceil(1/epsilon)`: smaller epsilon means wider buckets, tighter frequency-error bounds, and entries surviving longer before an eviction sweep prunes them (more memory retained); larger epsilon means narrower buckets, looser bounds, and a smaller memory footprint.

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/lossycounting"
)

func main() {
	// Initialize Lossy Counting with error tolerance epsilon = 0.1
	// Bucket width w = ceil(1 / 0.1) = 10
	lc, err := lossycounting.New(0.1)
	if err != nil {
		panic(err)
	}

	// Update stream items
	lc.Update("apple", 15)
	lc.Update("banana", 5)

	// Query monitored candidates
	candidates := lc.Query()
	fmt.Printf("Monitored candidates (Total stream weight N = %d):\n", lc.L1())
	for _, item := range candidates {
		fmt.Println("-", item)
	}
}
```
