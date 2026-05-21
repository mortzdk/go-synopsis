# heavyhitter

`heavyhitter` provides base interfaces and common definitions for approximate heavy hitter algorithms. Heavy hitters are frequent elements in a data stream that appear more than a specified threshold fraction of the total stream size.

## Theoretical Background

In a data stream of $N$ elements represented by an L1 norm:
$$N = \|A\|_1 = \sum_{x} A[x]$$
where $A[x]$ is the frequency count of item $x$.

For a user-defined threshold parameter $\phi \in (0, 1)$, a **Heavy Hitter** is defined as any element $x$ whose frequency satisfies:
$$A[x] \ge \phi N$$

Finding heavy hitters exactly in a single pass with limited memory is impossible for arbitrary streams. Therefore, streaming algorithms approximate this search using error tolerance parameters:
- **$\epsilon$ (Approximation Error)**: The bounds on the frequencies. A query must return all elements with frequency $\ge \phi N$, and must not return any element with frequency $< (\phi - \epsilon) N$. It requires $\epsilon < \phi$.
- **$\delta$ (Failure Probability)**: The probability that the underlying sketch exceeds the $\epsilon$ error bounds during point estimation.

---

## The HeavyHitter Interface

All heavy hitter implementations in Synopsis implement the `HeavyHitter` interface:

```go
type HeavyHitter interface {
	// Init initializes the heavy hitter structure with configuration parameters.
	Init(
		sf sketch.Factory,
		h uhash.Uhash,
		ff collection.FIFOFactory,
		phi float64,
		epsilon float64,
		delta float64,
		base float64,
		universe int64,
		granularity uint8,
	) error

	// Update adds a frequency increment to a specific element index.
	Update(index int64, count int64)

	// Query traverses the heavy hitter representation and returns a list of heavy hitter candidates.
	Query() []int64

	// Reset clears all counters to the initial state.
	Reset()

	// Granularity returns the bit-granularity of each level.
	Granularity() uint8

	// BranchingFactor returns the branching factor of the tree.
	BranchingFactor() uint64

	// Base returns the logarithmic base used in underlying sketches.
	Base() float64

	// Phi returns the fraction threshold frequency.
	Phi() float64

	// Delta returns the probability of failure.
	Delta() float64

	// Epsilon returns the approximation error factor.
	Epsilon() float64

	// Universe returns the total universe size.
	Universe() int64

	// Space returns the total memory overhead in bytes.
	Space() uint64

	// L1 returns the current L1 norm of the data stream.
	L1() uint64
}
```

---

## Implementations

- **[Hierarchical Heavy Hitters (HHH)](hierarchical/README.md)**: Organizes the universe hierarchically in a trie structure, using sketches (Count-Min or Count-Median) to track frequencies at different prefix granularities. Each level below a space-efficiency crossover stores a full sketch instance. This is ideal for finding frequent prefixes in network traffic analysis (e.g., subnets like `/24`, `/16`).
- **[Hierarchical Constant Heavy Hitters](hierarchical-constant/README.md)**: A variant adapted from Larsen et al. and Hovmand & Nygaard (2016) that replaces per-level full sketches with constant-sized sketch instances, reducing the $\log M$ space factor while maintaining rigorous error guarantees via subcritical branching analysis.

---

## Count-Median Sketch L1 Scaling (Theorem 10)

Both implementations transparently support the **Count-Median Sketch** as a drop-in replacement for the Count-Min Sketch. The Count-Median Sketch natively provides $L_2$-norm error guarantees, but Theorem 10 of Hovmand & Nygaard (2016) shows that by setting the sketch width to $\lceil 1/\epsilon \rceil$ (instead of the standard $\lceil e/\epsilon \rceil$), the Count-Median Sketch achieves an $L_1$-norm guarantee comparable to Count-Min.

In practice, both `hierarchical` and `hierarchical-constant` detect the Count-Median Sketch via a type assertion during `Init` and automatically scale the internal $\epsilon$ parameter to $\sqrt{\epsilon}$. This ensures that the resulting sketch width matches the Count-Min configuration, enabling fair comparison under equivalent space and identical $L_1$ error bounds.

The query threshold is always evaluated as $(\phi - \epsilon) \cdot \|v\|_1$, which is the correct $L_1$ approximate heavy hitter bound regardless of which sketch backend is in use.
