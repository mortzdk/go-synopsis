# hierarchical-constant

`constant` implements the **Hierarchical Constant Heavy Hitters (Hierarchical Constant HHH)** algorithm. Adapted from the research of Hovmand & Nygaard (Aarhus University, 2016) and Larsen et al., it replaces the dynamic sketch-per-level allocation of standard Hierarchical Heavy Hitters with **constant-sized sketch instances per level**, resulting in significant memory savings while maintaining rigorous mathematical error guarantees. The algorithm supports **Count-Min**, **Count-Median**, and **Count-Sketch** as interchangeable backends.

## Mathematical & Algorithmic Background

Traditional Hierarchical Heavy Hitters allocate a complete approximate sketch (having width $w$ and depth $d$) for each tree level below the exact storage boundary. 

In contrast, the **Hierarchical Constant HHH** reduces the per-level approximate storage to a **constant-sized sketch instance** with per-level failure probability $\delta_\ell = \alpha/k$ from the subcritical branching requirement. The final leaf-level candidates are then verified using a robust verification sketch of the same backend (Count-Min, Count-Median, or Count-Sketch).

### Trie Crossover & Storage Architecture
For a universe of size $M$ and a branching factor $k = 2^g$ (where $g$ is the `granularity` in bits per level), the tree structure is organized as:
1. **Exact Storage (`top []int64`)**: Early tree layers where the possible number of prefix nodes $k^\ell \le w$ are stored exactly.
2. **Approximate Storage (`tree []frequency.Sketch`)**: Deeper layers where each level holds a constant-sized sketch instance (Count-Min, Count-Median, or Count-Sketch) initialized via `Init` with per-level $\delta_\ell = 0.5/k$ from the subcritical branching requirement, guaranteeing rigorous error bounds.
3. **Leaf Verification Sketch (`sketch frequency.Sketch`)**: A sketch used exclusively at the leaf level to verify surviving candidates and eliminate false positives. Its failure probability is derived from the union bound over expected candidate leaves.

### Sketch Backends
The algorithm accepts any `frequency.SketchFactory` and supports three backends:
- **Count-Min Sketch** (`countmin.New`): Provides $L_1$-norm error guarantees natively. Frequencies are never underestimated, guaranteeing 100% recall.
- **Count-Median Sketch** (`countmedian.New`): Provides $L_1$-norm error guarantees by setting the width to $\lceil b \cdot c / \epsilon \rceil$. It functions identically to Count-Min but utilizes median selection instead of minimum, providing robust resistance to heavy skewed skewness without automatic Theorem 10 $\sqrt{\epsilon}$ scaling.
- **Count-Sketch** (`countsketch.New`): Natively provides $L_2$-norm guarantees, but under Theorem 10 (Hovmand & Nygaard, 2016), setting the width to $\lceil k \cdot c / \epsilon_{\text{effective}}^2 \rceil$ yields an $L_1$ guarantee. During `Init`, the HHH structure automatically scales $\epsilon$ to $\sqrt{\epsilon}$ for Count-Sketch to achieve optimal $O(1/\epsilon)$ width scaling.

---

## Generalized Bound Analysis for any Branching Factor $k \ge 2$

While the original implementation was restricted to binary trees ($k = 2$), Synopsis generalizes the algorithm's guarantees to **any branching factor $k \ge 2$** ($granularity \ge 1$).

### 1. Counter Width ($w$) and Subcritical Branching
During top-down trie traversal, if we encounter a "light" prefix (true frequency $< (\phi - \epsilon) L_1$), the probability $p$ that it collides in the level's counters and incorrectly exceeds the query threshold $\phi L_1$ is bounded using **Markov's Inequality**:
$$p \le \frac{1}{\epsilon \cdot w}$$

To prevent an exponential explosion of false positive candidates as the query algorithm branches, the active node search must behave as a **subcritical branching process**. With a branching factor $k$ and a target safety decay factor $\alpha \in (0, 1)$, we require:
$$k \cdot p \le \alpha \implies \frac{k}{\epsilon \cdot w} \le \alpha \implies w \ge \frac{k}{\alpha \cdot \epsilon}$$

Synopsis enforces $\alpha = 0.5$, which yields the generalized counter width:
$$w = \left\lceil \frac{2k}{\epsilon} \right\rceil$$

### 2. Final Verification Failure Probability ($\delta'$)
The overall query failure probability $\delta$ bounds the probability of returning *any* false positive heavy hitter at the leaf level. Because candidate leaves survive approximate checks geometrically, the expected number of candidate leaf queries $E[V]$ is bounded.

By the same Markov's-inequality argument used for the counter width above, and a union bound over the expected candidate count, $E[V]$ is bounded by $\frac{4k}{\delta \cdot \phi}$ (using a Markov threshold constant of $2/\delta$, so that the probability of exceeding it is at most $\delta/2$). Applying the **Union Bound** over these $E[V]$ expected candidates, the individual leaf-level verification sketch failure probability $\delta'$ must satisfy:
$$\delta' \le \frac{\delta/2}{E[V]} = \frac{\delta^2 \cdot \phi}{8 k}$$

This generalization preserves the strict thesis bounds (which specified $\delta' = \frac{\delta^2 \cdot \phi}{16}$ for $k = 2$) across any arbitrary branching factor $k$ — the two formulas agree exactly at $k=2$.

> **Note**: an earlier revision of this document and the corresponding code stated $\delta' = \frac{\delta^2 \cdot \phi}{4k^2}$, which does not follow from the derivation above (it also agrees with the thesis at $k=2$, but diverges for $k>2$, computing a stricter/smaller $\delta'$ than the proof requires). That was a transcription error, not an alternate valid derivation; it has been corrected here and in code.

### 3. Crossover Transition and Offset Indexing
To store early exact prefixes without indexing gaps or memory bloating, the structure transitions from exact counters to approximate sketches based on $k$ directly:

- **Trie Crossover Boundary**: A tree layer $L$ is stored exactly if the total number of prefixes at that layer $k^L$ is less than or equal to the sketch width $w$. The exact levels boundary is therefore calculated as:
  $$\text{exactLevels} = \left\lfloor \frac{\log w}{\log k} \right\rfloor$$

- **Gap-Free Indexing**: In a $k$-ary tree, the offset (starting index) of level $i$ in a flat array is the sum of nodes in all previous levels:
  $$\text{offset}(i) = \sum_{j=0}^{i-1} k^j = \frac{k^i - 1}{k-1}$$
  This is implemented efficiently using fast bit-shifting in the hot path:
  `offset := ((int64(1) << (uint8(i) * h.granularity)) - 1) / int64(h.branching-1)`

- **Compact exactSize Allocation**: Using this gap-free mapping, and letting $\text{levels} = \min(\text{exactLevels}, \text{logm})$, the exact array size allocated in `h.top` is:
  $$\text{exactSize} = \frac{k^{\text{levels}} - 1}{k-1}$$

---

## Complexity Analysis

Let $h$ be the height of the tree ($\log_k M$), $d$ be the depth of the final leaf verification sketch, and $n_{HH}$ be the number of heavy hitters returned by the query:

| Operation | Time Complexity (Average) | Time Complexity (Worst) | Space Complexity |
| :--- | :--- | :--- | :--- |
| **Update** | $O(h + d)$ | $O(h + d)$ | $O(1)$ |
| **Query (BFS)**| $O(k \cdot n_{HH} \cdot d)$ | $O(k \cdot M \cdot d)$ | $O(k \cdot n_{HH})$ |

---

## Usage Example

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/collection/queue"
	constant "github.com/mortzdk/go-synopsis/pkg/heavyhitter/hierarchical-constant"
	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash/carterwegman"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func main() {
	// Setup hashing, sketches, and FIFO queue factories
	hash := carterwegman.New2UniP2(mwc.New(42))
	sketchFactory := countmin.New
	fifoFactoryInt64 := queue.NewFIFO[int64]
	fifoFactoryQuery := queue.NewFIFO[*constant.Query]

	// Create Hierarchical Constant HHH instance
	// Parameters: phi = 0.1, epsilon = 0.02, delta = 0.1, base = 2.0, universe = 1024, granularity = 2 (k = 4)
	hhh, err := constant.New(sketchFactory, hash, fifoFactoryInt64, fifoFactoryQuery, 0.1, 0.02, 0.1, 2.0, 1024, 2)
	if err != nil {
		panic(err)
	}

	// Update stream items
	hhh.Update(150, 150)
	hhh.Update(250, 200)
	hhh.Update(50, 20)

	// Get HHH results
	results := hhh.Query()
	for _, hh := range results {
		fmt.Printf("Detected Heavy Hitter Prefix/Value: %d\n", hh)
	}
}
```
