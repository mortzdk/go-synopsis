# Exact Subset Sampling

Exact weighted random sampling without replacement (WRSwR) using a binary tree of sums. It draws exactly $k$ items, dynamically updating the tree to set the probability of already sampled items to zero.

## Theoretical Foundation

- **Paper**: *"An Efficient Method for Weighted Sampling Without Replacement"*
- **Authors**: C. K. Wong and M. C. Easton
- **Year**: 1980
- **Venue**: SIAM Journal on Computing, Vol. 9, No. 1, pp. 111-113
- **Core Principle**: Builds a binary tree of weight sums over the input; drawing descends the tree using a random value against each node's left-subtree sum, then zeroes the sampled leaf and recomputes ancestor sums in $O(\log n)$.
- **Complexity**: $O(k \log n)$ per `Draw()` call via the undo-log restore strategy, or $O(n)$ via the eager-copy restore strategy ($O(n)$ construction either way) — see Go Implementation Details below for which one a given instance uses.

## Go Implementation Details

`New` picks once, per instance, between two restore strategies for `Draw()`, based on the ratio between the tree size and a draw's worst-case touched-node count ($k \times \text{levels}$):

- **Undo-log** (small $k$ relative to $n$): logs exactly which leaf and ancestor indices a draw touches and restores only those afterward. Cheap per call, but the restore pass needs the touched ancestors in dependency order, which costs a sort.
- **Eager copy** (large $k$ relative to $n$): copies the whole tree into scratch at the start of every call instead. A single vectorized `copy()` has no per-element overhead, so once the touched set is a non-trivial fraction of the tree, this wins — sometimes by a wide margin — despite being the asymptotically worse $O(n)$.

Benchmarked across the full $N \in \{10^3, 10^4, 10^5, 10^6\} \times k \in \{10, 100, 1000\}$ sweep, the ratio $\frac{\text{len(tree)}}{k \times \text{levels}}$ cleanly separates every measured win from every measured loss, with a wide margin on both sides of the chosen threshold.

## Concurrency

`Exact` is **not safe for concurrent `Draw()` calls** on one instance, and this is deferred future work rather than fixed. Whichever restore strategy an instance uses, `Draw()` destructively mutates its own persistent working tree in place before restoring it (via the undo-log or via a fresh copy, see above); two concurrent `Draw()` calls racing on that mutate-then-restore sequence can leave the sampler's internal state **permanently corrupted**, not just return a wrong sample once. Use a separate `Exact` instance per goroutine, or externally synchronize access. A similar concurrency caveat applies to [`RSTree`](../rstree/README.md), though its restore mechanism is architecturally different (an additive parent-pointer walk, not a sort-based recompute) and doesn't share this package's eager-copy fallback or its threshold-based choice between the two.

## Parameters

`New(k int, weights []float64, rng urand.Source) *Exact`

- **k** (`int`): the number of items to draw without replacement — every `Draw()` call returns exactly `k` indices. Must satisfy `0 < k <= len(weights)`, or `New` returns `nil`.
- **weights** (`[]float64`): the per-item weights of the whole population, used to build the binary sum-tree once in `New`. Index-aligned with the indices returned by `Draw()`; a larger weight gives an item a proportionally higher chance of being selected on each descent of the tree before it is zeroed out.
- **rng** (`urand.Source`): the pluggable random source used to pick the branch at every tree-descent step during `Draw()`. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
