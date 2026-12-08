# Sketch-Based Top-K (SketchHeap)

`sketchtopk` implements approximate, probabilistic Top-K Heavy Hitter trackers by combining sublinear approximate sketch structures (**Count-Min** and **Count-Median** sketches) with a **Min-Heap** of capacity $k$. This architecture decouples the key tracking storage from the sketch counters, enabling memory-efficient Top-K queries with high accuracy and provable error bounds.

## Mathematical & Algorithmic Background

In large streams, tracking *all* unique items and their exact frequencies in memory requires $O(U)$ space (where $U$ is the number of unique items), which is prohibitive. Sketch-based Top-K trackers solve this by separating the tracking tasks:
1. **Approximate Sketch**: Maintains a grid of counters indexed by universal hash functions to record frequency estimates in sublinear space.
2. **Min-Heap**: A priority queue of size $k$ that stores the actual item keys of the heaviest observed candidates.

### Operations & Update Invariants
When a string item $s$ arrives with count $c$:
1. **Inline Hashing**: The string is hashed to a 64-bit integer using a fast, allocation-free inline implementation of the FNV-1a hash function.
2. **Sketch Update**: The sketch is updated: `sketch.Update(fnv1a(s), c)`.
3. **Point Estimation**: The sketch is queried to retrieve the estimated frequency of the item: `est = sketch.Point(fnv1a(s))`.
4. **Heap Repositioning (Hit)**: If $s$ is already monitored in the min-heap:
   - Its estimate is updated to `est`.
   - The heap property is restored in $O(\log k)$ time via sift-up and sift-down operations.
5. **Heap Insertion (Free Capacity)**: If $s$ is not monitored and the heap contains fewer than $k$ items:
   - $s$ is added to the heap with weight `est`.
   - The heap property is restored via sift-up in $O(\log k)$ time.
6. **Heap Eviction (Cache Miss)**: If $s$ is not monitored and the heap is full (contains $k$ items):
   - The estimate `est` is compared against the minimum element at the root of the heap: `heap[0].count`.
   - If `est > heap[0].count`, the root element is evicted. $s$ replaces the root, and the heap is restored via sift-down in $O(\log k)$ time.
   - If `est <= heap[0].count`, the item is ignored (not tracked in the heap).

---

## Sketch Backends & Error Guarantees

Synopsis provides three robust constructors implementing distinct sketch backends:

### 1. Count-Min Sketch Heap (`NewCountMinHeap`)
Uses a Count-Min Sketch as the frequency estimator, providing native $L_1$-norm guarantees.
- **Overestimation Bounds**: Frequencies are never underestimated ($\text{count}_i \ge f_i$). The estimated frequency is bounded by:
  $$\text{count}_i \le f_i + \epsilon \cdot N$$
  with probability at least $1 - \delta$, where $N$ is the stream size.
- **Recall**: Guarantees **100% recall** (no false negatives). Any item whose true frequency exceeds $(\phi + \epsilon) N$ will be tracked.

### 2. Count-Sketch Heap (`NewCountSketchHeap`)
Uses a Count-Sketch as the frequency estimator, which natively provides $L_2$-norm guarantees.
- **L2-to-L1 Conversion (by analogy to Theorem 10)**: Theorem 10 of Hovmand & Nygaard (2016) proves this width-scaling result specifically for Count-Median; the thesis does not cover Count-Sketch directly. Synopsis applies the same underlying technique by analogy: by setting the internal sketch approximation factor $\epsilon_{\text{effective}} = \sqrt{\epsilon}$, the Count-Sketch achieves the same $L_1$-norm error guarantee as Count-Min while maintaining identical space bounds.
- **Unbiased Estimation**: Unlike Count-Min (which only overestimates), Count-Sketch is unbiased, leading to higher precision (fewer false positives) in highly skewed or noisy streams.

### 3. Count-Median Sketch Heap (`NewCountMedianHeap`)
Uses a true Count-Median Sketch as the frequency estimator.
- **Median Query Mechanics**: Shares the positive-only update structure of Count-Min but queries via median reduction.
- **$L_1$ Guarantees**: Natively achieves the same $L_1$ error bounds as Count-Min at a width of $O(1/\epsilon)$, but offers superior robustness under noisy updates.

---

## Complexity Analysis

Let $d$ be the depth (number of rows) of the underlying sketch:

| Operation | Time Complexity (Average) | Time Complexity (Worst-Case) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **Update** | $O(d + \log k)$ | $O(d + \log k)$ | $O(\text{SketchSpace} + k)$ |
| **Query** | $O(k)$ | $O(k)$ | $O(\text{SketchSpace} + k)$ |
| **Reset** | $O(d \cdot w)$ | $O(d \cdot w)$ | $O(\text{SketchSpace} + k)$ |

---

## Stream Model Compatibility

Due to the min-heap tracking only positive elements and evicting items based on a point estimation threshold, the SketchHeap is strictly designed for the **Cash Register Model** (positive updates only: $c > 0$). It does not support negative updates.

---

## Parameters

`New(k int, sk frequency.Sketch) (*SketchHeap, error)`

- **k** (`int`): the capacity of the Top-K min-heap. A larger `k` retains more candidate items (with correspondingly more heap/map memory and a slightly higher `O(log k)` update cost) before the eviction threshold rises.
- **sk** (`frequency.Sketch`): a pre-initialized frequency sketch (already `Init`'d with its own hash, base, epsilon, delta) used as the frequency estimator backing the heap. Use this constructor when you need full control over the sketch's own configuration; otherwise prefer one of the convenience constructors below.

`NewCountMinHeap(k int, h uhash.Uhash, base float64, epsilon float64, delta float64) (*SketchHeap, error)`
`NewCountMedianHeap(k int, h uhash.Uhash, base float64, epsilon float64, delta float64) (*SketchHeap, error)`
`NewCountSketchHeap(k int, h uhash.Uhash, factor float64, epsilon float64, delta float64) (*SketchHeap, error)`

- **k** (`int`): same meaning as above - the Top-K heap capacity.
- **h** (`uhash.Uhash`): the universal hash engine used by the underlying sketch to index its counter matrix.
- **base** / **factor** (`float64`): the logarithm base used to size the sketch's row count (depth) from `delta`; a larger value trades fewer, wider rows for the same failure probability.
- **epsilon** (`float64`): the sketch's approximation error tolerance, which sizes its counter matrix width. Smaller values give tighter frequency estimates at the cost of a wider (more memory-hungry) sketch. For `NewCountSketchHeap`, this is the target effective epsilon; internally it is scaled to `sqrt(epsilon)` so the Count-Sketch backend's width matches Count-Min's for the same $L_1$ guarantee.
- **delta** (`float64`): the probability that the sketch's error bound is exceeded. Smaller values increase the sketch's depth (more hash rows), improving reliability at the cost of more memory and update time.

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/sketchtopk"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func main() {
	// Configure universal hashing and entropy source
	hash := carterwegman.New2UniP2(mwc.New(42))

	// Create Count-Min Sketch + Min-Heap Top-K heavy hitter tracker
	// Parameters: k = 5, hash, base = 2.0, epsilon = 0.01, delta = 0.05
	tracker, err := sketchtopk.NewCountMinHeap(5, hash, 2.0, 0.01, 0.05)
	if err != nil {
		panic(err)
	}

	// Update stream items
	tracker.Update("apple", 1500)
	tracker.Update("banana", 2000)
	tracker.Update("orange", 300)
	tracker.Update("grape", 100)
	tracker.Update("peach", 50)

	// An update that evicts the minimum element
	tracker.Update("watermelon", 800) // Evicts "peach" (count = 50)

	// Query top monitored candidates
	candidates := tracker.Query()
	fmt.Println("Monitored Heavy Hitters in Heap:")
	for _, item := range candidates {
		fmt.Println("-", item)
	}
}
```
