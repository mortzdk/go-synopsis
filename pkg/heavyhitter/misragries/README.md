# Misra-Gries

`misragries` implements the **Misra-Gries (Frequent)** algorithm, a classic, deterministic streaming algorithm for identifying heavy hitters in a stream. Originally proposed by Jayadev Misra and David Gries in their seminal 1982 paper *"Finding repeated elements"*, it tracks up to $k-1$ elements simultaneously using constant space while offering provable mathematical guarantees on maximum underestimation error.

## Mathematical & Algorithmic Background

The Misra-Gries algorithm operates by maintaining an associative array of at most $k-1$ counters. 

### Operations & Counter Decrements
When an item $x$ arrives with update weight $c$:
- **Hit**: If $x$ is already present in the associative array, its counter is increased:
  $$\text{counters}[x] \leftarrow \text{counters}[x] + c$$
- **Free Capacity**: If $x$ is not tracked and the number of active counters is strictly less than $k-1$, $x$ is added with:
  $$\text{counters}[x] = c$$
- **Decrement (Counter Saturation)**: If $x$ is not tracked and the associative array is full (contains $k-1$ entries), the incoming item cannot be immediately tracked. Instead, to account for this arrival, the counters of **all** currently tracked items are decremented by $c$. Any counter whose frequency drops to or below zero is pruned (deleted) from the tracking set.

### Guarantees & Error Bounds
Let $N$ be the total weight of all elements in the stream ($L_1$ norm). The Misra-Gries algorithm provides the following guarantees:
- **No False Negatives**: Every item whose true frequency $f_x$ in the stream is strictly greater than $N/k$ is guaranteed to be present in the counter set.
- **Underestimation Guarantee**: Unlike Space Saving (which overestimates frequencies), Misra-Gries **underestimates** frequencies. The estimated count for any tracked item $x$ satisfies:
  $$f_x - \frac{N}{k} \le \text{counters}[x] \le f_x$$

---

## Complexity Analysis

Using a hash map for the associative array, the complexity bounds are:

| Operation | Time Complexity (Average) | Time Complexity (Worst-Case) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **Update** | $O(1)$ | $O(k)$ | $O(k)$ |
| **Query** | $O(k)$ | $O(k)$ | $O(k)$ |
| **Reset** | $O(1)$ | $O(1)$ | $O(k)$ |

*Note: The worst-case update occurs during a counter decrement, which requires iterating over the $k-1$ active keys in the map.*

---

## Stream Model Compatibility

Misra-Gries is strictly compatible with the **Cash Register Model** (positive updates only: $c > 0$). Negative updates (deletions) violate the decrement-based eviction invariants, meaning it cannot be used under the Turnstile Model.

---

## Parameters

`New(k int) (*MisraGries, error)`

- **k** (`int`, must be `> 1`): the capacity parameter. The tracker monitors at most `k - 1` items simultaneously; a larger `k` tracks more candidates and tightens the underestimation guarantee (`f_x - N/k <= counters[x]`) at the cost of more map memory and a more expensive per-decrement sweep over the full counter set once the tracker is full.

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/misragries"
)

func main() {
	// Initialize Misra-Gries tracker with capacity k = 4 (tracks up to 3 items)
	mg, err := misragries.New(4)
	if err != nil {
		panic(err)
	}

	// Update stream items
	mg.Update("apple", 10)
	mg.Update("banana", 12)
	mg.Update("orange", 8)

	// Update with a new item that triggers decrements
	mg.Update("grape", 5) // Subtracts 5 from apple (now 5), banana (now 7), orange (now 3)

	// Query monitored candidates
	candidates := mg.Query()
	fmt.Println("Monitored candidates:")
	for _, item := range candidates {
		fmt.Println("-", item)
	}
}
```
