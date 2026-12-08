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
2. **Speedups**: Demonstrates class-leading performance, providing over **1,000x to 100,000x speedups** compared to traditional exact samplers (like Efraimidis or Chao) on large datasets.

## Concurrency

`RSTree` is **not safe for concurrent `Draw()` calls** on one instance, and this is deferred future work rather than fixed. `tree` is the sampler's actual working state, destructively mutated and undone in place within a single `Draw()` call via `path` (which tracks exactly which nodes were touched so only those are restored); two concurrent `Draw()` calls racing on that mutate-then-undo sequence can leave `tree` **permanently diverged** from its invariants, not merely return a wrong sample once. Use a separate `RSTree` instance per goroutine, or externally synchronize access. The same caveat applies to [`Exact`](../exact/README.md), whose undo-log pattern this package's `path`/`tree` fields mirror.
