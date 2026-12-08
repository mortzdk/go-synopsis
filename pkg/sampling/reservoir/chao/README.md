# Chao Sampling

Chao Sampling is a streaming-reservoir weighted sampling algorithm that draws exactly $k$ items without replacement while guaranteeing Inclusion Probability Proportional to Size (IPPS).

## Theoretical Foundation

- **Research Paper**: *"A General Purpose Unequal Probability Sampling Plan"* (Biometrika)
- **Author**: **M. T. Chao**
- **Year**: 1982
- **Core Principle**:
  - Automatically initializes the reservoir of size $k$ with the first $k$ elements.
  - Dynamically processes subsequent items in the stream. For each item $i$, it calculates its inclusion probability $p = \frac{k \cdot w_i}{\sum_{j=1}^i w_j}$ (clamped to 1.0).
  - If a random draw falls below $p$, it replaces a uniformly selected existing item in the reservoir.
  - Shuffles the final selection to ensure return uniformity.
- **Complexity**:
  - **Drawing Time**: $O(n)$ worst-case.
  - **Space Complexity**: $O(n)$ to store input weights, with $O(k)$ active reservoir selection overhead.

## Parameters

`New(k int, weights []float64, rng urand.Source) *Chao`

- **k** (`int`): the number of items to draw without replacement — every `Draw()` call returns exactly `k` indices. Must satisfy `0 < k <= len(weights)`, or `New` returns `nil`.
- **weights** (`[]float64`): the per-item weights (sizes) of the whole population, index-aligned with the indices returned by `Draw()`. A larger weight relative to the running sum gives that item a proportionally higher chance of entering (and staying in) the reservoir; weights must be known up front since this is an offline (non-streaming) sampler over a fixed slice.
- **rng** (`urand.Source`): the pluggable random source used for every accept/replace decision and the final output shuffle. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
