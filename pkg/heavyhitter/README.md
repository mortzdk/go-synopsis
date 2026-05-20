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

- **[Hierarchical Heavy Hitters (HHH)](hierarchical/README.md)**: Organizes the universe hierarchically in a trie structure, using sketches (like Count-Min or Count-Median) to track frequencies at different prefix granularities. This is ideal for finding frequent prefixes in network traffic analysis (e.g., subnets like `/24`, `/16`).
