# AExpJ (Algorithm A-ExpJ)

Weighted reservoir sampling with exponential jumps: maintains a fixed-size
reservoir of `k` items drawn with probability proportional to per-item
weight, skipping over runs of unweighted-out items without spending a random
draw on each one.

## Theoretical Foundation

- **Paper**: "Weighted Random Sampling with a Reservoir"
- **Authors**: Pavlos S. Efraimidis and Paul G. Spirakis
- **Year**: 2006
- **Venue**: Information Processing Letters, 97(5), 181-185
- **Core Principle**: Assign each item a key `u^(1/weight)` for `u ~ Uniform(0,1)`
  and keep the `k` items with the largest keys in a min-heap (this is
  Algorithm A-Res, the key-based variant also implemented in
  [`ares`](../ares)). A-ExpJ adds a jump-ahead optimization on top of this:
  once the reservoir is full, the smallest key currently held, `Xw`, bounds
  how many subsequent low-weight items could possibly displace it, so the
  algorithm draws a single exponential-style jump distance and skips that
  many items' `Update` calls entirely instead of generating and comparing a
  fresh key for every one of them.
- **Note**: This implementation computes the key as
  `math.Exp(math.Log(u) / weight)` rather than `math.Pow(u, 1/weight)`,
  which is algebraically equivalent but keeps the hot path on the faster
  `exp`/`log` pair the compiler can lower to an AMD64 assembly fast path.
  Non-positive weights are discarded (an item with zero or negative weight
  has no well-defined inclusion probability and is skipped rather than
  silently inserted). Like [`achao`](../achao), this implementation handles
  only the "feasible" case where no single weight dominates the running sum
  enough to require the paper's full certainty-set (`A_k`/`B_k`) bookkeeping.

## Complexity

- **Time**: `New` and `Reset` are O(k). `Update` is amortized sub-O(1) per
  item once the reservoir is full, since the jump counter lets most calls
  skip the heap entirely; a call that does insert costs O(log k) for the
  heap replace.
- **Space**: O(k) for the reservoir and its min-heap.

## Parameters

`New[T any](k int, rng urand.Source) *AExpJ[T]`

- **k** (`int`): the fixed reservoir size — the number of items retained in the min-heap at any time, each with (approximately) weight-proportional inclusion probability. A larger `k` gives a larger, lower-variance sample at the cost of more memory and a slightly more expensive heap replace on each accepted item. Must be positive, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used for every key draw and jump-distance calculation. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.

## When to Use

Use `AExpJ` over [`AChao`](../achao) or [`Efraimidis`](../efraimidis)-style
A-Res when the stream is large and weights vary enough that most items will
not survive the key comparison — the jump-ahead skip turns those runs into
O(1) amortized work instead of a heap comparison per item. For small streams
or when every item has a realistic chance of entering the reservoir, the
simpler key-based A-Res (`ares`) or `efraimidis` implementations are easier
to reason about and have comparable throughput.
