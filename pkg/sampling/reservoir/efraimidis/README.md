# Efraimidis-Spirakis (A-Res) Sampling

Efraimidis-Spirakis Sampling (often referred to as **A-Res**) is the foundational algorithm for weighted random sampling with a reservoir (sampling without replacement of size $k$).

## Theoretical Foundation

- **Research Paper**: *"Weighted Random Sampling with a Reservoir"* (Information Processing Letters)
- **Authors**: **Pavlos S. Efraimidis** and **Paul G. Spirakis**
- **Year**: 2006
- **Core Principle**:
  - For each element $i$ with weight $w_i$, a random number $u_i \sim U(0, 1)$ is generated.
  - An exponential key is computed as $k_i = u_i^{1/w_i}$.
  - To prevent numerical underflow and enhance precision, the key calculation is performed in logarithmic space as:
    $$k_i' = \frac{\ln(u_i)}{w_i}$$
  - The $k$ elements with the largest keys (closest to $0$, i.e. least negative) are selected for the sample.
- **Complexity**:
  - **Drawing Time**: $O(n \log n)$ worst-case using standard slice sorting.
  - **Space Complexity**: $O(n)$ space to store the generated keys.

## Parameters

`New(k int, weights []float64, rng urand.Source) *Efraimidis`

- **k** (`int`): the number of items to draw without replacement — every `Draw()` call returns exactly `k` indices, the ones with the largest exponential keys. Must satisfy `0 < k <= len(weights)`, or `New` returns `nil`.
- **weights** (`[]float64`): the per-item weights of the whole population, index-aligned with the indices returned by `Draw()`. A larger weight pushes an item's key closer to zero (more likely to survive into the top-`k`), giving it a higher chance of being sampled; non-positive weights are assigned the minimum possible key and are effectively excluded unless too few positive-weight items remain to fill `k` slots.
- **rng** (`urand.Source`): the pluggable random source used to draw the uniform variate behind every item's key. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
