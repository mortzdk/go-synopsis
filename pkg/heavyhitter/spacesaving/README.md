# Space Saving

`spacesaving` implements the **Space Saving** algorithm, a state-of-the-art deterministic, constant-space streaming algorithm for solving the Top-K Frequent Items (Heavy Hitters) problem. Proposed by Metwally, Agrawal, and El Abbadi in 2005, the algorithm is implemented using an efficient **StreamSummary** doubly-linked data structure to achieve $O(1)$ worst-case update and query operations.

## Mathematical & Algorithmic Background

The Space Saving algorithm monitors at most $k$ items at any time. Each monitored item is associated with a counter storing two values:
1. `count`: The estimated frequency of the item in the stream.
2. `maxError`: The maximum possible overestimation error for this item.

### Operations & Eviction Guarantees
When a new item arrives in the stream with a weight $c$:
- **Hit**: If the item is already monitored, its `count` is increased by $c$.
- **Free Capacity**: If the item is not monitored and the tracker has monitored fewer than $k$ items, the item is inserted with `count = c` and `maxError = 0`.
- **Eviction (Cache Miss)**: If the item is not monitored and the tracker is at capacity, the item with the absolute minimum count (the "victim" item) is evicted. The new item takes its place in the tracker. Its frequency estimate is updated to `victim.count + c`, and its maximum possible overestimation is recorded as `victim.count`.

### Guarantees & Error Bounds
Let $N$ be the total number of stream items parsed so far ($L_1$ norm). Space Saving guarantees:
- The minimum count among monitored items, $min\_count$, is at most $\lfloor N/k \rfloor$.
- Therefore, the `maxError` of any item currently monitored is at most $\lfloor N/k \rfloor$.
- **No False Negatives**: Any item whose true frequency exceeds $N/k$ is guaranteed to be present in the monitored set.
- **Accuracy**: For any monitored item $i$, its true frequency $f_i$ is bounded by:
  $$\text{count}_i - \text{maxError}_i \le f_i \le \text{count}_i$$

---

## The StreamSummary Architecture

An ad-hoc map or heap-based tracking approach yields $O(\log k)$ update bounds. To achieve strict **$O(1)$ worst-case update complexity**, Synopsis implements the algorithm using a **StreamSummary** structure consisting of:
1. **Doubly-Linked Buckets**: A linked list of frequency buckets (`Bucket`), ordered by frequency value.
2. **Doubly-Linked Nodes**: Each bucket points to a doubly-linked list of monitored items (`Node`) that share that exact frequency.
3. **Direct O(1) Lookup Map**: A hash map (`nodeMap`) mapping item keys directly to their respective `Node` pointers.

When an item is incremented:
1. It is looked up via the map in $O(1)$ time.
2. The node is detached from its current bucket's linked list in $O(1)$ time.
3. It is attached to the adjacent target bucket matching the new frequency. If the target bucket does not exist, it is created and linked in $O(1)$ time.
4. Empty buckets are pruned in $O(1)$ time.

---

## Complexity Analysis

| Operation | Time Complexity (Worst-Case) | Space Complexity |
| :--- | :--- | :--- |
| **Update** | $O(1)$ | $O(k)$ |
| **Query** | $O(k)$ | $O(k)$ |
| **Reset** | $O(1)$ | $O(k)$ |

---

## Stream Model Compatibility

Due to the greedy eviction of minimum-frequency items and the positive-only increment structure, the Space Saving tracker is strictly designed for the **Cash Register Model** (streams consisting solely of positive updates: $c > 0$). It does not support negative updates (the Turnstile Model).

---

## Parameters

`New(k int) (*SpaceSaving, error)`

- **k** (`int`, must be `> 0`): the number of items the StreamSummary can monitor simultaneously. A larger `k` tracks more candidates and lowers the guaranteed overestimation bound (`maxError <= N/k`), at the cost of more memory for the node/bucket structures; a smaller `k` is cheaper but yields a looser accuracy guarantee and evicts items sooner.

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/spacesaving"
)

func main() {
	// Initialize Space Saving Top-K tracker with capacity k = 3
	ss, err := spacesaving.New(3)
	if err != nil {
		panic(err)
	}

	// Update stream items
	ss.Update("apple", 5)
	ss.Update("banana", 10)
	ss.Update("orange", 3)

	// An update that triggers eviction when capacity is full
	ss.Update("grape", 2) // Will replace "orange" (min count = 3)

	// Query top monitored candidates
	candidates := ss.Query()
	fmt.Println("Monitored candidates (sorted by frequency):")
	for _, item := range candidates {
		fmt.Println("-", item)
	}
}
```
