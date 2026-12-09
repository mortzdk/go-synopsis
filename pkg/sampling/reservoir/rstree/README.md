# RS-Tree (Reservoir Tree) Sampling

RS-Tree is a state-of-the-art offline weighted reservoir sampling algorithm designed for drawing a fixed size $k$ subset without replacement in non-streaming environments.

## Theoretical Foundation

- **Research Paper**: *Reservoir Sampling in a Non-Streaming Environment* (MADALGO research poster)
- **Authors**: Kasper Green Larsen, Morten Nygaard, and Kasper Eenberg
- **Year**: 2016
- **Institution**: Aarhus University, MADALGO (Center for Massive Data Algorithmics)
- **Core Principle**:
  - Groups the $N$ input weights into power-of-two exponent buckets and constructs a bottom-up binary sum tree over these active buckets.
  - During a draw, it walks down the tree using random weights to select active buckets, handles rejections based on bucket maximums ($\hat{p}$), and swaps selected elements to the front of each bucket to avoid duplicate selections.
  - Once a sample of size $k$ is drawn, it restores the modified sum path in $O(k \log n)$ time, preparing the tree for subsequent draws without re-allocations.
- **Complexity**:
  - **Drawing Time**: $O(k \log n)$ worst-case.
  - **Pre-processing Time**: $O(n)$ time.
  - **Redundancy/Restoration Time**: $O(k \log n)$ time to restore tree sums back to their original values after a draw.

## Go Implementation Details

Our Go port features:
1. **Pointers over Flat Allocations**: Employs a single stable pre-allocated node slice (`inlineTree`), ensuring pointers to node structures are completely stable, safe, and allocation-free on the hot path.
2. **Speedups**: Demonstrates class-leading performance, providing roughly **36x to 28,000x speedups** (depending on reservoir size $k$ and weight distribution) compared to traditional exact samplers (like Efraimidis or Chao) on large datasets ($N=10^6$).

## Concurrency

`RSTree` is **not safe for concurrent `Draw()` calls** on one instance, and this is deferred future work rather than fixed. `tree` is the sampler's actual working state, destructively mutated and undone in place within a single `Draw()` call via `path` (which tracks exactly which nodes were touched so only those are restored); two concurrent `Draw()` calls racing on that mutate-then-undo sequence can leave `tree` **permanently diverged** from its invariants, not merely return a wrong sample once. Use a separate `RSTree` instance per goroutine, or externally synchronize access. A similar concurrency caveat applies to [`Exact`](../exact/README.md), though its restore mechanism is architecturally different: this package's `path`/`tree` fields restore via an additive parent-pointer walk (order-independent, so no sort is ever needed), whereas `Exact`'s undo-log restores by recomputing touched ancestors bottom-up, which needs a sort to get the right order — and, unlike this package, `Exact` also has an eager-copy fallback for when that sort gets expensive.

## Parameters

`New(k int, weights []float64, rng urand.Source) *RSTree`

- **k** (`int`): the number of items to draw without replacement — every `Draw()` call returns exactly `k` indices. Must satisfy `0 < k <= len(weights)`, or `New` returns `nil`.
- **weights** (`[]float64`): the per-item weights of the whole population, used once in `New` to build the power-of-two-exponent bucket tree. Index-aligned with the indices returned by `Draw()`; a larger weight (relative to the total) gives an item a proportionally higher chance of being selected on each tree descent.
- **rng** (`urand.Source`): the pluggable random source used to walk the tree and to resolve each bucket's rejection test during `Draw()`. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
