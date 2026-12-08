# Linear Subset Sampling

A simple $O(N)$ implementation that iterates over all $N$ items and includes each item $i$ with probability $p_i$.

## Parameters

`New(weights []float64, rng urand.Source) *Linear`

- **weights** (`[]float64`): the per-item inclusion probability $p_i \in [0, 1]$ for each of the `n = len(weights)` items; item $i$ is included in the output of `Draw()` independently with probability $p_i$ (values are clamped so $p_i \leq 0$ never includes the item and $p_i \geq 1$ always includes it). Since every item is always scanned, raising the weights only changes the expected output size, not the per-call scan cost, which stays $O(n)$.
- **rng** (`urand.Source`): the source of randomness used for the per-item coin flip during the linear scan. A seeded/deterministic source gives reproducible draws (useful for tests), while a higher-quality or hardware-backed source gives better statistical randomness for production use.
