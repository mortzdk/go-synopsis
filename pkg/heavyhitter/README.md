# heavyhitter

`heavyhitter` provides base interfaces and common definitions for approximate heavy hitter algorithms. Heavy hitters are frequent elements in a data stream that appear more than a specified threshold fraction of the total stream size.

## Theoretical Background

In a data stream of $N$ elements represented by an $L_1$ norm:
$$N = \|A\|_1 = \sum_{x} A[x]$$
where $A[x]$ is the frequency count of item $x$.

For a user-defined threshold parameter $\phi \in (0, 1)$, a **Heavy Hitter** is defined as any element $x$ whose frequency satisfies:
$$A[x] \ge \phi N$$

Finding heavy hitters exactly in a single pass with limited memory is impossible for arbitrary streams. Therefore, streaming algorithms approximate this search using error tolerance parameters:
- **$\epsilon$ (Approximation Error)**: The bounds on the frequencies. A query must return all elements with frequency $\ge \phi N$, and must not return any element with frequency $< (\phi - \epsilon) N$. It requires $\epsilon < \phi$.
- **$\delta$ (Failure Probability)**: The probability that the underlying sketch exceeds the $\epsilon$ error bounds during point estimation.

---

## Stream Update Models

A critical theoretical distinction exists between the types of streams supported by different heavy hitter algorithms in Synopsis:

### 1. The Cash Register Model
In this model, the stream consists solely of positive increments ($c \ge 0$). Frequencies only grow over time.
* **Supported By**: Flat trackers (**Space Saving**, **Misra-Gries**, **Lossy Counting**, **HeavyKeeper**, and **Sketch Heaps** like Count-Min / Count-Median + Heap).
* **Limitation Rationale**: 
  * Deterministic flat trackers (Space Saving, Misra-Gries, and Lossy Counting) maintain a small, fixed set of active counters. Negative updates (deletions) when a key is not monitored are mathematically undefined and break frequency bounds.
  * HeavyKeeper's probabilistic exponential-decay eviction has no inverse operation: a decayed bucket's lost count cannot be un-decayed, so a decrement cannot be soundly applied against it.
  * Sketch Heaps use a min-heap to keep track of top-performing items in real-time. If an item's count is decremented (turnstile deletion), its true count might drop below other non-monitored items. Since a sub-linear heap structure cannot search all elements of a sketch in $O(1)$ time to find the next largest key, decrements are not supported.

### 2. The Turnstile Model
In this model, the stream supports both increments and decrements ($c$ can be positive or negative), under the condition that the net frequency of any item remains non-negative at query time.
* **Supported By**: Hierarchical Range Trackers (**Hierarchical HHH** and **Hierarchical Constant HHH**).
* **Rationale**: 
  * Hierarchical range trackers do not maintain a real-time min-heap of active keys. Frequencies are stored entirely in dyadic sketch grids. 
  * Because sketches are linear projections, they naturally support both positive and negative updates (turnstile model).
  * During a `Query()`, the hierarchy is explored dynamically level-by-level using a trie traversal (BFS/DFS) guided by `Point(x)` estimations in the sketches. Consequently, the query successfully reconstructs the heavy hitters without needing to maintain a restricted heap of individual keys.

---

## Refined Interfaces

Synopsis defines two decoupled interfaces to support different types and keys:

### 1. `String`
Tracks the most frequent elements in a flat stream of arbitrary strings. This interface is implemented directly by flat string trackers.

```go
type String interface {
	// Update registers the arrival of an item with a given frequency count.
	Update(item string, count int64)

	// Query returns the current list of candidate heavy hitters.
	Query() []string

	// L1 returns the L1 norm (sum of all update counts).
	L1() uint64

	// Reset clears all tracking state.
	Reset()

	// Space returns the structural memory footprint in bytes.
	Space() uint64
}
```

### 2. `Integer`
Tracks the most frequent elements in a stream of integers. This interface is implemented natively by **Hierarchical HHH** and **Hierarchical Constant HHH**, and is implemented via a high-performance adapter (`NewDeterministicInteger`) for flat trackers.

```go
type Integer interface {
	// Update registers the arrival of an integer item with a given frequency count.
	Update(item int64, count int64)

	// Query returns the current list of candidate heavy hitters.
	Query() []int64

	// L1 returns the L1 norm of the data.
	L1() uint64

	// Reset clears all tracking state.
	Reset()

	// Space returns the memory footprint in bytes.
	Space() uint64
}
```

---

## Implementations

- **[Hierarchical Heavy Hitters (HHH)](hierarchical/README.md)**: Organizes the universe hierarchically in a trie structure, using sketches (Count-Min, Count-Median, or Count-Sketch) to track frequencies at different prefix granularities. Each level below a space-efficiency crossover stores a full sketch instance. This is ideal for finding frequent prefixes in network traffic analysis (e.g., subnets like `/24`, `/16`).
- **[Hierarchical Constant Heavy Hitters](hierarchical-constant/README.md)**: A variant adapted from Larsen et al. and Hovmand & Nygaard (2016) that replaces per-level full sketches with constant-sized sketch instances, reducing the $\log M$ space factor while maintaining rigorous error guarantees via subcritical branching analysis.
- **[Space Saving](spacesaving/README.md)**: Deterministic Top-`K` heavy hitter tracking using the StreamSummary structure to maintain exact counts with $O(1)$ worst-case update time.
- **[Misra-Gries](misragries/README.md)**: Deterministic Top-`K` tracker running Frequent algorithm with $O(1)$ average-case update time.
- **[Lossy Counting](lossycounting/README.md)**: Approximate Top-`K` tracker dividing the stream into virtual buckets to maintain counts within an $\epsilon$-error guarantee.
- **[Sketch Heap](sketchtopk/README.md)**: Approximate Top-`K` tracking combining a min-heap with a Count-Min, Count-Median, or Count-Sketch backend.
- **[HeavyKeeper](heavykeeper/README.md)**: Approximate Top-`K` tracker using a `d x w` matrix of (fingerprint, counter) buckets with probabilistic exponential-decay eviction (Gong et al., USENIX ATC 2018) - production-adopted in RedisBloom. A fingerprint mismatch decays the existing counter with probability `b^(-count)` rather than overwriting it outright, biasing decay against small ("mouse") flows and in favor of large ("elephant") ones; Top-`K` candidates are tracked via the same min-heap technique as Sketch Heap.
- **[Randomized Group Testing](grouptesting/README.md)**: Turnstile heavy hitter tracker (Cormode & Muthukrishnan, PODS 2003 / ACM TODS 2005) that never stores item identifiers directly, instead reconstructing each heavy hitter bit by bit from a `T x W` matrix of per-group and per-bit-position aggregate counters, verified against a fixed global threshold across every row.
- **[Sparse Recovery](sparserecovery/README.md)**: Turnstile heavy hitter tracker using a k-sparse recovery sketch (Invertible Bloom Lookup Table) with hypergraph peeling decoding, supporting exact identification of every non-zero item after an arbitrary sequence of positive and negative updates (Goodrich & Mitzenmacher, 2011/2015).

---

## Sketch Backend L1 Scaling (Theorem 10 and its Count-Sketch generalization)

Both `hierarchical` and `hierarchical-constant` transparently support **Count-Min**, **Count-Median**, and **Count-Sketch** as interchangeable backends.

- **Count-Median**: a reduced-bias variant of Count-Min that takes the median (rather than the minimum) of the row estimates. Theorem 10 of Hovmand & Nygaard (2016) shows that sizing its width the same way as Count-Min, $\lceil b \cdot c/\epsilon \rceil$ (i.e. $O(1/\epsilon)$, rather than a native $L_2$-type $O(1/\epsilon^2)$), still yields a valid $L_1$-norm guarantee. Count-Median's own `Init` already sizes its width this way, so no extra scaling is needed when it backs a level.
- **Count-Sketch**: natively provides an $L_2$-norm error guarantee, requiring $O(1/\epsilon^2)$ width. By analogy to Theorem 10's technique (not Theorem 10 itself, which the thesis only states for Count-Median), both `hierarchical` and `hierarchical-constant` detect the Count-Sketch backend via a type assertion during initialization and automatically scale the internal $\epsilon$ parameter to $\sqrt{\epsilon}$, bringing its width down to $O(1/\epsilon)$ so that all three backends operate under equivalent space and comparable $L_1$ error bounds.
