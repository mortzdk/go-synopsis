# hierarchical

`hierarchical` implements the **Hierarchical Heavy Hitters (HHH)** algorithm. Organised as a dynamic trie (prefix-tree) over the universe of input values, it finds frequently occurring prefixes (or hierarchies) in streaming data, making it ideal for applications like network traffic monitoring (IP address subnets), database query logging, and categorical hierarchy mining.

## Mathematical & Algorithmic Background

In many streaming contexts (e.g., IPv4 addresses), elements are structured hierarchies. An exact leaf-level heavy hitter query might miss frequent patterns if a high volume of traffic is spread across multiple close endpoints. HHH aggregates elements at multiple levels of abstraction.

### Tree Architecture
For a universe of size $M$ and a user-specified branching factor $k = 2^g$ (where $g$ is the `granularity` in bits per level), the hierarchy is represented as a tree of height:
$$h = \log_k(M)$$

The algorithm splits prefix frequencies across two storage mechanisms based on a space-efficiency crossover analysis:
1. **Exact Storage (`top []int64`)**: For early/top-level layers in the trie where the total number of prefixes $k^\ell$ is small, Synopsis maintains exact counts in a linear array.
2. **Approximate Storage (`tree []frequency.Sketch`)**: For deeper levels where the size $k^\ell$ explodes, Synopsis dynamically swaps linear storage for high-performance streaming sketches (Count-Min, Count-Median, or Count-Sketch) to bound memory.

The crossover point $\ell^*$ is dynamically determined in `New`:
$$\ell^* = \max \left\{ \ell \ \middle|\  k^\ell \le \text{Sketch.Space()} \right\}$$

### Traversal and Query Logic
HHH queries are executed using **Breadth-First Search (BFS)** starting from the root of the tree:
- Candidates are loaded into a FIFO queue.
- At each level $\ell$, children are expanded and verified.
- If the estimated frequency of a prefix $p$ is $\ge (\phi - \epsilon) \|A\|_1$, it is pursued. If we are at the leaf level ($\ell = h-1$), the item is outputted as a heavy hitter.

### Sketch Backends
The algorithm accepts any `frequency.SketchFactory` and supports three backends:
- **Count-Min Sketch** (`countmin.New`): Provides $L_1$-norm error guarantees natively. Never underestimates frequencies, so recall is always 100%.
- **Count-Median Sketch** (`countmedian.New`): A reduced-bias variant of Count-Min that takes the median (rather than the minimum) of the row estimates. By Theorem 10 (Hovmand & Nygaard, 2016), sizing its width the same way as Count-Min, $\lceil b \cdot c/\epsilon \rceil$ (i.e. $O(1/\epsilon)$, rather than a native $L_2$-type $O(1/\epsilon^2)$), still yields a valid $L_1$ guarantee - no extra scaling is applied for this backend.
- **Count-Sketch** (`countsketch.New`): Natively provides $L_2$-norm guarantees, requiring $O(1/\epsilon^2)$ width. During `Init`, if a Count-Sketch backend is detected, $\epsilon$ is automatically scaled to $\sqrt{\epsilon}$ (by analogy to Theorem 10's technique, not Theorem 10 itself, which the thesis only states for Count-Median) so that all three backends operate under equivalent space and comparable $L_1$ error bounds.

---

## Complexity Analysis

Let $h$ be the height of the tree ($\log_k M$), $d$ be the depth of each sketch in the tree, and $n_{HH}$ be the number of heavy hitters returned by the query:

| Operation | Time Complexity (Average) | Time Complexity (Worst) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **Update** | $O(h \cdot d)$ | $O(h \cdot d)$ | $O(1)$ |
| **Query (BFS)**| $O(k \cdot n_{HH} \cdot d)$ | $O(k \cdot M \cdot d)$ | $O(k \cdot n_{HH})$ |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func main() {
	// Configure hashing and sketches
	hash := carterwegman.New2UniP2(mwc.New(42))
	sketchFactory := countmin.New
	fifoFactoryInt64 := queue.NewFIFO[int64]
	fifoFactoryQuery := queue.NewFIFO[*hierarchical.Query]

	// Initialize HHH
	// Parameters: phi = 0.1, epsilon = 0.02, delta = 0.01, base = 2.0, universe = 4294967296, granularity = 8 bits
	hhh, err := hierarchical.New(sketchFactory, hash, fifoFactoryInt64, fifoFactoryQuery, 0.1, 0.02, 0.01, 2.0, 4294967296, 8)
	if err != nil {
		panic(err)
	}

	// Update stream values (e.g. IPs parsed as int64)
	hhh.Update(3232235521, 100) // 192.168.1.1
	hhh.Update(3232235522, 150) // 192.168.1.2
	hhh.Update(109051904, 5)    // unrelated IP

	// Get HHH results
	results := hhh.Query()
	for _, hh := range results {
		fmt.Printf("Detected Heavy Hitter Prefix/Value: %d\n", hh)
	}
}
```
