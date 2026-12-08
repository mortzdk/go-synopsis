# Exact Subset Sampling

Exact weighted random sampling without replacement (WRSwR) using a binary tree of sums. It draws exactly $k$ items, dynamically updating the tree to set the probability of already sampled items to zero.

## Theoretical Foundation

- **Paper**: *"An Efficient Method for Weighted Sampling Without Replacement"*
- **Authors**: C. K. Wong and M. C. Easton
- **Year**: 1980
- **Venue**: SIAM Journal on Computing, Vol. 9, No. 1, pp. 111-113
- **Core Principle**: Builds a binary tree of weight sums over the input; drawing descends the tree using a random value against each node's left-subtree sum, then zeroes the sampled leaf and recomputes ancestor sums in $O(\log n)$.
- **Complexity**: $O(k \log n)$ per `Draw()` call ($O(n)$ construction).

## Concurrency

`Exact` is **not safe for concurrent `Draw()` calls** on one instance, and this is deferred future work rather than fixed. `Draw()` destructively mutates its own persistent working tree in place and then undoes the mutation via an undo-log before returning; two concurrent `Draw()` calls racing on that mutate-then-undo sequence can leave the sampler's internal state **permanently corrupted**, not just return a wrong sample once. Use a separate `Exact` instance per goroutine, or externally synchronize access. The same caveat applies to [`RSTree`](../rstree/README.md), whose implementation this package's undo-log mirrors.

## Parameters

`New(k int, weights []float64, rng urand.Source) *Exact`

- **k** (`int`): the number of items to draw without replacement — every `Draw()` call returns exactly `k` indices. Must satisfy `0 < k <= len(weights)`, or `New` returns `nil`.
- **weights** (`[]float64`): the per-item weights of the whole population, used to build the binary sum-tree once in `New`. Index-aligned with the indices returned by `Draw()`; a larger weight gives an item a proportionally higher chance of being selected on each descent of the tree before it is zeroed out.
- **rng** (`urand.Source`): the pluggable random source used to pick the branch at every tree-descent step during `Draw()`. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
